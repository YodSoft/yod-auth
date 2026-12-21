package connectauth_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/authtest"
	"github.com/YodSoft/yod-auth/connectauth"
	"github.com/YodSoft/yod-auth/emaillink"
	"github.com/YodSoft/yod-auth/mcpoauth"
	yodauthv1 "github.com/YodSoft/yod-auth/proto/yodauth/v1"
	"github.com/YodSoft/yod-auth/proto/yodauth/v1/yodauthv1connect"
	"github.com/YodSoft/yod-auth/store/memstore"
)

const (
	assistantID       = "https://assistant.example.net/client.json"
	assistantRedirect = "https://assistant.example.net/callback"
	pkceVerifier      = "a-verifier-that-is-long-enough-for-pkce-0123456789"
)

type oauthEnv struct {
	env
	oauth  *mcpoauth.Server
	plain  *http.Client // follows no redirects
	issuer string
}

// setupOAuth mounts everything the way a product would: AuthService behind Middleware, the OAuth
// routes at the root outside it, and the MCP endpoint behind the guard.
func setupOAuth(t *testing.T) *oauthEnv {
	t.Helper()
	c := authtest.NewClock()
	s := memstore.New(c.Now)
	out := &outbox{}
	h := httptest.NewUnstartedServer(nil)
	issuer := "http://" + h.Listener.Addr().String()
	cfg := config(s, c, out)
	cfg.OAuth = &mcpoauth.Config{
		Issuer: issuer, Resource: issuer + "/mcp", ConsentURL: app + "/connect",
		Clients:      []mcpoauth.Client{{Name: "Example Assistant", ClientID: assistantID, RedirectURIs: []string{assistantRedirect}}},
		Scopes:       []string{"read"},
		AccessPrefix: "exa", RefreshPrefix: "exr",
	}
	cfg.AssistantProcedures = []string{yodauthv1connect.AuthServiceGetSessionProcedure} // ignored for AuthService
	srv, err := connectauth.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(srv.Handler())
	api := srv.Middleware(mux)
	oauth := srv.OAuth().Handler()
	mcp := srv.OAuth().Guard("read", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, _ := yodauth.PrincipalFrom(r.Context())
		w.Write([]byte(p.Subject))
	}))
	h.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/mcp":
			mcp.ServeHTTP(w, r)
		case strings.HasPrefix(r.URL.Path, "/oauth/"), strings.HasPrefix(r.URL.Path, "/.well-known/"):
			oauth.ServeHTTP(w, r)
		default:
			api.ServeHTTP(w, r)
		}
	})
	h.Start()
	t.Cleanup(h.Close)
	plain := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &oauthEnv{
		env:   env{srv: srv, http: h, client: yodauthv1connect.NewAuthServiceClient(h.Client(), h.URL), out: out, store: s, clock: c},
		oauth: srv.OAuth(), plain: plain, issuer: issuer,
	}
}

func (e *oauthEnv) get(t *testing.T, target string, cookies ...string) *http.Response {
	t.Helper()
	r, _ := http.NewRequest(http.MethodGet, target, nil)
	if len(cookies) > 0 {
		r.Header.Set("Cookie", strings.Join(cookies, "; "))
	}
	res, err := e.plain.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res
}

func setCookie(t *testing.T, res *http.Response, name string) string {
	t.Helper()
	for _, c := range res.Cookies() {
		if c.Name == name {
			return c.Name + "=" + c.Value
		}
	}
	t.Fatalf("no %s cookie", name)
	return ""
}

type tokens struct {
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
	Error   string `json:"error"`
}

// connectAssistant signs Ana in on the web, runs the consent flow in her browser, and returns
// the assistant's tokens and her session cookie.
func (e *oauthEnv) connectAssistant(t *testing.T) (tokens, string) {
	t.Helper()
	session := cookieOf(t, e.signIn(t, "ana@example.com", "Origin", app).Header())
	sum := sha256.Sum256([]byte(pkceVerifier))
	q := url.Values{
		"response_type": {"code"}, "client_id": {assistantID}, "redirect_uri": {assistantRedirect},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"},
		"state": {"s1"}, "resource": {e.issuer + "/mcp"},
	}
	res := e.get(t, e.issuer+"/oauth/authorize?"+q.Encode())
	consent, _ := url.Parse(res.Header.Get("Location"))
	binding := setCookie(t, res, "__Host-oauth-binding")
	id := consent.Query().Get("request")
	browser := []string{"Origin", app, "Cookie", session + "; " + binding}

	info, err := e.client.GetOAuthRequest(ctx, req(&yodauthv1.GetOAuthRequestRequest{RequestId: id}, browser...))
	if err != nil {
		t.Fatal(err)
	}
	if info.Msg.GetClientName() != "Example Assistant" || info.Msg.GetScopes()[0] != "read" {
		t.Errorf("request %+v", info.Msg)
	}
	dec, err := e.client.DecideOAuthRequest(ctx, req(&yodauthv1.DecideOAuthRequestRequest{RequestId: id, Allow: true}, browser...))
	if err != nil {
		t.Fatal(err)
	}
	done := e.get(t, dec.Msg.GetRedirectUrl(), binding)
	back, _ := url.Parse(done.Header.Get("Location"))
	code := back.Query().Get("code")
	if code == "" {
		t.Fatalf("no code in %s", back)
	}
	form := url.Values{
		"grant_type": {"authorization_code"}, "code": {code}, "client_id": {assistantID},
		"redirect_uri": {assistantRedirect}, "code_verifier": {pkceVerifier},
	}
	tr, err := e.plain.PostForm(e.issuer+"/oauth/token", form)
	if err != nil {
		t.Fatal(err)
	}
	defer tr.Body.Close()
	var tk tokens
	if err := json.NewDecoder(tr.Body).Decode(&tk); err != nil || tk.Access == "" {
		t.Fatalf("token: %+v %v", tk, err)
	}
	return tk, session
}

func (e *oauthEnv) mcp(t *testing.T, access string) int {
	t.Helper()
	r, _ := http.NewRequest(http.MethodPost, e.issuer+"/mcp", nil)
	r.Header.Set("Authorization", "Bearer "+access)
	res, err := e.plain.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

func TestAssistantConnectsThroughTheConsentScreen(t *testing.T) {
	e := setupOAuth(t)
	tk, session := e.connectAssistant(t)
	if code := e.mcp(t, tk.Access); code != http.StatusOK {
		t.Fatalf("MCP endpoint: %d", code)
	}
	// The assistant's token never reaches the AuthService, even when listed.
	_, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, bearer(tk.Access)...))
	if reason(t, err) != yodauthv1.Failure_REASON_ASSISTANT_REFUSED {
		t.Fatalf("assistant on AuthService: %v", err)
	}
	cookie := []string{"Origin", app, "Cookie", session}
	list, err := e.client.ListGrants(ctx, req(&yodauthv1.ListGrantsRequest{}, cookie...))
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Msg.GetGrants()) != 1 || list.Msg.GetGrants()[0].GetClientName() != "Example Assistant" {
		t.Fatalf("grants %+v", list.Msg)
	}
	if _, err := e.client.RevokeGrant(ctx, req(&yodauthv1.RevokeGrantRequest{GrantId: list.Msg.GetGrants()[0].GetId()}, cookie...)); err != nil {
		t.Fatal(err)
	}
	if code := e.mcp(t, tk.Access); code != http.StatusUnauthorized {
		t.Errorf("revoked grant on MCP: %d", code)
	}
	if _, err := e.client.RevokeGrant(ctx, req(&yodauthv1.RevokeGrantRequest{GrantId: "nope"}, cookie...)); connect.CodeOf(err) != connect.CodeNotFound {
		t.Errorf("unknown grant: %v", err)
	}
}

func TestConsentNeedsTheBindingCookie(t *testing.T) {
	e := setupOAuth(t)
	session := cookieOf(t, e.signIn(t, "ana@example.com", "Origin", app).Header())
	res := e.get(t, e.issuer+"/oauth/authorize?"+url.Values{
		"response_type": {"code"}, "client_id": {assistantID}, "redirect_uri": {assistantRedirect},
		"code_challenge": {strings.Repeat("A", 43)}, "code_challenge_method": {"S256"}, "resource": {e.issuer + "/mcp"},
	}.Encode())
	consent, _ := url.Parse(res.Header.Get("Location"))
	// Another person's browser, signed in, opening a forwarded consent link.
	_, err := e.client.DecideOAuthRequest(ctx, req(&yodauthv1.DecideOAuthRequestRequest{RequestId: consent.Query().Get("request"), Allow: true}, "Origin", app, "Cookie", session))
	if reason(t, err) != yodauthv1.Failure_REASON_REQUEST_GONE || connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("decide without binding: %v", err)
	}
}

func TestRevokeAllDisconnectsAssistants(t *testing.T) {
	e := setupOAuth(t)
	tk, session := e.connectAssistant(t)
	if _, err := e.client.SignOutEverywhere(ctx, req(&yodauthv1.SignOutEverywhereRequest{}, "Origin", app, "Cookie", session)); err != nil {
		t.Fatal(err)
	}
	if code := e.mcp(t, tk.Access); code != http.StatusUnauthorized {
		t.Errorf("assistant survived sign-out everywhere: %d", code)
	}
}

func TestDeleteSubjectDisconnectsAssistants(t *testing.T) {
	e := setupOAuth(t)
	tk, _ := e.connectAssistant(t)
	sub, _ := e.store.Identities.ByEmail(ctx, "ana@example.com")
	if err := e.srv.DeleteSubject(ctx, sub.ID); err != nil {
		t.Fatal(err)
	}
	if code := e.mcp(t, tk.Access); code != http.StatusUnauthorized {
		t.Errorf("assistant survived deletion: %d", code)
	}
}

func TestOAuthRPCsWithoutOAuth(t *testing.T) {
	e := setup(t)
	tok := e.signIn(t, "ana@example.com").Msg.GetRedemption().GetToken()
	if _, err := e.client.ListGrants(ctx, req(&yodauthv1.ListGrantsRequest{}, bearer(tok)...)); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Errorf("ListGrants without OAuth: %v", err)
	}
}

func TestPasswordResetDisconnectsAssistants(t *testing.T) {
	e := setupOAuth(t)
	tk, _ := e.connectAssistant(t)
	e.clock.Advance(time.Second) // links from before the last redemption are dead
	if _, err := e.srv.Links().StartReset(ctx, emaillink.StartRequest{Email: "ana@example.com", IP: "127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.client.RedeemEmailLink(ctx, req(&yodauthv1.RedeemEmailLinkRequest{Code: e.out.code(t)})); err != nil {
		t.Fatal(err)
	}
	if code := e.mcp(t, tk.Access); code != http.StatusUnauthorized {
		t.Errorf("assistant survived a password reset: %d", code)
	}
}
