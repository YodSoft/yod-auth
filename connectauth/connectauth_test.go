package connectauth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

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
	mail []yodauth.LinkMail
}

func (o *outbox) Enqueue(_ context.Context, m yodauth.LinkMail) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.mail = append(o.mail, m)
	return nil
}

func (o *outbox) last(t *testing.T) yodauth.LinkMail {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	for i := len(o.mail) - 1; i >= 0; i-- {
		if o.mail[i].Kind == yodauth.MailLink {
			return o.mail[i]
		}
	}
	t.Fatal("no mail")
	return yodauth.LinkMail{}
}

func (o *outbox) code(t *testing.T) string {
	t.Helper()
	_, c, _ := strings.Cut(o.last(t).URL, "#code=")
	return c
}

// fallback stands for a hosted provider's tokens during a cut-over.
type fallback map[string]yodauth.Principal

func (f fallback) Authenticate(_ context.Context, tok string) (yodauth.Principal, bool, error) {
	p, ok := f[tok]
	return p, ok, nil
}

type env struct {
	srv    *connectauth.Server
	http   *httptest.Server
	client yodauthv1connect.AuthServiceClient
	out    *outbox
	store  store.Store
	clock  *authtest.Clock
}

func config(s store.Store, c *authtest.Clock, out *outbox) connectauth.Config {
	return connectauth.Config{
		Store:   s,
		Session: session.Config{Prefix: "exs"},
		EmailLink: emaillink.Config{
			RedeemURL: app + "/auth/link", Prefix: "exl", DefaultRoute: "home",
			Admission: yodauth.AdmitAll, Mailer: out,
		},
		AppOrigins: []string{app},
		ClientIP:   connectauth.PeerIP,
		Fallback: fallback{
			"legacy-token":    {Subject: "legacy-subject", Kind: yodauth.KindSession},
			"assistant-token": {Subject: "legacy-subject", Kind: yodauth.KindOAuthAccess, ClientID: "https://assistant.example.net"},
		},
		Now: c.Now,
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
	return env{srv: srv, http: h, client: yodauthv1connect.NewAuthServiceClient(h.Client(), h.URL), out: out, store: s, clock: c}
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
	if _, err := e.client.StartEmailLink(ctx, req(&yodauthv1.StartEmailLinkRequest{Email: email}, headers...)); err != nil {
		t.Fatal(err)
	}
	res, err := e.client.RedeemEmailLink(ctx, req(&yodauthv1.RedeemEmailLinkRequest{Code: e.out.code(t)}, headers...))
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func bearer(tok string) []string { return []string{"Authorization", "Bearer " + tok} }

func TestNativeFlow(t *testing.T) {
	e := setup(t)
	res := e.signIn(t, "ana@example.com")
	r := res.Msg.GetRedemption()
	if r.GetToken() == "" || res.Header().Get("Set-Cookie") != "" {
		t.Fatal("a native caller gets the token in the body and no cookie")
	}
	if !r.GetCreated() || !r.GetSubject().GetEmailVerified() || r.GetRoute() != "home" {
		t.Fatalf("redemption %+v", r)
	}
	want := e.clock.Now().Add(session.DefaultBearerLifetime.Idle)
	if !r.GetSession().GetExpiresAt().AsTime().Equal(want) {
		t.Fatalf("native session expires %v, want %v", r.GetSession().GetExpiresAt().AsTime(), want)
	}
	auth := bearer(r.GetToken())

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

func cookieOf(t *testing.T, h http.Header) string {
	t.Helper()
	sc := h.Get("Set-Cookie")
	if sc == "" {
		t.Fatal("no Set-Cookie")
	}
	return strings.SplitN(sc, ";", 2)[0]
}

func TestBrowserFlow(t *testing.T) {
	e := setup(t)
	origin := []string{"Origin", app}
	res := e.signIn(t, "ana@example.com", origin...)
	if res.Msg.GetRedemption().GetToken() != "" {
		t.Fatal("a browser caller must never see the token")
	}
	sc := res.Header().Get("Set-Cookie")
	maxAge := "Max-Age=" + strconv.Itoa(int(session.DefaultCookieLifetime.Idle.Seconds()))
	for _, want := range []string{"__Host-session=exs_", "Path=/", "HttpOnly", "Secure", "SameSite=Lax", maxAge} {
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
	cookie := cookieOf(t, res.Header())
	withCookie := append(origin, "Cookie", cookie)
	got, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, withCookie...))
	if err != nil {
		t.Fatal(err)
	}
	if got.Header().Get("Set-Cookie") != "" {
		t.Error("cookie re-issued before TouchEvery")
	}
	e.clock.Advance(2 * time.Hour)
	got, err = e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, withCookie...))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Header().Get("Set-Cookie"), maxAge) {
		t.Errorf("touch did not re-issue the cookie with a fresh Max-Age: %q", got.Header().Get("Set-Cookie"))
	}
	out, err := e.client.SignOut(ctx, req(&yodauthv1.SignOutRequest{}, withCookie...))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Errorf("sign-out does not clear the cookie: %q", out.Header().Get("Set-Cookie"))
	}
}

func TestShortCodeAndDescribe(t *testing.T) {
	e := setup(t)
	start, err := e.client.StartEmailLink(ctx, req(&yodauthv1.StartEmailLinkRequest{Email: "ana@example.com"}))
	if err != nil {
		t.Fatal(err)
	}
	d, err := e.client.DescribeEmailLink(ctx, req(&yodauthv1.DescribeEmailLinkRequest{Code: e.out.code(t)}))
	if err != nil || d.Msg.GetEmailMasked() != "a**@example.com" || d.Msg.GetPurpose() != yodauthv1.LinkPurpose_LINK_PURPOSE_SIGN_IN {
		t.Fatalf("describe %v, %v", d, err)
	}
	res, err := e.client.RedeemShortCode(ctx, req(&yodauthv1.RedeemShortCodeRequest{FlowId: start.Msg.GetFlowId(), ShortCode: e.out.last(t).ShortCode}))
	if err != nil || res.Msg.GetRedemption().GetToken() == "" {
		t.Fatalf("short code %v, %v", res, err)
	}
}

func TestAmbiguousCredentials(t *testing.T) {
	e := setup(t)
	tok := e.signIn(t, "ana@example.com").Msg.GetRedemption().GetToken()
	_, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, "Authorization", "Bearer "+tok, "Cookie", "__Host-session="+tok))
	if reason(t, err) != yodauthv1.Failure_REASON_AMBIGUOUS_CREDENTIALS {
		t.Fatalf("cookie plus library bearer: %v", err)
	}
	// A bearer only the Fallback knows is ignored beside a library cookie.
	got, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, "Authorization", "Bearer legacy-token", "Cookie", "__Host-session="+tok))
	if err != nil || got.Msg.GetSubject().GetEmail() != "ana@example.com" {
		t.Fatalf("cookie plus foreign bearer: %v, %v", got, err)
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

func TestWithoutMiddlewareNothingWorks(t *testing.T) {
	e := setup(t)
	mux := http.NewServeMux()
	mux.Handle(e.srv.Handler())
	bare := httptest.NewServer(mux)
	defer bare.Close()
	c := yodauthv1connect.NewAuthServiceClient(bare.Client(), bare.URL)
	_, err := c.StartEmailLink(ctx, req(&yodauthv1.StartEmailLinkRequest{Email: "ana@example.com"}))
	if connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("without middleware: %v", err)
	}
}

func TestPublicIgnoresStaleCredential(t *testing.T) {
	e := setup(t)
	_, err := e.client.StartEmailLink(ctx, req(&yodauthv1.StartEmailLinkRequest{Email: "ana@example.com"},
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

func TestEmailChangeNeedsRecentSignIn(t *testing.T) {
	e := setup(t)
	auth := bearer(e.signIn(t, "ana@example.com").Msg.GetRedemption().GetToken())
	if _, err := e.client.StartEmailChange(ctx, req(&yodauthv1.StartEmailChangeRequest{NewEmail: "new@example.com"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("anonymous change: %v", err)
	}
	if _, err := e.client.StartEmailChange(ctx, req(&yodauthv1.StartEmailChangeRequest{NewEmail: "new@example.com"}, auth...)); err != nil {
		t.Fatalf("fresh change: %v", err)
	}
	e.clock.Advance(11 * time.Minute)
	_, err := e.client.StartEmailChange(ctx, req(&yodauthv1.StartEmailChangeRequest{NewEmail: "new@example.com"}, auth...))
	if reason(t, err) != yodauthv1.Failure_REASON_STALE_SIGN_IN {
		t.Fatalf("stale change: %v", err)
	}
}

func TestAssistantTokenNeverReachesAuthService(t *testing.T) {
	e := setup(t)
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "legacy-subject", Email: "old@example.com"})
	for name, call := range map[string]func() error{
		"GetSession": func() error {
			_, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, bearer("assistant-token")...))
			return err
		},
		"StartEmailChange": func() error {
			_, err := e.client.StartEmailChange(ctx, req(&yodauthv1.StartEmailChangeRequest{NewEmail: "evil@example.net"}, bearer("assistant-token")...))
			return err
		},
		"SignOutEverywhere": func() error {
			_, err := e.client.SignOutEverywhere(ctx, req(&yodauthv1.SignOutEverywhereRequest{}, bearer("assistant-token")...))
			return err
		},
	} {
		if err := call(); reason(t, err) != yodauthv1.Failure_REASON_ASSISTANT_REFUSED {
			t.Errorf("%s with an assistant token: %v", name, err)
		}
	}
}

func TestFallbackAndExchange(t *testing.T) {
	e := setup(t)
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "legacy-subject", Email: "old@example.com"})
	got, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, bearer("legacy-token")...))
	if err != nil || got.Msg.GetSubject().GetId() != "legacy-subject" {
		t.Fatalf("fallback: %v, %v", got, err)
	}
	ex, err := e.client.ExchangeLegacyToken(ctx, req(&yodauthv1.ExchangeLegacyTokenRequest{LegacyToken: "legacy-token"}))
	if err != nil || ex.Msg.GetToken() == "" || ex.Msg.GetSession().GetMethod() != "legacy" {
		t.Fatalf("exchange: %v, %v", ex, err)
	}
	if ex.Msg.GetSession().GetAuthenticatedAt() != nil {
		t.Fatal("an exchanged session claims a sign-in nobody made here")
	}
	if _, err := e.client.ExchangeLegacyToken(ctx, req(&yodauthv1.ExchangeLegacyTokenRequest{LegacyToken: "legacy-token"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("second exchange: %v", err)
	}
	// The exchanged session works, and cannot pass step-up.
	auth := bearer(ex.Msg.GetToken())
	if _, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, auth...)); err != nil {
		t.Fatal(err)
	}
	_, err = e.client.StartEmailChange(ctx, req(&yodauthv1.StartEmailChangeRequest{NewEmail: "new@example.com"}, auth...))
	if reason(t, err) != yodauthv1.Failure_REASON_STALE_SIGN_IN {
		t.Fatalf("step-up on an exchanged session: %v", err)
	}
	// Disabling the subject stops its legacy tokens too.
	if err := e.srv.DisableSubject(ctx, "legacy-subject"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, bearer("legacy-token")...)); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("fallback for a disabled subject: %v", err)
	}
	if _, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, auth...)); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatal("exchanged session survived DisableSubject")
	}
}

func TestRevokeSessionAndSignOutEverywhere(t *testing.T) {
	e := setup(t)
	a := e.signIn(t, "ana@example.com").Msg.GetRedemption()
	e.clock.Advance(time.Second)
	b := e.signIn(t, "ana@example.com").Msg.GetRedemption()
	e.clock.Advance(time.Second)
	c := e.signIn(t, "ana@example.com").Msg.GetRedemption()
	if _, err := e.client.RevokeSession(ctx, req(&yodauthv1.RevokeSessionRequest{SessionId: b.GetSession().GetId()}, bearer(a.GetToken())...)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, bearer(b.GetToken())...)); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatal("revoked session still works")
	}
	if _, err := e.client.SignOutEverywhere(ctx, req(&yodauthv1.SignOutEverywhereRequest{}, bearer(a.GetToken())...)); err != nil {
		t.Fatal(err)
	}
	for _, x := range []*yodauthv1.Redemption{a, c} {
		if _, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, bearer(x.GetToken())...)); connect.CodeOf(err) != connect.CodeUnauthenticated {
			t.Fatal("session survived SignOutEverywhere")
		}
	}
}

func TestDeleteSubject(t *testing.T) {
	e := setup(t)
	r := e.signIn(t, "ana@example.com").Msg.GetRedemption()
	if err := e.srv.DeleteSubject(ctx, r.GetSubject().GetId()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, bearer(r.GetToken())...)); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatal("session survived DeleteSubject")
	}
	if s, _ := e.store.Identities.ByEmail(ctx, "ana@example.com"); s != nil {
		t.Fatal("subject survived")
	}
}

func TestCrossOriginRefused(t *testing.T) {
	e := setup(t)
	body := strings.NewReader(`{"email":"ana@example.com"}`)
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
		if resp.Header.Get("Vary") != "Origin" {
			t.Error("Vary: Origin missing")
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
		"no client ip":    func(cfg *connectauth.Config) { cfg.ClientIP = nil },
		"no tx":           func(cfg *connectauth.Config) { cfg.Store.Tx = nil },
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
