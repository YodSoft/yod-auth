package idtoken_test

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/authtest"
	"github.com/YodSoft/yod-auth/idtoken"
	"github.com/YodSoft/yod-auth/session"
	"github.com/YodSoft/yod-auth/store"
	"github.com/YodSoft/yod-auth/store/memstore"
)

const (
	googleWeb = "web-client.apps.example.com"
	googleIOS = "ios-client.apps.example.com"
	appleApp  = "com.example.app"
	appleWeb  = "com.example.web"
	ip        = "192.0.2.1"
)

var ctx = context.Background()

var (
	signingKey, _ = rsa.GenerateKey(rand.Reader, 2048)
	otherKey, _   = rsa.GenerateKey(rand.Reader, 2048)
	appleKey, _   = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
)

// mint signs an RS256 JWT with the given claims.
func mint(key *rsa.PrivateKey, claims map[string]any) string {
	enc := func(v any) string {
		b, _ := json.Marshal(v)
		return base64.RawURLEncoding.EncodeToString(b)
	}
	head := enc(map[string]string{"alg": "RS256", "kid": "k1", "typ": "JWT"})
	body := enc(claims)
	sum := sha256.Sum256([]byte(head + "." + body))
	sig, _ := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	return head + "." + body + "." + base64.RawURLEncoding.EncodeToString(sig)
}

// appleServer stands in for Apple's token and revoke endpoints.
type appleServer struct {
	mu      sync.Mutex
	revoked []url.Values
	fail    bool
	srv     *httptest.Server
}

func newApple(t testing.TB) *appleServer {
	a := &appleServer{}
	a.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if !validSecret(r.PostForm.Get("client_secret"), r.PostForm.Get("client_id")) {
			http.Error(w, `{"error":"invalid_client"}`, http.StatusBadRequest)
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		switch r.URL.Path {
		case "/auth/token":
			if a.fail || r.PostForm.Get("code") == "" {
				http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
				return
			}
			json.NewEncoder(w).Encode(map[string]string{"refresh_token": "apple-refresh-" + r.PostForm.Get("code")})
		case "/auth/revoke":
			a.revoked = append(a.revoked, r.PostForm)
		}
	}))
	t.Cleanup(a.srv.Close)
	return a
}

// validSecret checks the ES256 client secret Apple would check.
func validSecret(jwt, clientID string) bool {
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		return false
	}
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if len(sig) != 64 || !ecdsa.Verify(&appleKey.PublicKey, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		return false
	}
	b, _ := base64.RawURLEncoding.DecodeString(parts[1])
	var c map[string]any
	json.Unmarshal(b, &c)
	return c["sub"] == clientID && c["iss"] == "TEAM123" && c["aud"] == "https://appleid.apple.com"
}

type env struct {
	flow   *idtoken.Flow
	store  store.Store
	clock  *authtest.Clock
	apple  *appleServer
	admit  yodauth.Decision
	events []yodauth.Event
	mu     sync.Mutex
}

func setup(t testing.TB, mods ...func(*idtoken.Config)) *env {
	t.Helper()
	c := authtest.NewClock()
	s := memstore.New(c.Now)
	e := &env{store: s, clock: c, apple: newApple(t), admit: yodauth.Allow}
	events := yodauth.EventsFunc(func(_ context.Context, ev yodauth.Event) {
		e.mu.Lock()
		e.events = append(e.events, ev)
		e.mu.Unlock()
	})
	sm, err := session.New(s.Sessions, session.Config{Prefix: "exs", Now: c.Now})
	if err != nil {
		t.Fatal(err)
	}
	sealer, _ := idtoken.NewAESSealer(make([]byte, 32))
	cfg := idtoken.Config{
		GoogleClientIDs: []string{googleWeb, googleIOS},
		GoogleKeys:      &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&signingKey.PublicKey}},
		Apple: &idtoken.AppleConfig{
			ClientIDs: []string{appleApp, appleWeb}, TeamID: "TEAM123", KeyID: "KEY123", PrivateKey: appleKey,
			Sealer: sealer, RedirectURI: "https://api.example.com/auth/apple", ReturnURL: "https://app.example.com/apple",
			Endpoint: e.apple.srv.URL,
			Keys:     &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&signingKey.PublicKey}},
		},
		Admission: yodauth.AdmissionFunc(func(context.Context, yodauth.AdmissionRequest) (yodauth.Decision, error) {
			return e.admit, nil
		}),
		HTTPClient: e.apple.srv.Client(),
		Events:     events,
		Now:        c.Now,
	}
	for _, m := range mods {
		m(&cfg)
	}
	if e.flow, err = idtoken.New(s, sm, cfg); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e *env) nonce(t testing.TB) string {
	t.Helper()
	n, _, err := e.flow.Nonce(ctx, ip)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func (e *env) google(nonce string, mods ...func(map[string]any)) string {
	c := map[string]any{
		"iss": "https://accounts.google.com", "aud": googleIOS, "sub": "g-1",
		"email": "ana@gmail.com", "email_verified": true, "nonce": nonce,
		"iat": e.clock.Now().Unix(), "exp": e.clock.Now().Add(time.Hour).Unix(),
	}
	for _, m := range mods {
		m(c)
	}
	return mint(signingKey, c)
}

func (e *env) appleToken(nonce string, mods ...func(map[string]any)) string {
	c := map[string]any{
		"iss": "https://appleid.apple.com", "aud": appleApp, "sub": "a-1",
		"email": "x1@privaterelay.appleid.com", "email_verified": "true", "is_private_email": "true",
		"nonce": idtoken.AppleNonce(nonce), "iat": e.clock.Now().Unix(), "exp": e.clock.Now().Add(10 * time.Minute).Unix(),
	}
	for _, m := range mods {
		m(c)
	}
	return mint(signingKey, c)
}

func set(k string, v any) func(map[string]any) { return func(c map[string]any) { c[k] = v } }

func (e *env) signIn(p idtoken.Provider, tok, nonce string, mods ...func(*idtoken.SignInRequest)) (idtoken.Result, error) {
	req := idtoken.SignInRequest{Provider: p, IDToken: tok, Nonce: nonce, IP: ip, Transport: store.TransportBearer}
	for _, m := range mods {
		m(&req)
	}
	return e.flow.SignIn(ctx, req)
}

func (e *env) google1(t *testing.T, mods ...func(map[string]any)) (idtoken.Result, error) {
	t.Helper()
	n := e.nonce(t)
	return e.signIn(idtoken.Google, e.google(n, mods...), n)
}

func (e *env) subject(t *testing.T, id, email string, verified bool) {
	t.Helper()
	n := yodauth.NewSubject{ID: id, Email: email, CreatedAt: e.clock.Now()}
	if verified {
		n.EmailVerifiedAt = e.clock.Now()
	}
	if _, err := e.store.Identities.Create(ctx, n); err != nil {
		t.Fatal(err)
	}
}

func TestGoogleCreatesThenFinds(t *testing.T) {
	e := setup(t)
	r, err := e.google1(t)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Created || !r.Linked || r.Subject.Email != "ana@gmail.com" || !r.Subject.EmailVerified() || r.Issued.Token == "" {
		t.Fatalf("first sign-in %+v", r)
	}
	if r.Issued.Row.Method != yodauth.MethodIDToken {
		t.Errorf("method %s", r.Issued.Row.Method)
	}
	// Google's other issuer spelling finds the same link.
	again, err := e.google1(t, set("iss", "accounts.google.com"), set("aud", googleWeb))
	if err != nil {
		t.Fatal(err)
	}
	if again.Created || again.Linked || again.Subject.ID != r.Subject.ID {
		t.Fatalf("second sign-in %+v", again)
	}
}

func TestNonceIsSingleUseAndBound(t *testing.T) {
	e := setup(t)
	n := e.nonce(t)
	tok := e.google(n)
	if _, err := e.signIn(idtoken.Google, tok, n); err != nil {
		t.Fatal(err)
	}
	if _, err := e.signIn(idtoken.Google, tok, n); !errors.Is(err, yodauth.ErrUnauthenticated) {
		t.Errorf("replayed token and nonce: %v", err)
	}
	n2 := e.nonce(t)
	if _, err := e.signIn(idtoken.Google, e.google("another"), n2); !errors.Is(err, yodauth.ErrUnauthenticated) {
		t.Errorf("token for another nonce: %v", err)
	}
	if _, err := e.signIn(idtoken.Google, e.google(n2), n2); !errors.Is(err, yodauth.ErrUnauthenticated) {
		t.Errorf("a failed attempt did not spend the nonce: %v", err)
	}
	if _, err := e.signIn(idtoken.Google, e.google("made-up"), "made-up"); !errors.Is(err, yodauth.ErrUnauthenticated) {
		t.Errorf("a nonce the server never issued: %v", err)
	}
	n3 := e.nonce(t)
	e.clock.Advance(11 * time.Minute)
	if _, err := e.signIn(idtoken.Google, e.google(n3), n3); !errors.Is(err, yodauth.ErrUnauthenticated) {
		t.Errorf("expired nonce: %v", err)
	}
}

func TestTokenChecks(t *testing.T) {
	cases := map[string]func(e *env, n string) string{
		"other audience": func(e *env, n string) string { return e.google(n, set("aud", "someone-else.apps.example.com")) },
		"other issuer":   func(e *env, n string) string { return e.google(n, set("iss", "https://evil.example")) },
		"expired": func(e *env, n string) string {
			return e.google(n, set("exp", e.clock.Now().Add(-2*time.Minute).Unix()))
		},
		"from the future": func(e *env, n string) string { return e.google(n, set("iat", e.clock.Now().Add(5*time.Minute).Unix())) },
		"no nonce":        func(e *env, n string) string { return e.google(n, set("nonce", "")) },
		"no sub":          func(e *env, n string) string { return e.google(n, set("sub", "")) },
		"other key": func(e *env, n string) string {
			c := map[string]any{"iss": "https://accounts.google.com", "aud": googleIOS, "sub": "g-1", "nonce": n,
				"iat": e.clock.Now().Unix(), "exp": e.clock.Now().Add(time.Hour).Unix()}
			return mint(otherKey, c)
		},
		"apple token as google": func(e *env, n string) string { return e.appleToken(n) },
		"not a jwt":             func(*env, string) string { return "not.a.jwt" },
	}
	for name, tok := range cases {
		t.Run(name, func(t *testing.T) {
			e := setup(t)
			n := e.nonce(t)
			if _, err := e.signIn(idtoken.Google, tok(e, n), n); !errors.Is(err, yodauth.ErrUnauthenticated) {
				t.Fatalf("accepted: %v", err)
			}
		})
	}
	t.Run("skew allowed", func(t *testing.T) {
		e := setup(t)
		if _, err := e.google1(t, set("exp", e.clock.Now().Add(-30*time.Second).Unix()), set("iat", e.clock.Now().Add(30*time.Second).Unix())); err != nil {
			t.Fatal(err)
		}
	})
}

func TestLinkingByEmail(t *testing.T) {
	t.Run("gmail links to a verified subject", func(t *testing.T) {
		e := setup(t)
		e.subject(t, "id-1", "ana@gmail.com", true)
		r, err := e.google1(t)
		if err != nil || r.Subject.ID != "id-1" || !r.Linked || r.Created {
			t.Fatalf("%+v %v", r, err)
		}
	})
	t.Run("workspace domain links", func(t *testing.T) {
		e := setup(t)
		e.subject(t, "id-1", "ana@example.com", true)
		r, err := e.google1(t, set("email", "Ana@Example.com"), set("hd", "example.com"))
		if err != nil || r.Subject.ID != "id-1" {
			t.Fatalf("%+v %v", r, err)
		}
	})
	t.Run("other domains need an e-mail proof first", func(t *testing.T) {
		e := setup(t)
		e.subject(t, "id-1", "ana@example.com", true)
		if _, err := e.google1(t, set("email", "ana@example.com")); !errors.Is(err, yodauth.ErrEmailProofRequired) {
			t.Fatalf("unvouched address: %v", err)
		}
		if _, err := e.google1(t, set("hd", "other.example"), set("email", "ana@example.com")); !errors.Is(err, yodauth.ErrEmailProofRequired) {
			t.Fatalf("hd of another domain: %v", err)
		}
		if _, err := e.google1(t, set("email_verified", false)); err != nil {
			t.Fatal(err) // an unverified gmail claim creates its own subject, with the address unverified
		}
		// Signed in by e-mail link, the person signs in with Google again: that links it.
		recent := &yodauth.Principal{Subject: "id-1", Kind: yodauth.KindSession, AuthenticatedAt: e.clock.Now()}
		n := e.nonce(t)
		r, err := e.signIn(idtoken.Google, e.google(n, set("email", "ana@example.com"), set("sub", "g-9")), n, func(r *idtoken.SignInRequest) { r.Caller = recent })
		if err != nil || r.Subject.ID != "id-1" || !r.Linked {
			t.Fatalf("link while signed in: %+v %v", r, err)
		}
	})
	t.Run("linking needs a recent sign-in", func(t *testing.T) {
		e := setup(t)
		e.subject(t, "id-1", "ana@example.com", true)
		stale := &yodauth.Principal{Subject: "id-1", Kind: yodauth.KindSession, AuthenticatedAt: e.clock.Now().Add(-time.Hour)}
		n := e.nonce(t)
		if _, err := e.signIn(idtoken.Google, e.google(n, set("email", "ana@example.com")), n, func(r *idtoken.SignInRequest) { r.Caller = stale }); !errors.Is(err, yodauth.ErrStaleSignIn) {
			t.Fatalf("stale caller: %v", err)
		}
	})
	t.Run("an account linked elsewhere is not moved", func(t *testing.T) {
		e := setup(t)
		r, err := e.google1(t)
		if err != nil {
			t.Fatal(err)
		}
		e.subject(t, "id-2", "bob@example.com", true)
		caller := &yodauth.Principal{Subject: "id-2", Kind: yodauth.KindSession, AuthenticatedAt: e.clock.Now()}
		n := e.nonce(t)
		if _, err := e.signIn(idtoken.Google, e.google(n), n, func(r *idtoken.SignInRequest) { r.Caller = caller }); !errors.Is(err, yodauth.ErrExists) {
			t.Fatalf("moved a link from %s: %v", r.Subject.ID, err)
		}
	})
}

func TestUnvouchedAddressStaysUnverified(t *testing.T) {
	e := setup(t)
	r, err := e.google1(t, set("email", "ana@example.com"))
	if err != nil {
		t.Fatal(err)
	}
	if !r.Created || r.Subject.Email != "ana@example.com" || r.Subject.EmailVerified() {
		t.Fatalf("%+v", r.Subject)
	}
}

func TestFirstProofClaimsAnUnverifiedSubject(t *testing.T) {
	e := setup(t)
	e.subject(t, "id-1", "ana@gmail.com", false)
	if err := e.store.Identities.LinkExternal(ctx, "id-1", "https://idp.example.com", "squatter"); err != nil {
		t.Fatal(err)
	}
	if err := e.store.Passwords.Set(ctx, "id-1", "$x$squatter"); err != nil {
		t.Fatal(err)
	}
	r, err := e.google1(t)
	if err != nil || r.Subject.ID != "id-1" || !r.Subject.EmailVerified() {
		t.Fatalf("%+v %v", r, err)
	}
	if s, _ := e.store.Identities.ByExternal(ctx, "https://idp.example.com", "squatter"); s != nil {
		t.Error("the squatter's link survived")
	}
	if phc, _ := e.store.Passwords.Get(ctx, "id-1"); phc != "" {
		t.Error("the squatter's password survived")
	}
}

func TestRefusals(t *testing.T) {
	e := setup(t)
	r, err := e.google1(t)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.store.Identities.Disable(ctx, r.Subject.ID, e.clock.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.google1(t); !errors.Is(err, yodauth.ErrDisabled) {
		t.Errorf("disabled subject: %v", err)
	}
	e.admit = yodauth.Deny
	if _, err := e.google1(t, set("sub", "g-2"), set("email", "bob@gmail.com")); !errors.Is(err, yodauth.ErrNotAdmitted) {
		t.Errorf("refused admission: %v", err)
	}
	if s, _ := e.store.Identities.ByEmail(ctx, "bob@gmail.com"); s != nil {
		t.Error("a refused person got a subject")
	}
	if _, _, err := e.flow.Nonce(ctx, ""); !errors.Is(err, yodauth.ErrUnavailable) {
		t.Errorf("nonce without a client address: %v", err)
	}
}

func TestSubjectHookRollsBack(t *testing.T) {
	e := setup(t, func(c *idtoken.Config) {
		c.OnSubjectCreated = func(context.Context, yodauth.Subject) error { return errors.New("product said no") }
	})
	if _, err := e.google1(t); err == nil {
		t.Fatal("hook failure ignored")
	}
	if s, _ := e.store.Identities.ByExternal(ctx, idtoken.GoogleIssuer, "g-1"); s != nil {
		t.Error("subject or link survived the rollback")
	}
}

func TestApple(t *testing.T) {
	e := setup(t)
	n := e.nonce(t)
	r, err := e.signIn(idtoken.Apple, e.appleToken(n), n, func(r *idtoken.SignInRequest) { r.AuthorizationCode = "code-1" })
	if err != nil {
		t.Fatal(err)
	}
	if !r.Created || !r.Subject.EmailVerified() {
		t.Fatalf("private relay address: %+v", r.Subject)
	}
	sealed, _ := e.store.ExternalTokens.Get(ctx, r.Subject.ID, idtoken.AppleIssuer)
	if sealed == nil || strings.Contains(string(sealed), "apple-refresh") {
		t.Fatalf("refresh token kept in the clear or not at all: %q", sealed)
	}
	if err := e.flow.RevokeApple(ctx, r.Subject.ID); err != nil {
		t.Fatal(err)
	}
	if len(e.apple.revoked) != 1 || e.apple.revoked[0].Get("token") != "apple-refresh-code-1" || e.apple.revoked[0].Get("client_id") != appleApp {
		t.Fatalf("revoke calls %v", e.apple.revoked)
	}
	if sealed, _ := e.store.ExternalTokens.Get(ctx, r.Subject.ID, idtoken.AppleIssuer); sealed != nil {
		t.Error("revoked token kept")
	}
	if err := e.flow.RevokeApple(ctx, r.Subject.ID); err != nil || len(e.apple.revoked) != 1 {
		t.Errorf("second revoke: %v, %d calls", err, len(e.apple.revoked))
	}
}

func TestAppleNonceIsHashed(t *testing.T) {
	e := setup(t)
	n := e.nonce(t)
	if _, err := e.signIn(idtoken.Apple, e.appleToken(n, set("nonce", n)), n); !errors.Is(err, yodauth.ErrUnauthenticated) {
		t.Errorf("raw nonce in an Apple token: %v", err)
	}
}

func TestAppleAddressesOutsideTheRelayNeedProof(t *testing.T) {
	e := setup(t)
	e.subject(t, "id-1", "ana@example.com", true)
	n := e.nonce(t)
	tok := e.appleToken(n, set("email", "ana@example.com"), set("is_private_email", false), set("email_verified", true))
	if _, err := e.signIn(idtoken.Apple, tok, n); !errors.Is(err, yodauth.ErrEmailProofRequired) {
		t.Errorf("apple address: %v", err)
	}
}

func TestAppleTokenFailureDoesNotFailSignIn(t *testing.T) {
	e := setup(t)
	e.apple.fail = true
	n := e.nonce(t)
	r, err := e.signIn(idtoken.Apple, e.appleToken(n), n, func(r *idtoken.SignInRequest) { r.AuthorizationCode = "code-1" })
	if err != nil {
		t.Fatal(err)
	}
	if sealed, _ := e.store.ExternalTokens.Get(ctx, r.Subject.ID, idtoken.AppleIssuer); sealed != nil {
		t.Error("token kept after a failed exchange")
	}
	found := false
	for _, ev := range e.events {
		found = found || ev.Type == yodauth.EventAppleTokenFailed
	}
	if !found {
		t.Error("failure not reported")
	}
}

func TestAppleCallback(t *testing.T) {
	e := setup(t)
	n := e.nonce(t)
	state := "state-0123456789abcdef"
	form := url.Values{"state": {state}, "id_token": {e.appleToken(n, set("aud", appleWeb))}, "code": {"code-web"}}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "https://api.example.com/auth/apple", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	e.flow.AppleCallback().ServeHTTP(w, r)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "https://app.example.com/apple?state="+state {
		t.Fatalf("callback: %d %q", w.Code, w.Header().Get("Location"))
	}
	res, err := e.signIn(idtoken.Apple, "", n, func(r *idtoken.SignInRequest) { r.AppleState = state })
	if err != nil {
		t.Fatal(err)
	}
	if sealed, _ := e.store.ExternalTokens.Get(ctx, res.Subject.ID, idtoken.AppleIssuer); sealed == nil {
		t.Error("web code not exchanged")
	}
	if _, err := e.signIn(idtoken.Apple, "", e.nonce(t), func(r *idtoken.SignInRequest) { r.AppleState = state }); !errors.Is(err, yodauth.ErrUnauthenticated) {
		t.Errorf("state used twice: %v", err)
	}
	get := httptest.NewRecorder()
	e.flow.AppleCallback().ServeHTTP(get, httptest.NewRequest(http.MethodGet, "https://api.example.com/auth/apple", nil))
	if get.Code != http.StatusNotFound {
		t.Errorf("GET callback: %d", get.Code)
	}
}

func TestNewValidates(t *testing.T) {
	c := authtest.NewClock()
	s := memstore.New(c.Now)
	sm, _ := session.New(s.Sessions, session.Config{Prefix: "exs", Now: c.Now})
	admit := yodauth.AdmitAll
	for name, cfg := range map[string]idtoken.Config{
		"no provider":           {Admission: admit},
		"no admission":          {GoogleClientIDs: []string{googleWeb}},
		"apple without ids":     {Admission: admit, Apple: &idtoken.AppleConfig{}},
		"apple key without ids": {Admission: admit, Apple: &idtoken.AppleConfig{ClientIDs: []string{appleApp}, PrivateKey: appleKey}},
	} {
		if _, err := idtoken.New(s, sm, cfg); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if _, err := idtoken.NewAESSealer(make([]byte, 16)); err == nil {
		t.Error("short sealing key accepted")
	}
}
