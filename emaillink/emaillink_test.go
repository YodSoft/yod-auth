package emaillink_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/authtest"
	"github.com/YodSoft/yod-auth/emaillink"
	"github.com/YodSoft/yod-auth/session"
	"github.com/YodSoft/yod-auth/store"
	"github.com/YodSoft/yod-auth/store/memstore"
)

var ctx = context.Background()

type outbox struct {
	mu   sync.Mutex
	mail []yodauth.LinkMail
	fail error
}

func (o *outbox) SendLink(_ context.Context, m yodauth.LinkMail) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.fail != nil {
		return o.fail
	}
	o.mail = append(o.mail, m)
	return nil
}

func (o *outbox) last(t *testing.T) yodauth.LinkMail {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.mail) == 0 {
		t.Fatal("no mail sent")
	}
	return o.mail[len(o.mail)-1]
}

func (o *outbox) count() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.mail)
}

func code(t *testing.T, m yodauth.LinkMail) string {
	t.Helper()
	_, c, ok := strings.Cut(m.URL, "#code=")
	if !ok {
		t.Fatalf("no code in %q", m.URL)
	}
	return c
}

type events struct {
	mu  sync.Mutex
	log []yodauth.Event
}

func (e *events) Emit(_ context.Context, ev yodauth.Event) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.log = append(e.log, ev)
}

func (e *events) has(t yodauth.EventType) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, ev := range e.log {
		if ev.Type == t {
			return true
		}
	}
	return false
}

type env struct {
	flow   *emaillink.Flow
	store  store.Store
	clock  *authtest.Clock
	out    *outbox
	events *events
	admit  *atomic.Bool
}

func setup(t *testing.T, tweak ...func(*emaillink.Config)) env {
	t.Helper()
	c := authtest.NewClock()
	s := memstore.New(c.Now)
	e := env{store: s, clock: c, out: &outbox{}, events: &events{}, admit: &atomic.Bool{}}
	sm, err := session.New(s.Sessions, session.Config{Prefix: "exs", Now: c.Now, Events: e.events})
	if err != nil {
		t.Fatal(err)
	}
	e.admit.Store(true)
	cfg := emaillink.Config{
		RedeemURL: "https://app.example.com/auth/link",
		Prefix:    "exl",
		Admission: yodauth.AdmissionFunc(func(context.Context, yodauth.AdmissionRequest) (yodauth.Decision, error) {
			return yodauth.Decision(e.admit.Load()), nil
		}),
		Mailer: e.out,
		Events: e.events,
		Now:    c.Now,
	}
	for _, f := range tweak {
		f(&cfg)
	}
	e.flow, err = emaillink.New(s, sm, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func (e env) start(t *testing.T, email string) string {
	t.Helper()
	if err := e.flow.Start(ctx, emaillink.StartRequest{Email: email, Purpose: yodauth.PurposeSignIn, ContinuePath: "/home", IP: "192.0.2.1"}); err != nil {
		t.Fatal(err)
	}
	return code(t, e.out.last(t))
}

func TestSignInCreatesSubject(t *testing.T) {
	e := setup(t)
	m := func() yodauth.LinkMail { e.start(t, " Ana@Example.com"); return e.out.last(t) }()
	if m.To != "Ana@example.com" || !strings.HasPrefix(m.URL, "https://app.example.com/auth/link#code=exl_") {
		t.Fatalf("mail %+v", m)
	}
	if !m.ExpiresAt.Equal(e.clock.Now().Add(15 * time.Minute)) {
		t.Errorf("expires at %v", m.ExpiresAt)
	}
	res, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: code(t, m), UserAgent: "ua"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Created || res.Session == nil || res.ContinuePath != "/home" || res.Subject.Email != "Ana@example.com" || !res.Subject.EmailVerified() {
		t.Fatalf("result %+v", res)
	}
	if !e.events.has(yodauth.EventSubjectCreated) || !e.events.has(yodauth.EventSignedIn) {
		t.Error("missing events")
	}
}

func TestSignInExistingVerifiesEmail(t *testing.T) {
	e := setup(t)
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "imported-uid", Email: "ana@example.com"})
	res, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: e.start(t, "ana@example.com")})
	if err != nil {
		t.Fatal(err)
	}
	if res.Created || res.Subject.ID != "imported-uid" || !res.Subject.EmailVerified() {
		t.Fatalf("result %+v", res)
	}
	s, _ := e.store.Identities.ByID(ctx, "imported-uid")
	if !s.EmailVerified() {
		t.Fatal("e-mail not marked verified")
	}
}

func TestCodeIsSingleUse(t *testing.T) {
	e := setup(t)
	c := e.start(t, "ana@example.com")
	if _, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: c}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: c}); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatalf("second redemption: %v", err)
	}
}

func TestConcurrentRedeemIssuesOneSession(t *testing.T) {
	e := setup(t)
	c := e.start(t, "ana@example.com")
	var wins atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: c}); err == nil {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("%d redemptions succeeded", wins.Load())
	}
}

func TestCodeExpires(t *testing.T) {
	e := setup(t)
	c := e.start(t, "ana@example.com")
	e.clock.Advance(15 * time.Minute)
	if _, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: c}); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatalf("expired code: %v", err)
	}
}

func TestBadCodesAreLinkGone(t *testing.T) {
	e := setup(t)
	for _, c := range []string{"", "nope", "exs_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", "exl_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"} {
		if _, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: c}); !errors.Is(err, yodauth.ErrLinkGone) {
			t.Errorf("%q: %v", c, err)
		}
	}
}

func TestRefusalLooksLikeSuccess(t *testing.T) {
	e := setup(t)
	e.admit.Store(false)
	err := e.flow.Start(ctx, emaillink.StartRequest{Email: "stranger@example.com", Purpose: yodauth.PurposeSignIn})
	if err != nil {
		t.Fatalf("refusal must answer like success, got %v", err)
	}
	if e.out.count() != 0 {
		t.Fatal("refused address got a link")
	}
	if !e.events.has(yodauth.EventLinkRefused) {
		t.Fatal("refusal not in events")
	}
}

func TestMailFailureLooksLikeSuccess(t *testing.T) {
	e := setup(t)
	e.out.fail = errors.New("smtp down")
	if err := e.flow.Start(ctx, emaillink.StartRequest{Email: "ana@example.com", Purpose: yodauth.PurposeSignIn}); err != nil {
		t.Fatal(err)
	}
	if !e.events.has(yodauth.EventLinkMailFailed) {
		t.Fatal("mail failure not in events")
	}
}

func TestAdmissionAskedAgainAtRedeem(t *testing.T) {
	e := setup(t)
	c := e.start(t, "ana@example.com")
	e.admit.Store(false)
	if _, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: c}); !errors.Is(err, yodauth.ErrNotAdmitted) {
		t.Fatalf("redeem after admission was withdrawn: %v", err)
	}
	if s, _ := e.store.Identities.ByEmail(ctx, "ana@example.com"); s != nil {
		t.Fatal("subject created despite refusal")
	}
}

func TestDisabledSubject(t *testing.T) {
	e := setup(t)
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "u1", Email: "ana@example.com"})
	c := e.start(t, "ana@example.com")
	e.store.Identities.Disable(ctx, "u1", e.clock.Now())
	if _, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: c}); !errors.Is(err, yodauth.ErrDisabled) {
		t.Fatalf("disabled subject redeemed: %v", err)
	}
	n := e.out.count()
	if err := e.flow.Start(ctx, emaillink.StartRequest{Email: "ana@example.com", Purpose: yodauth.PurposeSignIn}); err != nil || e.out.count() != n {
		t.Fatal("disabled subject got a new link")
	}
}

func TestRateLimits(t *testing.T) {
	e := setup(t, func(c *emaillink.Config) {
		c.PerEmail = store.Rule{Limit: 2, Window: time.Minute}
		c.RedeemPerIP = store.Rule{Limit: 2, Window: time.Minute}
	})
	req := emaillink.StartRequest{Email: "ana@example.com", Purpose: yodauth.PurposeSignIn}
	e.flow.Start(ctx, req)
	e.flow.Start(ctx, req)
	err := e.flow.Start(ctx, req)
	var ye *yodauth.Error
	if !errors.As(err, &ye) || ye.Reason != yodauth.ReasonRateLimited || ye.RetryAfter <= 0 {
		t.Fatalf("third start: %v", err)
	}
	for range 2 {
		e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: "x", IP: "192.0.2.9"})
	}
	if _, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: "x", IP: "192.0.2.9"}); !errors.Is(err, yodauth.ErrRateLimited) {
		t.Fatalf("third redeem from one IP: %v", err)
	}
}

func TestVerifyEmail(t *testing.T) {
	e := setup(t)
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "u1", Email: "ana@example.com"})
	if err := e.flow.Start(ctx, emaillink.StartRequest{Email: "other@example.com", Purpose: yodauth.PurposeVerifyEmail, Subject: "u1"}); !errors.Is(err, yodauth.ErrInvalidArgument) {
		t.Fatalf("verify of another address: %v", err)
	}
	if err := e.flow.Start(ctx, emaillink.StartRequest{Email: "ana@example.com", Purpose: yodauth.PurposeVerifyEmail}); !errors.Is(err, yodauth.ErrInvalidArgument) {
		t.Fatalf("verify without subject: %v", err)
	}
	if err := e.flow.Start(ctx, emaillink.StartRequest{Email: "ana@example.com", Purpose: yodauth.PurposeVerifyEmail, Subject: "u1"}); err != nil {
		t.Fatal(err)
	}
	res, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: code(t, e.out.last(t))})
	if err != nil || res.Session != nil || !res.Subject.EmailVerified() {
		t.Fatalf("verify: %+v, %v", res, err)
	}
}

func TestChangeEmail(t *testing.T) {
	e := setup(t)
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "u1", Email: "old@example.com"})
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "u2", Email: "taken@example.com"})

	n := e.out.count()
	if err := e.flow.Start(ctx, emaillink.StartRequest{Email: "taken@example.com", Purpose: yodauth.PurposeChangeEmail, Subject: "u1"}); err != nil || e.out.count() != n {
		t.Fatal("a taken address must get no link and the same answer")
	}

	if err := e.flow.Start(ctx, emaillink.StartRequest{Email: "new@example.com", Purpose: yodauth.PurposeChangeEmail, Subject: "u1"}); err != nil {
		t.Fatal(err)
	}
	c := code(t, e.out.last(t))
	if _, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: c, Subject: "u2"}); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatalf("redeemed by another subject: %v", err)
	}
	// The forwarded attempt consumed it.
	if _, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: c, Subject: "u1"}); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatalf("link survived a foreign redemption: %v", err)
	}

	e.flow.Start(ctx, emaillink.StartRequest{Email: "new@example.com", Purpose: yodauth.PurposeChangeEmail, Subject: "u1"})
	res, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: code(t, e.out.last(t)), Subject: "u1"})
	if err != nil || res.Subject.Email != "new@example.com" {
		t.Fatalf("change: %+v, %v", res, err)
	}
}

func TestInviteTTL(t *testing.T) {
	e := setup(t)
	if err := e.flow.Start(ctx, emaillink.StartRequest{Email: "new@example.com", Purpose: yodauth.PurposeInvite}); err != nil {
		t.Fatal(err)
	}
	c := code(t, e.out.last(t))
	e.clock.Advance(6 * 24 * time.Hour)
	if _, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: c}); err != nil {
		t.Fatalf("invite expired early: %v", err)
	}
}

func TestStartValidates(t *testing.T) {
	e := setup(t)
	for name, req := range map[string]emaillink.StartRequest{
		"bad email":          {Email: "nope", Purpose: yodauth.PurposeSignIn},
		"bad purpose":        {Email: "ana@example.com", Purpose: "reset"},
		"open redirect":      {Email: "ana@example.com", Purpose: yodauth.PurposeSignIn, ContinuePath: "//evil.example.net/"},
		"subject on sign_in": {Email: "ana@example.com", Purpose: yodauth.PurposeSignIn, Subject: "u1"},
	} {
		if err := e.flow.Start(ctx, req); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestCheckContinuePath(t *testing.T) {
	for _, p := range []string{"", "/", "/a/b?c=d#e", "/%2F%2Fx"} {
		if err := emaillink.CheckContinuePath(p); err != nil {
			t.Errorf("%q refused", p)
		}
	}
	for _, p := range []string{"a", "//x", "/\\x", "https://x", "/\tx", "/x\ny", "javascript:alert(1)", " /x"} {
		if err := emaillink.CheckContinuePath(p); err == nil {
			t.Errorf("%q accepted", p)
		}
	}
}

func FuzzCheckContinuePath(f *testing.F) {
	f.Add("/a")
	f.Add("//a")
	f.Add("/\\a")
	f.Fuzz(func(t *testing.T, p string) {
		if emaillink.CheckContinuePath(p) != nil || p == "" {
			return
		}
		if p[0] != '/' || strings.HasPrefix(p, "//") || strings.Contains(p, "\\") {
			t.Fatalf("accepted %q", p)
		}
	})
}

func TestNewValidates(t *testing.T) {
	s := memstore.New(nil)
	sm, _ := session.New(s.Sessions, session.Config{Prefix: "exs"})
	base := emaillink.Config{RedeemURL: "https://app.example.com/l", Prefix: "exl", Admission: yodauth.AdmitAll, Mailer: &outbox{}}
	for name, tweak := range map[string]func(*emaillink.Config){
		"http":            func(c *emaillink.Config) { c.RedeemURL = "http://app.example.com/l" },
		"fragment":        func(c *emaillink.Config) { c.RedeemURL = "https://app.example.com/l#x" },
		"session prefix":  func(c *emaillink.Config) { c.Prefix = "exs" },
		"no mailer":       func(c *emaillink.Config) { c.Mailer = nil },
		"unknown purpose": func(c *emaillink.Config) { c.TTL = map[yodauth.Purpose]time.Duration{"x": time.Minute} },
	} {
		cfg := base
		tweak(&cfg)
		if _, err := emaillink.New(s, sm, cfg); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if _, err := emaillink.New(s, sm, base); err != nil {
		t.Fatal(err)
	}
}
