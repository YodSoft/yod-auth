package connectauth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"connectrpc.com/connect"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/authtest"
	"github.com/YodSoft/yod-auth/connectauth"
	"github.com/YodSoft/yod-auth/emaillink"
	yodauthv1 "github.com/YodSoft/yod-auth/proto/yodauth/v1"
	"github.com/YodSoft/yod-auth/proto/yodauth/v1/yodauthv1connect"
	"github.com/YodSoft/yod-auth/session"
	"github.com/YodSoft/yod-auth/store"
	"github.com/YodSoft/yod-auth/store/memstore"
)

const app = "https://app.example.com"

type outbox struct {
	mu   sync.Mutex
	urls []string
}

func (o *outbox) SendLink(_ context.Context, m yodauth.LinkMail) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.urls = append(o.urls, m.URL)
	return nil
}

func (o *outbox) code(t *testing.T) string {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.urls) == 0 {
		t.Fatal("no mail")
	}
	_, c, _ := strings.Cut(o.urls[len(o.urls)-1], "#code=")
	return c
}

type fallback map[string]string

func (f fallback) Authenticate(_ context.Context, tok string) (yodauth.Principal, bool, error) {
	sub, ok := f[tok]
	return yodauth.Principal{Subject: sub, Kind: yodauth.KindSession}, ok, nil
}

type env struct {
	srv    *connectauth.Server
	http   *httptest.Server
	client yodauthv1connect.AuthServiceClient
	out    *outbox
	store  store.Store
}

func config(s store.Store, c *authtest.Clock, out *outbox) connectauth.Config {
	return connectauth.Config{
		Store:      s,
		Session:    session.Config{Prefix: "exs"},
		EmailLink:  emaillink.Config{RedeemURL: app + "/auth/link", Prefix: "exl", Admission: yodauth.AdmitAll, Mailer: out},
		AppOrigins: []string{app},
		Fallback:   fallback{"legacy-token": "legacy-subject"},
		Now:        c.Now,
	}
}

func setup(t *testing.T) env {
	t.Helper()
	c := authtest.NewClock()
	s := memstore.New(c.Now)
	out := &outbox{}
	srv, err := connectauth.New(config(s, c, out))
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(srv.Handler())
	h := httptest.NewServer(srv.Middleware(mux))
	t.Cleanup(h.Close)
	return env{srv: srv, http: h, client: yodauthv1connect.NewAuthServiceClient(h.Client(), h.URL), out: out, store: s}
}

var ctx = context.Background()

func req[T any](m *T, headers ...string) *connect.Request[T] {
	r := connect.NewRequest(m)
	for i := 0; i+1 < len(headers); i += 2 {
		r.Header().Add(headers[i], headers[i+1])
	}
	return r
}

func reason(t *testing.T, err error) yodauthv1.Failure_Reason {
	t.Helper()
	f, ok := connectauth.FailureOf(err)
	if !ok {
		t.Fatalf("no Failure detail in %v", err)
	}
	return f.GetReason()
}

func (e env) signIn(t *testing.T, email string, headers ...string) *connect.Response[yodauthv1.RedeemEmailLinkResponse] {
	t.Helper()
	_, err := e.client.StartEmailLink(ctx, req(&yodauthv1.StartEmailLinkRequest{Email: email, Purpose: yodauthv1.LinkPurpose_LINK_PURPOSE_SIGN_IN}, headers...))
	if err != nil {
		t.Fatal(err)
	}
	res, err := e.client.RedeemEmailLink(ctx, req(&yodauthv1.RedeemEmailLinkRequest{Code: e.out.code(t)}, headers...))
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestNativeFlow(t *testing.T) {
	e := setup(t)
	res := e.signIn(t, "ana@example.com")
	if res.Msg.GetToken() == "" || res.Header().Get("Set-Cookie") != "" {
		t.Fatal("a native caller gets the token in the body and no cookie")
	}
	if !res.Msg.GetCreated() || !res.Msg.GetSubject().GetEmailVerified() {
		t.Fatalf("response %+v", res.Msg)
	}
	auth := []string{"Authorization", "Bearer " + res.Msg.GetToken()}

	got, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, auth...))
	if err != nil {
		t.Fatal(err)
	}
	if got.Msg.GetSubject().GetEmail() != "ana@example.com" || !got.Msg.GetSession().GetCurrent() {
		t.Fatalf("GetSession %+v", got.Msg)
	}

	list, err := e.client.ListSessions(ctx, req(&yodauthv1.ListSessionsRequest{}, auth...))
	if err != nil || len(list.Msg.GetSessions()) != 1 {
		t.Fatalf("ListSessions %v, %v", list, err)
	}

	if _, err := e.client.SignOut(ctx, req(&yodauthv1.SignOutRequest{}, auth...)); err != nil {
		t.Fatal(err)
	}
	_, err = e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, auth...))
	if connect.CodeOf(err) != connect.CodeUnauthenticated || reason(t, err) != yodauthv1.Failure_REASON_UNAUTHENTICATED {
		t.Fatalf("after sign-out: %v", err)
	}
}

func TestBrowserFlow(t *testing.T) {
	e := setup(t)
	res := e.signIn(t, "ana@example.com", "Origin", app)
	if res.Msg.GetToken() != "" {
		t.Fatal("a browser caller must never see the token")
	}
	sc := res.Header().Get("Set-Cookie")
	for _, want := range []string{"__Host-session=exs_", "Path=/", "HttpOnly", "Secure", "SameSite=Lax"} {
		if !strings.Contains(sc, want) {
			t.Errorf("cookie %q lacks %q", sc, want)
		}
	}
	if strings.Contains(strings.ToLower(sc), "domain=") {
		t.Error("cookie must be host-only")
	}
	if res.Header().Get("Access-Control-Allow-Origin") != app || res.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Error("CORS headers missing")
	}
	cookie := strings.SplitN(sc, ";", 2)[0]
	got, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, "Origin", app, "Cookie", cookie))
	if err != nil {
		t.Fatal(err)
	}
	if got.Msg.GetSubject().GetEmail() != "ana@example.com" {
		t.Fatalf("GetSession %+v", got.Msg)
	}
	out, err := e.client.SignOut(ctx, req(&yodauthv1.SignOutRequest{}, "Origin", app, "Cookie", cookie))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Errorf("sign-out does not clear the cookie: %q", out.Header().Get("Set-Cookie"))
	}
}

func TestAmbiguousCredentials(t *testing.T) {
	e := setup(t)
	tok := e.signIn(t, "ana@example.com").Msg.GetToken()
	_, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, "Authorization", "Bearer "+tok, "Cookie", "__Host-session="+tok))
	if reason(t, err) != yodauthv1.Failure_REASON_AMBIGUOUS_CREDENTIALS {
		t.Fatalf("cookie plus bearer: %v", err)
	}
}

func TestFailsClosed(t *testing.T) {
	e := setup(t)
	for name, h := range map[string][]string{
		"none":         nil,
		"garbage":      {"Authorization", "Bearer nope"},
		"wrong scheme": {"Authorization", "Basic abc"},
		"stale cookie": {"Cookie", "__Host-session=exs_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"},
	} {
		if _, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, h...)); connect.CodeOf(err) != connect.CodeUnauthenticated {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestPublicIgnoresStaleCredential(t *testing.T) {
	e := setup(t)
	_, err := e.client.StartEmailLink(ctx, req(&yodauthv1.StartEmailLinkRequest{Email: "ana@example.com", Purpose: yodauthv1.LinkPurpose_LINK_PURPOSE_SIGN_IN},
		"Cookie", "__Host-session=exs_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"))
	if err != nil {
		t.Fatalf("a stale cookie blocked signing in: %v", err)
	}
}

func TestLinkGoneDetail(t *testing.T) {
	e := setup(t)
	_, err := e.client.RedeemEmailLink(ctx, req(&yodauthv1.RedeemEmailLinkRequest{Code: "exl_nope"}))
	if connect.CodeOf(err) != connect.CodeNotFound || reason(t, err) != yodauthv1.Failure_REASON_LINK_GONE {
		t.Fatalf("got %v", err)
	}
}

func TestStartNeedsPrincipalForVerify(t *testing.T) {
	e := setup(t)
	_, err := e.client.StartEmailLink(ctx, req(&yodauthv1.StartEmailLinkRequest{Email: "ana@example.com", Purpose: yodauthv1.LinkPurpose_LINK_PURPOSE_VERIFY_EMAIL}))
	if connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("anonymous verify_email: %v", err)
	}
	_, err = e.client.StartEmailLink(ctx, req(&yodauthv1.StartEmailLinkRequest{Email: "ana@example.com", Purpose: yodauthv1.LinkPurpose_LINK_PURPOSE_INVITE}))
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("invite through the API: %v", err)
	}
}

func TestRevokeSessionAndDisable(t *testing.T) {
	e := setup(t)
	a := e.signIn(t, "ana@example.com").Msg
	b := e.signIn(t, "ana@example.com").Msg
	authA := []string{"Authorization", "Bearer " + a.GetToken()}
	if _, err := e.client.RevokeSession(ctx, req(&yodauthv1.RevokeSessionRequest{SessionId: b.GetSession().GetId()}, authA...)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, "Authorization", "Bearer "+b.GetToken())); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatal("revoked session still works")
	}
	if err := e.srv.DisableSubject(ctx, a.GetSubject().GetId()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, authA...)); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatal("disabled subject's session still works")
	}
}

func TestFallback(t *testing.T) {
	e := setup(t)
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "legacy-subject", Email: "old@example.com"})
	got, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, "Authorization", "Bearer legacy-token"))
	if err != nil || got.Msg.GetSubject().GetId() != "legacy-subject" {
		t.Fatalf("fallback: %v, %v", got, err)
	}
}

func TestCrossOriginRefused(t *testing.T) {
	e := setup(t)
	body := strings.NewReader(`{"email":"ana@example.com","purpose":"LINK_PURPOSE_SIGN_IN"}`)
	r, _ := http.NewRequest(http.MethodPost, e.http.URL+yodauthv1connect.AuthServiceStartEmailLinkProcedure, body)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", "https://evil.example.net")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	resp, err := e.http.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden || resp.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("cross-origin POST got %d, ACAO %q", resp.StatusCode, resp.Header.Get("Access-Control-Allow-Origin"))
	}
}

func TestPreflight(t *testing.T) {
	e := setup(t)
	for origin, want := range map[string]string{app: app, "https://evil.example.net": ""} {
		r, _ := http.NewRequest(http.MethodOptions, e.http.URL+yodauthv1connect.AuthServiceGetSessionProcedure, nil)
		r.Header.Set("Origin", origin)
		r.Header.Set("Access-Control-Request-Method", "POST")
		resp, err := e.http.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != want {
			t.Errorf("preflight from %s: ACAO %q", origin, got)
		}
		if want != "" && !strings.Contains(resp.Header.Get("Access-Control-Allow-Headers"), "Authorization") {
			t.Error("preflight does not allow Authorization")
		}
	}
}

func TestNewValidates(t *testing.T) {
	c := authtest.NewClock()
	for name, tweak := range map[string]func(*connectauth.Config){
		"wildcard origin": func(cfg *connectauth.Config) { cfg.AppOrigins = []string{"*"} },
		"no origin":       func(cfg *connectauth.Config) { cfg.AppOrigins = nil },
		"http origin":     func(cfg *connectauth.Config) { cfg.AppOrigins = []string{"http://app.example.com"} },
		"origin path":     func(cfg *connectauth.Config) { cfg.AppOrigins = []string{app + "/x"} },
		"no limiter":      func(cfg *connectauth.Config) { cfg.Store.Limiter = nil },
		"bad cookie":      func(cfg *connectauth.Config) { cfg.CookieName = "a b" },
	} {
		cfg := config(memstore.New(c.Now), c, &outbox{})
		tweak(&cfg)
		if _, err := connectauth.New(cfg); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	cfg := config(memstore.New(c.Now), c, &outbox{})
	cfg.AppOrigins = []string{"http://localhost:3000"}
	if _, err := connectauth.New(cfg); err != nil {
		t.Errorf("localhost dev origin refused: %v", err)
	}
}
