package connectauth_test

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/coreos/go-oidc/v3/oidc"

	"github.com/YodSoft/yod-auth/authtest"
	"github.com/YodSoft/yod-auth/connectauth"
	"github.com/YodSoft/yod-auth/idtoken"
	yodauthv1 "github.com/YodSoft/yod-auth/proto/yodauth/v1"
	"github.com/YodSoft/yod-auth/proto/yodauth/v1/yodauthv1connect"
	"github.com/YodSoft/yod-auth/store/memstore"
)

const (
	googleClient = "web-client.apps.example.com"
	appleClient  = "com.example.app"
)

var (
	idKey, _    = rsa.GenerateKey(rand.Reader, 2048)
	appleKey, _ = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
)

func mint(claims map[string]any) string {
	enc := func(v any) string {
		b, _ := json.Marshal(v)
		return base64.RawURLEncoding.EncodeToString(b)
	}
	head := enc(map[string]string{"alg": "RS256", "kid": "k1", "typ": "JWT"})
	body := enc(claims)
	sum := sha256.Sum256([]byte(head + "." + body))
	sig, _ := rsa.SignPKCS1v15(rand.Reader, idKey, crypto.SHA256, sum[:])
	return head + "." + body + "." + base64.RawURLEncoding.EncodeToString(sig)
}

// fakeApple answers Apple's token and revoke endpoints.
type fakeApple struct {
	mu      sync.Mutex
	revoked []string
	down    bool
	srv     *httptest.Server
}

type idEnv struct {
	env
	apple *fakeApple
	plain *http.Client
}

func setupIDToken(t *testing.T) *idEnv {
	t.Helper()
	fa := &fakeApple{}
	fa.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		fa.mu.Lock()
		defer fa.mu.Unlock()
		if fa.down {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		switch r.URL.Path {
		case "/auth/token":
			json.NewEncoder(w).Encode(map[string]string{"refresh_token": "apple-refresh-" + r.PostForm.Get("code")})
		case "/auth/revoke":
			fa.revoked = append(fa.revoked, r.PostForm.Get("token"))
		}
	}))
	t.Cleanup(fa.srv.Close)

	c := authtest.NewClock()
	s := memstore.New(c.Now)
	out := &outbox{}
	cfg := config(s, c, out)
	sealer, _ := idtoken.NewAESSealer(make([]byte, 32))
	keys := &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&idKey.PublicKey}}
	cfg.IDToken = &idtoken.Config{
		GoogleClientIDs: []string{googleClient},
		GoogleKeys:      keys,
		Apple: &idtoken.AppleConfig{
			ClientIDs: []string{appleClient}, TeamID: "TEAM123", KeyID: "KEY123", PrivateKey: appleKey, Sealer: sealer,
			RedirectURI: "https://api.example.com/auth/apple", ReturnURL: app + "/apple",
			Endpoint: fa.srv.URL, Keys: keys,
		},
		HTTPClient: fa.srv.Client(),
	}
	srv, err := connectauth.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(srv.Handler())
	api := srv.Middleware(mux)
	callback := srv.IDToken().AppleCallback()
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/apple" {
			callback.ServeHTTP(w, r)
			return
		}
		api.ServeHTTP(w, r)
	}))
	t.Cleanup(h.Close)
	return &idEnv{
		env:   env{srv: srv, http: h, client: yodauthv1connect.NewAuthServiceClient(h.Client(), h.URL), out: out, store: s, clock: c},
		apple: fa,
		plain: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
}

func (e *idEnv) nonce(t *testing.T, headers ...string) string {
	t.Helper()
	res, err := e.client.GetIDTokenNonce(ctx, req(&yodauthv1.GetIDTokenNonceRequest{}, headers...))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Msg.GetExpiresAt().AsTime().After(e.clock.Now()) {
		t.Fatal("nonce expiry not in the future")
	}
	return res.Msg.GetNonce()
}

func (e *idEnv) google(nonce, email string) string {
	return mint(map[string]any{
		"iss": "https://accounts.google.com", "aud": googleClient, "sub": "g-" + email,
		"email": email, "email_verified": true, "nonce": nonce,
		"iat": e.clock.Now().Unix(), "exp": e.clock.Now().Add(time.Hour).Unix(),
	})
}

func (e *idEnv) appleToken(nonce string) string {
	return mint(map[string]any{
		"iss": "https://appleid.apple.com", "aud": appleClient, "sub": "a-1",
		"email": "x1@privaterelay.appleid.com", "email_verified": "true", "is_private_email": "true",
		"nonce": idtoken.AppleNonce(nonce), "iat": e.clock.Now().Unix(), "exp": e.clock.Now().Add(10 * time.Minute).Unix(),
	})
}

func TestIDTokenNative(t *testing.T) {
	e := setupIDToken(t)
	n := e.nonce(t)
	res, err := e.client.SignInWithIDToken(ctx, req(&yodauthv1.SignInWithIDTokenRequest{
		Provider: yodauthv1.IDTokenProvider_ID_TOKEN_PROVIDER_GOOGLE, IdToken: e.google(n, "ana@gmail.com"), Nonce: n,
	}))
	if err != nil {
		t.Fatal(err)
	}
	m := res.Msg
	if !m.GetCreated() || m.GetToken() == "" || res.Header().Get("Set-Cookie") != "" || m.GetSubject().GetEmail() != "ana@gmail.com" {
		t.Fatalf("response %+v", m)
	}
	if m.GetSession().GetMethod() != "id_token" {
		t.Fatalf("method %q", m.GetSession().GetMethod())
	}
	if _, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, bearer(m.GetToken())...)); err != nil {
		t.Fatal(err)
	}
	// The same nonce twice: the second attempt is refused.
	_, err = e.client.SignInWithIDToken(ctx, req(&yodauthv1.SignInWithIDTokenRequest{
		Provider: yodauthv1.IDTokenProvider_ID_TOKEN_PROVIDER_GOOGLE, IdToken: e.google(n, "ana@gmail.com"), Nonce: n,
	}))
	if reason(t, err) != yodauthv1.Failure_REASON_UNAUTHENTICATED {
		t.Fatalf("replayed nonce: %v", err)
	}
	_, err = e.client.SignInWithIDToken(ctx, req(&yodauthv1.SignInWithIDTokenRequest{IdToken: "x", Nonce: "y"}))
	if reason(t, err) != yodauthv1.Failure_REASON_INVALID_ARGUMENT {
		t.Fatalf("no provider: %v", err)
	}
}

func TestIDTokenBrowserGetsCookie(t *testing.T) {
	e := setupIDToken(t)
	origin := []string{"Origin", app}
	n := e.nonce(t, origin...)
	res, err := e.client.SignInWithIDToken(ctx, req(&yodauthv1.SignInWithIDTokenRequest{
		Provider: yodauthv1.IDTokenProvider_ID_TOKEN_PROVIDER_GOOGLE, IdToken: e.google(n, "ana@gmail.com"), Nonce: n,
	}, origin...))
	if err != nil {
		t.Fatal(err)
	}
	if res.Msg.GetToken() != "" {
		t.Fatal("a browser got the token in the body")
	}
	cookie := cookieOf(t, res.Header())
	if _, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, "Origin", app, "Cookie", cookie)); err != nil {
		t.Fatal(err)
	}
}

// An address Google does not vouch for cannot take over an existing account; the owner links it
// by signing in with the e-mail link first and then calling SignInWithIDToken signed in.
func TestIDTokenEmailProofThenLink(t *testing.T) {
	e := setupIDToken(t)
	session := e.signIn(t, "ana@example.com").Msg.GetRedemption()

	n := e.nonce(t)
	_, err := e.client.SignInWithIDToken(ctx, req(&yodauthv1.SignInWithIDTokenRequest{
		Provider: yodauthv1.IDTokenProvider_ID_TOKEN_PROVIDER_GOOGLE, IdToken: e.google(n, "ana@example.com"), Nonce: n,
	}))
	if connect.CodeOf(err) != connect.CodeFailedPrecondition || reason(t, err) != yodauthv1.Failure_REASON_EMAIL_PROOF_REQUIRED {
		t.Fatalf("unvouched address on an existing subject: %v", err)
	}

	n = e.nonce(t)
	res, err := e.client.SignInWithIDToken(ctx, req(&yodauthv1.SignInWithIDTokenRequest{
		Provider: yodauthv1.IDTokenProvider_ID_TOKEN_PROVIDER_GOOGLE, IdToken: e.google(n, "ana@example.com"), Nonce: n,
	}, bearer(session.GetToken())...))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Msg.GetLinked() || res.Msg.GetSubject().GetId() != session.GetSubject().GetId() {
		t.Fatalf("link %+v", res.Msg)
	}

	// Linked: the next sign-in with Google needs no proof.
	n = e.nonce(t)
	if _, err := e.client.SignInWithIDToken(ctx, req(&yodauthv1.SignInWithIDTokenRequest{
		Provider: yodauthv1.IDTokenProvider_ID_TOKEN_PROVIDER_GOOGLE, IdToken: e.google(n, "ana@example.com"), Nonce: n,
	})); err != nil {
		t.Fatal(err)
	}
}

func (e *idEnv) appleSignIn(t *testing.T) *yodauthv1.SignInWithIDTokenResponse {
	t.Helper()
	n := e.nonce(t)
	res, err := e.client.SignInWithIDToken(ctx, req(&yodauthv1.SignInWithIDTokenRequest{
		Provider: yodauthv1.IDTokenProvider_ID_TOKEN_PROVIDER_APPLE, IdToken: e.appleToken(n), Nonce: n, AuthorizationCode: "c1",
	}))
	if err != nil {
		t.Fatal(err)
	}
	return res.Msg
}

func TestDeleteSubjectRevokesApple(t *testing.T) {
	e := setupIDToken(t)
	m := e.appleSignIn(t)
	id := m.GetSubject().GetId()

	e.apple.down = true
	if err := e.srv.DeleteSubject(ctx, id); err == nil {
		t.Fatal("deleted although Apple could not be told")
	}
	if s, _ := e.store.Identities.ByID(ctx, id); s == nil {
		t.Fatal("subject deleted although the revocation failed")
	}

	e.apple.down = false
	if err := e.srv.DeleteSubject(ctx, id); err != nil {
		t.Fatal(err)
	}
	if len(e.apple.revoked) != 1 || e.apple.revoked[0] != "apple-refresh-c1" {
		t.Fatalf("revoked %v", e.apple.revoked)
	}
	if s, _ := e.store.Identities.ByID(ctx, id); s != nil {
		t.Fatal("subject survived")
	}
}

// Apple's web flow posts cross-site to the callback; the app page then finishes with the state.
func TestAppleWebFlow(t *testing.T) {
	e := setupIDToken(t)
	origin := []string{"Origin", app}
	n := e.nonce(t, origin...)
	state := "state-0123456789abcdef"
	res, err := e.plain.PostForm(e.http.URL+"/auth/apple", url.Values{"state": {state}, "id_token": {e.appleToken(n)}, "code": {"c2"}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	loc := res.Header.Get("Location")
	if res.StatusCode != http.StatusSeeOther || !strings.HasPrefix(loc, app+"/apple?state=") {
		t.Fatalf("callback answered %d %q", res.StatusCode, loc)
	}
	in, err := e.client.SignInWithIDToken(ctx, req(&yodauthv1.SignInWithIDTokenRequest{
		Provider: yodauthv1.IDTokenProvider_ID_TOKEN_PROVIDER_APPLE, AppleState: state, Nonce: n,
	}, origin...))
	if err != nil {
		t.Fatal(err)
	}
	if !in.Msg.GetCreated() || in.Header().Get("Set-Cookie") == "" {
		t.Fatalf("web sign-in %+v", in.Msg)
	}
}

func TestIDTokenNotConfigured(t *testing.T) {
	e := setup(t)
	_, err := e.client.GetIDTokenNonce(ctx, req(&yodauthv1.GetIDTokenNonceRequest{}))
	if connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("nonce without config: %v", err)
	}
	_, err = e.client.SignInWithIDToken(ctx, req(&yodauthv1.SignInWithIDTokenRequest{}))
	if connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("sign-in without config: %v", err)
	}
}
