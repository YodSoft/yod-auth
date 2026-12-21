package mcpoauth_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/authtest"
	"github.com/YodSoft/yod-auth/mcpoauth"
	"github.com/YodSoft/yod-auth/store"
	"github.com/YodSoft/yod-auth/store/memstore"
)

const (
	issuer   = "https://api.example.com"
	resource = "https://api.example.com/mcp"
	clientID = "https://assistant.example.net/oauth/client.json"
	redirect = "https://assistant.example.net/oauth/callback"
	otherID  = "https://other.example.org/client.json"
	verifier = "a-verifier-that-is-long-enough-for-pkce-0123456789"
)

var ctx = context.Background()

func challenge(v string) string {
	s := sha256.Sum256([]byte(v))
	return base64.RawURLEncoding.EncodeToString(s[:])
}

type env struct {
	srv    *mcpoauth.Server
	h      http.Handler
	store  store.Store
	clock  *authtest.Clock
	events []yodauth.Event
}

func config(s store.Store, c *authtest.Clock, events *[]yodauth.Event) mcpoauth.Config {
	return mcpoauth.Config{
		Issuer: issuer, Resource: resource, ConsentURL: "https://app.example.com/connect",
		Clients: []mcpoauth.Client{
			{Name: "Example Assistant", ClientID: clientID, RedirectURIs: []string{redirect, "http://127.0.0.1/callback"}},
			{Name: "Other", ClientID: otherID, RedirectURIs: []string{"https://other.example.org/cb"}},
		},
		Scopes: []string{"read", "operate"}, DefaultScopes: []string{"read"},
		AllowedOrigins: []string{"https://app.example.com"},
		AccessPrefix:   "exa", RefreshPrefix: "exr",
		Store:    s,
		ClientIP: func(*http.Request) netip.Addr { return netip.MustParseAddr("192.0.2.1") },
		Events: yodauth.EventsFunc(func(_ context.Context, e yodauth.Event) {
			*events = append(*events, e)
		}),
		Now: c.Now,
	}
}

func setup(t testing.TB) *env {
	t.Helper()
	c := authtest.NewClock()
	s := memstore.New(c.Now)
	if _, err := s.Identities.Create(ctx, yodauth.NewSubject{ID: "id-1", Email: "ana@example.com", CreatedAt: c.Now()}); err != nil {
		t.Fatal(err)
	}
	e := &env{store: s, clock: c}
	srv, err := mcpoauth.New(config(s, c, &e.events))
	if err != nil {
		t.Fatal(err)
	}
	e.srv, e.h = srv, srv.Handler()
	return e
}

func (e *env) person() yodauth.Principal {
	return yodauth.Principal{Subject: "id-1", Kind: yodauth.KindSession, SessionID: "s1", AuthenticatedAt: e.clock.Now()}
}

func (e *env) get(target string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, target, nil)
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	return w
}

func authorizeQuery(mods ...func(url.Values)) string {
	q := url.Values{
		"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {redirect},
		"code_challenge": {challenge(verifier)}, "code_challenge_method": {"S256"},
		"state": {"xyz"}, "resource": {resource}, "scope": {"read operate"},
	}
	for _, m := range mods {
		m(q)
	}
	return issuer + "/oauth/authorize?" + q.Encode()
}

func location(t *testing.T, w *httptest.ResponseRecorder) *url.URL {
	t.Helper()
	if w.Code != http.StatusSeeOther {
		t.Fatalf("status %d, body %q", w.Code, w.Body.String())
	}
	u, err := url.Parse(w.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func bindingCookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Name == "__Host-oauth-binding" {
			if !c.Secure || !c.HttpOnly || c.Path != "/" || c.SameSite != http.SameSiteLaxMode {
				t.Errorf("binding cookie attributes: %+v", c)
			}
			return c
		}
	}
	t.Fatal("no binding cookie")
	return nil
}

func headers(c *http.Cookie) http.Header {
	h := http.Header{}
	h.Add("Cookie", c.Name+"="+c.Value)
	return h
}

// start runs /oauth/authorize and returns the request id and the binding cookie.
func (e *env) start(t *testing.T, mods ...func(url.Values)) (string, *http.Cookie) {
	t.Helper()
	w := e.get(authorizeQuery(mods...))
	loc := location(t, w)
	if loc.Host != "app.example.com" || loc.Path != "/connect" {
		t.Fatalf("redirected to %s", loc)
	}
	return loc.Query().Get("request"), bindingCookie(t, w)
}

// consent allows the request and follows the browser to the client, returning the code.
func (e *env) consent(t *testing.T, id string, b *http.Cookie, scopes ...string) string {
	t.Helper()
	next, err := e.srv.Decide(ctx, e.person(), id, e.srv.BindingFrom(headers(b)), true, scopes)
	if err != nil {
		t.Fatal(err)
	}
	loc := location(t, e.get(next, b))
	q := loc.Query()
	if loc.String()[:len(redirect)] != redirect || q.Get("state") != "xyz" || q.Get("iss") != issuer || q.Get("code") == "" {
		t.Fatalf("client redirect %s", loc)
	}
	return q.Get("code")
}

type tokenResp struct {
	Status  int
	Error   string `json:"error"`
	Access  string `json:"access_token"`
	Type    string `json:"token_type"`
	Expires int64  `json:"expires_in"`
	Refresh string `json:"refresh_token"`
	Scope   string `json:"scope"`
}

func (e *env) token(t *testing.T, form url.Values) tokenResp {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, issuer+"/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	var out tokenResp
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("token body %q: %v", w.Body.String(), err)
	}
	out.Status = w.Code
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Error("token answer is cacheable")
	}
	return out
}

func exchange(code string) url.Values {
	return url.Values{
		"grant_type": {"authorization_code"}, "code": {code}, "client_id": {clientID},
		"redirect_uri": {redirect}, "code_verifier": {verifier}, "resource": {resource},
	}
}

func refreshForm(tok string) url.Values {
	return url.Values{"grant_type": {"refresh_token"}, "refresh_token": {tok}, "client_id": {clientID}}
}

// connect runs the whole flow and returns the first token answer.
func (e *env) connect(t *testing.T, scopes ...string) tokenResp {
	t.Helper()
	id, b := e.start(t)
	res := e.token(t, exchange(e.consent(t, id, b, scopes...)))
	if res.Status != http.StatusOK {
		t.Fatalf("exchange: %+v", res)
	}
	return res
}

func (e *env) guard(t *testing.T, scope, tok string, origin ...string) (*httptest.ResponseRecorder, yodauth.Principal) {
	t.Helper()
	var got yodauth.Principal
	h := e.srv.Guard(scope, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = yodauth.PrincipalFrom(r.Context())
	}))
	r := httptest.NewRequest(http.MethodPost, resource, nil)
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	for _, o := range origin {
		r.Header.Set("Origin", o)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w, got
}

func TestMetadata(t *testing.T) {
	e := setup(t)
	for _, path := range []string{"/.well-known/oauth-protected-resource", "/.well-known/oauth-protected-resource/mcp"} {
		w := e.get(issuer + path)
		var doc map[string]any
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &doc) != nil {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
		if doc["resource"] != resource || doc["authorization_servers"].([]any)[0] != issuer {
			t.Errorf("%s: %v", path, doc)
		}
		if w.Header().Get("Access-Control-Allow-Origin") != "*" {
			t.Errorf("%s: no CORS", path)
		}
	}
	w := e.get(issuer + "/.well-known/oauth-authorization-server")
	var doc map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["issuer"] != issuer || doc["token_endpoint"] != issuer+"/oauth/token" ||
		doc["client_id_metadata_document_supported"] != true ||
		doc["code_challenge_methods_supported"].([]any)[0] != "S256" ||
		doc["authorization_response_iss_parameter_supported"] != true {
		t.Errorf("authorization server metadata: %v", doc)
	}
}

func TestFullFlow(t *testing.T) {
	e := setup(t)
	id, b := e.start(t)
	info, err := e.srv.Request(ctx, id, e.srv.BindingFrom(headers(b)))
	if err != nil {
		t.Fatal(err)
	}
	if info.ClientName != "Example Assistant" || info.Loopback || strings.Join(info.Scopes, " ") != "read operate" || info.Resource != resource {
		t.Errorf("request info %+v", info)
	}
	res := e.token(t, exchange(e.consent(t, id, b)))
	if res.Status != http.StatusOK || res.Type != "Bearer" || res.Expires != 3600 || res.Scope != "read operate" ||
		!strings.HasPrefix(res.Access, "exa_") || !strings.HasPrefix(res.Refresh, "exr_") {
		t.Fatalf("token answer %+v", res)
	}
	w, p := e.guard(t, "operate", res.Access)
	if w.Code != http.StatusOK || p.Subject != "id-1" || p.Kind != yodauth.KindOAuthAccess || p.ClientID != clientID ||
		p.Resource != resource || !p.AuthenticatedAt.IsZero() || p.GrantID == "" {
		t.Fatalf("guard: %d %+v", w.Code, p)
	}
	if err := yodauth.RequireRecentSignIn(p, e.clock.Now(), time.Hour); err == nil {
		t.Error("an assistant passed step-up")
	}
	grants, _ := e.srv.Grants(ctx, "id-1")
	if len(grants) != 1 || grants[0].ClientName != "Example Assistant" || grants[0].ID != p.GrantID {
		t.Errorf("grants %+v", grants)
	}
}

func TestAuthorizeRefusals(t *testing.T) {
	e := setup(t)
	noRedirect := map[string]func(url.Values){
		"unknown client":      func(q url.Values) { q.Set("client_id", "https://evil.example/c.json") },
		"foreign redirect":    func(q url.Values) { q.Set("redirect_uri", "https://evil.example/cb") },
		"other client's uri":  func(q url.Values) { q.Set("redirect_uri", "https://other.example.org/cb") },
		"redirect with extra": func(q url.Values) { q.Set("redirect_uri", redirect+"/x") },
		"repeated parameter":  func(q url.Values) { q.Add("scope", "read") },
	}
	for name, m := range noRedirect {
		w := e.get(authorizeQuery(m))
		if w.Code != http.StatusBadRequest || w.Header().Get("Location") != "" {
			t.Errorf("%s: %d %s", name, w.Code, w.Header().Get("Location"))
		}
	}
	toClient := map[string]struct {
		mod  func(url.Values)
		code string
	}{
		"implicit":        {func(q url.Values) { q.Set("response_type", "token") }, "unsupported_response_type"},
		"no pkce":         {func(q url.Values) { q.Del("code_challenge") }, "invalid_request"},
		"plain pkce":      {func(q url.Values) { q.Set("code_challenge_method", "plain") }, "invalid_request"},
		"short challenge": {func(q url.Values) { q.Set("code_challenge", "abc") }, "invalid_request"},
		"no resource":     {func(q url.Values) { q.Del("resource") }, "invalid_target"},
		"other resource":  {func(q url.Values) { q.Set("resource", "https://api.example.com/other") }, "invalid_target"},
		"unknown scope":   {func(q url.Values) { q.Set("scope", "read admin") }, "invalid_scope"},
	}
	for name, c := range toClient {
		loc := location(t, e.get(authorizeQuery(c.mod)))
		if loc.Host != "assistant.example.net" || loc.Query().Get("error") != c.code || loc.Query().Get("iss") != issuer || loc.Query().Get("state") != "xyz" {
			t.Errorf("%s: %s", name, loc)
		}
	}
}

func TestLoopbackRedirectAnyPort(t *testing.T) {
	e := setup(t)
	cb := "http://127.0.0.1:53682/callback"
	id, b := e.start(t, func(q url.Values) { q.Set("redirect_uri", cb) })
	info, err := e.srv.Request(ctx, id, e.srv.BindingFrom(headers(b)))
	if err != nil || !info.Loopback || info.RedirectURI != cb {
		t.Fatalf("%+v %v", info, err)
	}
	for _, bad := range []string{"http://127.0.0.1:53682/other", "http://localhost:53682/callback", "https://127.0.0.1:53682/callback"} {
		if w := e.get(authorizeQuery(func(q url.Values) { q.Set("redirect_uri", bad) })); w.Code != http.StatusBadRequest {
			t.Errorf("%s accepted", bad)
		}
	}
}

func TestDefaultScopes(t *testing.T) {
	e := setup(t)
	id, b := e.start(t, func(q url.Values) { q.Del("scope") })
	info, _ := e.srv.Request(ctx, id, e.srv.BindingFrom(headers(b)))
	if strings.Join(info.Scopes, " ") != "read" {
		t.Errorf("default scopes %v", info.Scopes)
	}
}

func TestBindingCookie(t *testing.T) {
	e := setup(t)
	id, b := e.start(t)
	_, other := e.start(t)
	if _, err := e.srv.Request(ctx, id, other.Value); !errors.Is(err, yodauth.ErrRequestGone) {
		t.Errorf("Request from another browser: %v", err)
	}
	if _, err := e.srv.Decide(ctx, e.person(), id, "", true, nil); !errors.Is(err, yodauth.ErrRequestGone) {
		t.Errorf("Decide without the cookie: %v", err)
	}
	next, err := e.srv.Decide(ctx, e.person(), id, b.Value, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	// The consent link forwarded to someone else: their browser has its own cookie, or none.
	if w := e.get(next, other); w.Code != http.StatusBadRequest {
		t.Errorf("complete with another browser's cookie: %d", w.Code)
	}
	if w := e.get(next, b); w.Code != http.StatusBadRequest {
		t.Errorf("the ticket survived a failed completion: %d", w.Code)
	}
}

func TestDecideIsOneShot(t *testing.T) {
	e := setup(t)
	id, b := e.start(t)
	if _, err := e.srv.Decide(ctx, e.person(), id, b.Value, true, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := e.srv.Decide(ctx, e.person(), id, b.Value, true, nil); !errors.Is(err, yodauth.ErrRequestGone) {
		t.Errorf("second decision: %v", err)
	}
	if _, err := e.srv.Request(ctx, id, b.Value); !errors.Is(err, yodauth.ErrRequestGone) {
		t.Errorf("decided request still shown: %v", err)
	}
}

func TestTicketIsOneShot(t *testing.T) {
	e := setup(t)
	id, b := e.start(t)
	next, err := e.srv.Decide(ctx, e.person(), id, b.Value, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	location(t, e.get(next, b))
	if w := e.get(next, b); w.Code != http.StatusBadRequest {
		t.Errorf("ticket used twice: %d", w.Code)
	}
}

func TestDecideNeedsRecentSignIn(t *testing.T) {
	e := setup(t)
	id, b := e.start(t)
	stale := e.person()
	stale.AuthenticatedAt = e.clock.Now().Add(-11 * time.Minute)
	if _, err := e.srv.Decide(ctx, stale, id, b.Value, true, nil); !errors.Is(err, yodauth.ErrStaleSignIn) {
		t.Fatalf("stale sign-in: %v", err)
	}
	assistant := yodauth.Principal{Subject: "id-1", Kind: yodauth.KindOAuthAccess}
	if _, err := e.srv.Decide(ctx, assistant, id, b.Value, true, nil); !errors.Is(err, yodauth.ErrAssistantRefused) {
		t.Fatalf("assistant deciding: %v", err)
	}
	// Refusals did not burn the request; denying needs no step-up.
	next, err := e.srv.Decide(ctx, stale, id, b.Value, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	loc := location(t, e.get(next, b))
	if loc.Query().Get("error") != "access_denied" || loc.Query().Get("code") != "" {
		t.Errorf("denied: %s", loc)
	}
}

func TestDecideNarrowsScopes(t *testing.T) {
	e := setup(t)
	res := e.connect(t, "read")
	if res.Scope != "read" {
		t.Fatalf("scope %q", res.Scope)
	}
	w, _ := e.guard(t, "operate", res.Access)
	if w.Code != http.StatusForbidden || !strings.Contains(w.Header().Get("WWW-Authenticate"), `error="insufficient_scope"`) {
		t.Errorf("missing scope: %d %q", w.Code, w.Header().Get("WWW-Authenticate"))
	}
	if w, _ := e.guard(t, "read", res.Access); w.Code != http.StatusOK {
		t.Errorf("granted scope: %d", w.Code)
	}
	id, b := e.start(t, func(q url.Values) { q.Set("scope", "read") })
	if _, err := e.srv.Decide(ctx, e.person(), id, b.Value, true, []string{"operate"}); !errors.Is(err, yodauth.ErrInvalidArgument) {
		t.Errorf("granting an unrequested scope: %v", err)
	}
}

func TestCodeSingleUseAndReuseRevokes(t *testing.T) {
	e := setup(t)
	id, b := e.start(t)
	code := e.consent(t, id, b)
	first := e.token(t, exchange(code))
	if first.Status != http.StatusOK {
		t.Fatal(first)
	}
	if again := e.token(t, exchange(code)); again.Status != http.StatusBadRequest || again.Error != "invalid_grant" {
		t.Fatalf("second exchange: %+v", again)
	}
	if w, _ := e.guard(t, "", first.Access); w.Code != http.StatusUnauthorized {
		t.Errorf("the grant of a reused code still works: %d", w.Code)
	}
	if r := e.token(t, refreshForm(first.Refresh)); r.Error != "invalid_grant" {
		t.Errorf("refresh after code reuse: %+v", r)
	}
	if e.events[len(e.events)-1].Type != yodauth.EventCodeReused {
		t.Errorf("events %v", e.events)
	}
}

func TestCodeChecks(t *testing.T) {
	cases := map[string]func(url.Values){
		"wrong verifier":  func(f url.Values) { f.Set("code_verifier", verifier+"x") },
		"no verifier":     func(f url.Values) { f.Del("code_verifier") },
		"other redirect":  func(f url.Values) { f.Set("redirect_uri", "http://127.0.0.1/callback") },
		"other client":    func(f url.Values) { f.Set("client_id", otherID) },
		"other resource":  func(f url.Values) { f.Set("resource", "https://api.example.com/other") },
		"unknown client":  func(f url.Values) { f.Set("client_id", "https://evil.example/c.json") },
		"repeated":        func(f url.Values) { f.Add("code_verifier", verifier) },
		"unknown grant":   func(f url.Values) { f.Set("grant_type", "password") },
		"verifier as is ": func(f url.Values) { f.Set("code_verifier", challenge(verifier)) },
	}
	for name, mod := range cases {
		t.Run(name, func(t *testing.T) {
			e := setup(t)
			id, b := e.start(t)
			code := e.consent(t, id, b)
			f := exchange(code)
			mod(f)
			if r := e.token(t, f); r.Status == http.StatusOK || r.Access != "" {
				t.Fatalf("accepted: %+v", r)
			}
			// A failed exchange spends the code all the same, except where the request never got
			// as far as the code.
			r := e.token(t, exchange(code))
			spent := !strings.HasPrefix(name, "unknown") && name != "repeated" && name != "other resource"
			if spent != (r.Status != http.StatusOK) {
				t.Errorf("after the failure the right exchange gave %+v", r)
			}
		})
	}
}

func TestCodeExpires(t *testing.T) {
	e := setup(t)
	id, b := e.start(t)
	code := e.consent(t, id, b)
	e.clock.Advance(61 * time.Second)
	if r := e.token(t, exchange(code)); r.Error != "invalid_grant" {
		t.Errorf("expired code: %+v", r)
	}
}

func TestDisabledSubjectGetsNoToken(t *testing.T) {
	e := setup(t)
	id, b := e.start(t)
	code := e.consent(t, id, b)
	if err := e.store.Identities.Disable(ctx, "id-1", e.clock.Now()); err != nil {
		t.Fatal(err)
	}
	if r := e.token(t, exchange(code)); r.Error != "invalid_grant" {
		t.Errorf("token for a disabled subject: %+v", r)
	}
}

func TestRefreshRotates(t *testing.T) {
	e := setup(t)
	first := e.connect(t)
	e.clock.Advance(time.Minute)
	second := e.token(t, refreshForm(first.Refresh))
	if second.Status != http.StatusOK || second.Refresh == first.Refresh || second.Access == first.Access || second.Scope != "read operate" {
		t.Fatalf("refresh: %+v", second)
	}
	third := e.token(t, refreshForm(second.Refresh))
	if third.Status != http.StatusOK {
		t.Fatalf("refresh of the new token: %+v", third)
	}
	if w, _ := e.guard(t, "", third.Access); w.Code != http.StatusOK {
		t.Errorf("new access token: %d", w.Code)
	}
}

func TestRefreshRetryWithinGraceGetsTheSamePair(t *testing.T) {
	e := setup(t)
	first := e.connect(t)
	second := e.token(t, refreshForm(first.Refresh))
	e.clock.Advance(20 * time.Second)
	retry := e.token(t, refreshForm(first.Refresh))
	if retry.Status != http.StatusOK || retry.Access != second.Access || retry.Refresh != second.Refresh {
		t.Fatalf("retry within grace: %+v, first answer %+v", retry, second)
	}
	if retry.Expires != 3600-20 {
		t.Errorf("expires_in %d", retry.Expires)
	}
	if w, _ := e.guard(t, "", second.Access); w.Code != http.StatusOK {
		t.Error("a retry within grace revoked the grant")
	}
}

func TestRefreshReplayAfterGraceRevokesTheGrant(t *testing.T) {
	e := setup(t)
	first := e.connect(t)
	second := e.token(t, refreshForm(first.Refresh))
	e.clock.Advance(31 * time.Second)
	if r := e.token(t, refreshForm(first.Refresh)); r.Error != "invalid_grant" {
		t.Fatalf("replay: %+v", r)
	}
	if w, _ := e.guard(t, "", second.Access); w.Code != http.StatusUnauthorized {
		t.Errorf("the grant survived a replay: %d", w.Code)
	}
	if r := e.token(t, refreshForm(second.Refresh)); r.Error != "invalid_grant" {
		t.Errorf("refresh after replay: %+v", r)
	}
	if e.events[len(e.events)-1].Type != yodauth.EventRefreshReused {
		t.Errorf("events %v", e.events)
	}
}

func TestRefreshChecks(t *testing.T) {
	e := setup(t)
	first := e.connect(t)
	other := refreshForm(first.Refresh)
	other.Set("client_id", otherID)
	if r := e.token(t, other); r.Error != "invalid_grant" {
		t.Errorf("another client's refresh: %+v", r)
	}
	res := refreshForm(first.Refresh)
	res.Set("resource", "https://api.example.com/other")
	if r := e.token(t, res); r.Error != "invalid_target" {
		t.Errorf("another resource: %+v", r)
	}
	if r := e.token(t, refreshForm(first.Access)); r.Error != "invalid_grant" {
		t.Errorf("access token as refresh: %+v", r)
	}
	// None of those spent it.
	if r := e.token(t, refreshForm(first.Refresh)); r.Status != http.StatusOK {
		t.Errorf("refresh after refusals: %+v", r)
	}
	e.clock.Advance(31 * 24 * time.Hour)
	if r := e.token(t, refreshForm(first.Refresh)); r.Error != "invalid_grant" {
		t.Errorf("expired refresh: %+v", r)
	}
}

func TestGuard(t *testing.T) {
	e := setup(t)
	res := e.connect(t)
	w, _ := e.guard(t, "read", "")
	if w.Code != http.StatusUnauthorized ||
		w.Header().Get("WWW-Authenticate") != `Bearer resource_metadata="https://api.example.com/.well-known/oauth-protected-resource/mcp", scope="read"` {
		t.Errorf("no token: %d %q", w.Code, w.Header().Get("WWW-Authenticate"))
	}
	if w, _ := e.guard(t, "read", "exa_bogus"); w.Code != http.StatusUnauthorized || !strings.Contains(w.Header().Get("WWW-Authenticate"), `error="invalid_token"`) {
		t.Errorf("bad token: %d %q", w.Code, w.Header().Get("WWW-Authenticate"))
	}
	if w, _ := e.guard(t, "read", res.Refresh); w.Code != http.StatusUnauthorized {
		t.Errorf("refresh token as access: %d", w.Code)
	}
	if w, _ := e.guard(t, "read", res.Access, "https://evil.example"); w.Code != http.StatusForbidden {
		t.Errorf("foreign origin: %d", w.Code)
	}
	if w, _ := e.guard(t, "read", res.Access, "https://app.example.com"); w.Code != http.StatusOK {
		t.Errorf("allowed origin: %d", w.Code)
	}
	e.clock.Advance(time.Hour)
	if w, _ := e.guard(t, "read", res.Access); w.Code != http.StatusUnauthorized {
		t.Errorf("expired access token: %d", w.Code)
	}
}

func TestGuardRefusesAnotherResource(t *testing.T) {
	e := setup(t)
	res := e.connect(t)
	cfg := config(e.store, e.clock, &e.events)
	cfg.Resource = "https://api.example.com/other-mcp"
	other, err := mcpoauth.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, cfg.Resource, nil)
	r.Header.Set("Authorization", "Bearer "+res.Access)
	other.Guard("", http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("served") })).ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("token for another resource: %d", w.Code)
	}
}

func TestRevokeGrantAndDisabledSubject(t *testing.T) {
	e := setup(t)
	a := e.connect(t)
	b := e.connect(t)
	grants, _ := e.srv.Grants(ctx, "id-1")
	if len(grants) != 2 {
		t.Fatalf("grants %+v", grants)
	}
	_, pa := e.guard(t, "", a.Access)
	if err := e.srv.RevokeGrant(ctx, "someone-else", pa.GrantID); !errors.Is(err, yodauth.ErrNotFound) {
		t.Errorf("revoking another subject's grant: %v", err)
	}
	if err := e.srv.RevokeGrant(ctx, "id-1", pa.GrantID); err != nil {
		t.Fatal(err)
	}
	if w, _ := e.guard(t, "", a.Access); w.Code != http.StatusUnauthorized {
		t.Error("revoked grant's token works")
	}
	if r := e.token(t, refreshForm(a.Refresh)); r.Error != "invalid_grant" {
		t.Error("revoked grant refreshes")
	}
	if w, _ := e.guard(t, "", b.Access); w.Code != http.StatusOK {
		t.Error("revoking one grant revoked another")
	}
	if err := e.store.Identities.Disable(ctx, "id-1", e.clock.Now()); err != nil {
		t.Fatal(err)
	}
	if w, _ := e.guard(t, "", b.Access); w.Code != http.StatusUnauthorized {
		t.Error("a disabled subject's assistant still works")
	}
}

func TestRateLimit(t *testing.T) {
	e := setup(t)
	for range 60 {
		e.get(authorizeQuery())
	}
	if w := e.get(authorizeQuery()); w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Errorf("61st authorize: %d", w.Code)
	}
}

func TestNewValidates(t *testing.T) {
	c := authtest.NewClock()
	var ev []yodauth.Event
	base := func() mcpoauth.Config { return config(memstore.New(c.Now), c, &ev) }
	bad := map[string]func(*mcpoauth.Config){
		"issuer with path":   func(c *mcpoauth.Config) { c.Issuer = issuer + "/auth" },
		"http issuer":        func(c *mcpoauth.Config) { c.Issuer = "http://api.example.com" },
		"no resource":        func(c *mcpoauth.Config) { c.Resource = "" },
		"no consent":         func(c *mcpoauth.Config) { c.ConsentURL = "" },
		"no clients":         func(c *mcpoauth.Config) { c.Clients = nil },
		"http client id":     func(c *mcpoauth.Config) { c.Clients[0].ClientID = "http://assistant.example.net/c.json" },
		"http redirect":      func(c *mcpoauth.Config) { c.Clients[0].RedirectURIs = []string{"http://assistant.example.net/cb"} },
		"no scopes":          func(c *mcpoauth.Config) { c.Scopes = nil },
		"unknown default":    func(c *mcpoauth.Config) { c.DefaultScopes = []string{"admin"} },
		"same prefixes":      func(c *mcpoauth.Config) { c.RefreshPrefix = c.AccessPrefix },
		"no ClientIP":        func(c *mcpoauth.Config) { c.ClientIP = nil },
		"no grants in store": func(c *mcpoauth.Config) { c.Store.OAuthGrants = nil },
	}
	for name, m := range bad {
		cfg := base()
		m(&cfg)
		if _, err := mcpoauth.New(cfg); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if _, err := mcpoauth.New(base()); err != nil {
		t.Fatal(err)
	}
}
