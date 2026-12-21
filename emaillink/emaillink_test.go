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

const ip = "192.0.2.1"

type outbox struct {
	mu   sync.Mutex
	mail []yodauth.LinkMail
	fail error
}

func (o *outbox) Enqueue(_ context.Context, m yodauth.LinkMail) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.fail != nil {
		return o.fail
	}
	o.mail = append(o.mail, m)
	return nil
}

func (o *outbox) links() []yodauth.LinkMail {
	o.mu.Lock()
	defer o.mu.Unlock()
	var out []yodauth.LinkMail
	for _, m := range o.mail {
		if m.Kind == yodauth.MailLink {
			out = append(out, m)
		}
	}
	return out
}

func (o *outbox) last(t *testing.T) yodauth.LinkMail {
	t.Helper()
	l := o.links()
	if len(l) == 0 {
		t.Fatal("no link mail queued")
	}
	return l[len(l)-1]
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
	flow    *emaillink.Flow
	store   store.Store
	clock   *authtest.Clock
	out     *outbox
	events  *events
	admit   *atomic.Bool
	created *atomic.Int32
	hookErr *atomic.Pointer[error]
}

func setup(t *testing.T, tweak ...func(*emaillink.Config)) env {
	t.Helper()
	c := authtest.NewClock()
	s := memstore.New(c.Now)
	e := env{store: s, clock: c, out: &outbox{}, events: &events{}, admit: &atomic.Bool{}, created: &atomic.Int32{}, hookErr: &atomic.Pointer[error]{}}
	e.admit.Store(true)
	sm, err := session.New(s.Sessions, session.Config{Prefix: "exs", Now: c.Now, Events: e.events})
	if err != nil {
		t.Fatal(err)
	}
	cfg := emaillink.Config{
		RedeemURL:    "https://app.example.com/auth/link",
		Prefix:       "exl",
		Routes:       []string{"connect-assistant"},
		DefaultRoute: "home",
		Admission: yodauth.AdmissionFunc(func(context.Context, yodauth.AdmissionRequest) (yodauth.Decision, error) {
			return yodauth.Decision(e.admit.Load()), nil
		}),
		Mailer: e.out,
		OnSubjectCreated: func(context.Context, yodauth.Subject) error {
			if p := e.hookErr.Load(); p != nil {
				return *p
			}
			e.created.Add(1)
			return nil
		},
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

func (e env) start(t *testing.T, email string) (flowID string, m yodauth.LinkMail) {
	t.Helper()
	id, err := e.flow.Start(ctx, emaillink.StartRequest{Email: email, Route: "connect-assistant", IP: ip})
	if err != nil {
		t.Fatal(err)
	}
	return id, e.out.last(t)
}

func (e env) redeem(c string) (emaillink.Result, error) {
	return e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: c, IP: ip, UserAgent: "ua", Transport: store.TransportBearer})
}

func TestSignInCreatesSubject(t *testing.T) {
	e := setup(t)
	flowID, m := e.start(t, " Ana@Example.com")
	if flowID == "" || m.To != "ana@example.com" || !strings.HasPrefix(m.URL, "https://app.example.com/auth/link#code=exl_") {
		t.Fatalf("flow %q, mail %+v", flowID, m)
	}
	if len(m.ShortCode) != 6 || strings.Trim(m.ShortCode, "0123456789") != "" {
		t.Errorf("short code %q", m.ShortCode)
	}
	if !m.ExpiresAt.Equal(e.clock.Now().Add(15*time.Minute)) || m.Route != "connect-assistant" {
		t.Errorf("mail %+v", m)
	}
	res, err := e.redeem(code(t, m))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Created || res.Session == nil || res.Route != "connect-assistant" || res.Subject.Email != "ana@example.com" || !res.Subject.EmailVerified() {
		t.Fatalf("result %+v", res)
	}
	if e.created.Load() != 1 || !e.events.has(yodauth.EventSubjectCreated) || !e.events.has(yodauth.EventSignedIn) {
		t.Error("hook or events missing")
	}
}

func TestOnSubjectCreatedFailureRollsBack(t *testing.T) {
	e := setup(t)
	boom := errors.New("profile insert failed")
	e.hookErr.Store(&boom)
	_, m := e.start(t, "ana@example.com")
	if _, err := e.redeem(code(t, m)); !errors.Is(err, boom) {
		t.Fatalf("redeem: %v", err)
	}
	if s, _ := e.store.Identities.ByEmail(ctx, "ana@example.com"); s != nil {
		t.Fatal("subject committed although the product's hook failed")
	}
	if rows, _ := e.store.Sessions.ListFor(ctx, "any"); len(rows) != 0 {
		t.Fatal("session committed")
	}
}

func TestFirstVerificationClaimsTheSubject(t *testing.T) {
	e := setup(t)
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "u1", Email: "ana@example.com"})
	e.store.Passwords.Set(ctx, "u1", "$planted")
	e.store.Identities.LinkExternal(ctx, "u1", "https://idp.example.com", "squatter")
	_, m := e.start(t, "ana@example.com")
	res, err := e.redeem(code(t, m))
	if err != nil {
		t.Fatal(err)
	}
	if res.Created || res.Subject.ID != "u1" || !res.Subject.EmailVerified() {
		t.Fatalf("result %+v", res)
	}
	if phc, _ := e.store.Passwords.Get(ctx, "u1"); phc != "" {
		t.Error("the first registrant's password survived")
	}
	if s, _ := e.store.Identities.ByExternal(ctx, "https://idp.example.com", "squatter"); s != nil {
		t.Error("the first registrant's external link survived")
	}
	if !e.events.has(yodauth.EventEmailClaimed) {
		t.Error("claim not in events")
	}
}

func TestVerifiedSubjectKeepsItsWaysIn(t *testing.T) {
	e := setup(t)
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "u1", Email: "ana@example.com", EmailVerifiedAt: e.clock.Now()})
	e.store.Passwords.Set(ctx, "u1", "$mine")
	_, m := e.start(t, "ana@example.com")
	if _, err := e.redeem(code(t, m)); err != nil {
		t.Fatal(err)
	}
	if phc, _ := e.store.Passwords.Get(ctx, "u1"); phc != "$mine" {
		t.Fatal("a verified subject lost its password")
	}
}

func TestCodeIsSingleUse(t *testing.T) {
	e := setup(t)
	_, m := e.start(t, "ana@example.com")
	if _, err := e.redeem(code(t, m)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.redeem(code(t, m)); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatalf("second redemption: %v", err)
	}
}

func TestConcurrentRedeemIssuesOneSession(t *testing.T) {
	e := setup(t)
	_, m := e.start(t, "ana@example.com")
	var wins atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := e.redeem(code(t, m)); err == nil {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("%d redemptions succeeded", wins.Load())
	}
}

func TestRedeemKillsOtherLinksForTheAddress(t *testing.T) {
	e := setup(t)
	_, first := e.start(t, "ana@example.com")
	e.clock.Advance(time.Second)
	_, second := e.start(t, "ana@example.com")
	e.clock.Advance(time.Second)
	if _, err := e.redeem(code(t, second)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.flow.Describe(ctx, code(t, first), ip); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatalf("describe of an older link: %v", err)
	}
	if _, err := e.redeem(code(t, first)); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatalf("older link still redeems: %v", err)
	}
	e.clock.Advance(time.Second)
	_, third := e.start(t, "ana@example.com")
	if _, err := e.redeem(code(t, third)); err != nil {
		t.Fatalf("a link asked for after the redemption: %v", err)
	}
}

func TestCodeExpires(t *testing.T) {
	e := setup(t)
	_, m := e.start(t, "ana@example.com")
	e.clock.Advance(15 * time.Minute)
	if _, err := e.redeem(code(t, m)); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatalf("expired code: %v", err)
	}
}

func TestBadCodesAreLinkGone(t *testing.T) {
	e := setup(t)
	for _, c := range []string{"", "nope", "exs_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", "exl_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"} {
		if _, err := e.redeem(c); !errors.Is(err, yodauth.ErrLinkGone) {
			t.Errorf("%q: %v", c, err)
		}
	}
}

func TestDescribeDoesNotSpend(t *testing.T) {
	e := setup(t)
	_, m := e.start(t, "ana@example.com")
	for range 3 {
		d, err := e.flow.Describe(ctx, code(t, m), ip)
		if err != nil {
			t.Fatal(err)
		}
		if d.EmailMasked != "a**@example.com" || d.Purpose != yodauth.PurposeSignIn || d.Route != "connect-assistant" {
			t.Fatalf("description %+v", d)
		}
	}
	if _, err := e.redeem(code(t, m)); err != nil {
		t.Fatalf("describe spent the code: %v", err)
	}
	if _, err := e.flow.Describe(ctx, code(t, m), ip); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatalf("describe of a spent code: %v", err)
	}
}

func TestShortCode(t *testing.T) {
	e := setup(t)
	flowID, m := e.start(t, "ana@example.com")
	res, err := e.flow.RedeemShortCode(ctx, emaillink.ShortCodeRequest{FlowID: flowID, ShortCode: m.ShortCode, IP: ip})
	if err != nil || res.Session == nil {
		t.Fatalf("short code: %+v, %v", res, err)
	}
	if _, err := e.redeem(code(t, m)); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatal("the link survived its short code")
	}
}

func TestLinkSpendsShortCode(t *testing.T) {
	e := setup(t)
	flowID, m := e.start(t, "ana@example.com")
	if _, err := e.redeem(code(t, m)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.flow.RedeemShortCode(ctx, emaillink.ShortCodeRequest{FlowID: flowID, ShortCode: m.ShortCode, IP: ip}); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatal("the short code survived its link")
	}
}

func TestShortCodeNeedsItsFlow(t *testing.T) {
	e := setup(t)
	_, m := e.start(t, "ana@example.com")
	otherFlow, _ := e.start(t, "bob@example.com")
	if _, err := e.flow.RedeemShortCode(ctx, emaillink.ShortCodeRequest{FlowID: otherFlow, ShortCode: m.ShortCode, IP: ip}); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatal("a short code redeemed against another flow")
	}
}

func TestShortCodeTriesKillTheFlow(t *testing.T) {
	e := setup(t)
	flowID, m := e.start(t, "ana@example.com")
	wrong := "000000"
	if m.ShortCode == wrong {
		wrong = "111111"
	}
	for range 5 {
		if _, err := e.flow.RedeemShortCode(ctx, emaillink.ShortCodeRequest{FlowID: flowID, ShortCode: wrong, IP: ip}); !errors.Is(err, yodauth.ErrLinkGone) {
			t.Fatal(err)
		}
	}
	if _, err := e.flow.RedeemShortCode(ctx, emaillink.ShortCodeRequest{FlowID: flowID, ShortCode: m.ShortCode, IP: ip}); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatal("the right code worked after five wrong ones")
	}
	if _, err := e.redeem(code(t, m)); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatal("the link survived its dead flow")
	}
	if !e.events.has(yodauth.EventShortCodeExhausted) {
		t.Error("exhaustion not in events")
	}
}

func TestFifthWrongShortCodeKillsTheLink(t *testing.T) {
	e := setup(t)
	flowID, m := e.start(t, "ana@example.com")
	wrong := "000000"
	if m.ShortCode == wrong {
		wrong = "111111"
	}
	for range 5 {
		e.flow.RedeemShortCode(ctx, emaillink.ShortCodeRequest{FlowID: flowID, ShortCode: wrong, IP: ip})
	}
	if _, err := e.redeem(code(t, m)); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatal("the link survived five wrong short codes")
	}
}

func TestRefusalLooksLikeSuccess(t *testing.T) {
	e := setup(t)
	e.admit.Store(false)
	flowID, err := e.flow.Start(ctx, emaillink.StartRequest{Email: "stranger@example.com", IP: ip})
	if err != nil || flowID == "" {
		t.Fatalf("refusal must answer like success, got %q, %v", flowID, err)
	}
	if len(e.out.links()) != 0 {
		t.Fatal("refused address got a link")
	}
	if !e.events.has(yodauth.EventLinkRefused) {
		t.Fatal("refusal not in events")
	}
}

func TestMailFailureLooksLikeSuccess(t *testing.T) {
	e := setup(t)
	e.out.fail = errors.New("queue down")
	if _, err := e.flow.Start(ctx, emaillink.StartRequest{Email: "ana@example.com", IP: ip}); err != nil {
		t.Fatal(err)
	}
	if !e.events.has(yodauth.EventLinkMailFailed) {
		t.Fatal("mail failure not in events")
	}
}

func TestAdmissionAskedAgainAtRedeem(t *testing.T) {
	e := setup(t)
	_, m := e.start(t, "ana@example.com")
	e.admit.Store(false)
	if _, err := e.redeem(code(t, m)); !errors.Is(err, yodauth.ErrNotAdmitted) {
		t.Fatalf("redeem after admission was withdrawn: %v", err)
	}
	if s, _ := e.store.Identities.ByEmail(ctx, "ana@example.com"); s != nil {
		t.Fatal("subject created despite refusal")
	}
}

func TestDisabledSubject(t *testing.T) {
	e := setup(t)
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "u1", Email: "ana@example.com"})
	_, m := e.start(t, "ana@example.com")
	e.store.Identities.Disable(ctx, "u1", e.clock.Now())
	if _, err := e.redeem(code(t, m)); !errors.Is(err, yodauth.ErrDisabled) {
		t.Fatalf("disabled subject redeemed: %v", err)
	}
	n := len(e.out.links())
	if _, err := e.flow.Start(ctx, emaillink.StartRequest{Email: "ana@example.com", IP: ip}); err != nil || len(e.out.links()) != n {
		t.Fatal("disabled subject got a new link")
	}
}

func TestRateLimits(t *testing.T) {
	e := setup(t, func(c *emaillink.Config) {
		c.PerEmail = store.Rule{Limit: 2, Window: time.Minute}
		c.RedeemPerIP = store.Rule{Limit: 2, Window: time.Minute}
	})
	req := emaillink.StartRequest{Email: "ana@example.com", IP: ip}
	e.flow.Start(ctx, req)
	e.flow.Start(ctx, req)
	_, err := e.flow.Start(ctx, req)
	var ye *yodauth.Error
	if !errors.As(err, &ye) || ye.Reason != yodauth.ReasonRateLimited || ye.RetryAfter <= 0 {
		t.Fatalf("third start: %v", err)
	}
	other := emaillink.RedeemRequest{Code: "x", IP: "192.0.2.9"}
	for range 2 {
		e.flow.Redeem(ctx, other)
	}
	if _, err := e.flow.Redeem(ctx, other); !errors.Is(err, yodauth.ErrRateLimited) {
		t.Fatalf("third redeem from one IP: %v", err)
	}
}

func TestNoClientIPIsRefused(t *testing.T) {
	e := setup(t)
	if _, err := e.flow.Start(ctx, emaillink.StartRequest{Email: "ana@example.com"}); !errors.Is(err, yodauth.ErrUnavailable) {
		t.Fatalf("start without IP: %v", err)
	}
	if _, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: "x"}); !errors.Is(err, yodauth.ErrUnavailable) {
		t.Fatalf("redeem without IP: %v", err)
	}
}

func TestChangeEmail(t *testing.T) {
	e := setup(t)
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "u1", Email: "old@example.com", EmailVerifiedAt: e.clock.Now()})
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "u2", Email: "taken@example.com"})

	n := len(e.out.links())
	if _, err := e.flow.StartChange(ctx, emaillink.ChangeRequest{Subject: "u1", NewEmail: "taken@example.com", IP: ip}); err != nil || len(e.out.links()) != n {
		t.Fatal("a taken address must get no link and the same answer")
	}
	if _, err := e.flow.StartChange(ctx, emaillink.ChangeRequest{Subject: "u1", NewEmail: "new@example.com", IP: ip}); err != nil {
		t.Fatal(err)
	}
	m := e.out.last(t)
	if m.To != "new@example.com" || m.Purpose != yodauth.PurposeChangeEmail {
		t.Fatalf("link mail %+v", m)
	}
	var notice *yodauth.LinkMail
	for _, x := range e.out.mail {
		if x.Kind == yodauth.MailChangeNotice {
			notice = &x
		}
	}
	if notice == nil || notice.To != "old@example.com" || notice.URL != "" || notice.ShortCode != "" || notice.NewEmailMasked != "n**@example.com" {
		t.Fatalf("notice %+v", notice)
	}

	c := code(t, m)
	if _, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: c, IP: ip, Subject: "u2"}); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatalf("redeemed by another subject: %v", err)
	}
	if _, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: c, IP: ip, Subject: "u1"}); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatalf("link survived a foreign redemption: %v", err)
	}

	e.flow.StartChange(ctx, emaillink.ChangeRequest{Subject: "u1", NewEmail: "new@example.com", IP: ip})
	res, err := e.flow.Redeem(ctx, emaillink.RedeemRequest{Code: code(t, e.out.last(t)), IP: ip, Subject: "u1"})
	if err != nil || res.Subject.Email != "new@example.com" || res.Session != nil {
		t.Fatalf("change: %+v, %v", res, err)
	}
	if s, _ := e.store.Identities.ByEmail(ctx, "new@example.com"); s == nil || s.ID != "u1" {
		t.Fatal("address not moved")
	}
}

func TestStartValidates(t *testing.T) {
	e := setup(t)
	for name, req := range map[string]emaillink.StartRequest{
		"bad email":     {Email: "nope", IP: ip},
		"unknown route": {Email: "ana@example.com", Route: "//evil.example.net/", IP: ip},
	} {
		if _, err := e.flow.Start(ctx, req); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if _, err := e.flow.Start(ctx, emaillink.StartRequest{Email: "ana@example.com", IP: ip}); err != nil {
		t.Fatal(err)
	}
	if e.out.last(t).Route != "home" {
		t.Fatal("default route not used")
	}
}

func TestNewValidates(t *testing.T) {
	s := memstore.New(nil)
	sm, _ := session.New(s.Sessions, session.Config{Prefix: "exs"})
	base := emaillink.Config{RedeemURL: "https://app.example.com/l", Prefix: "exl", DefaultRoute: "home", Admission: yodauth.AdmitAll, Mailer: &outbox{}}
	for name, tweak := range map[string]func(*emaillink.Config){
		"http":           func(c *emaillink.Config) { c.RedeemURL = "http://app.example.com/l" },
		"fragment":       func(c *emaillink.Config) { c.RedeemURL = "https://app.example.com/l#x" },
		"session prefix": func(c *emaillink.Config) { c.Prefix = "exs" },
		"no mailer":      func(c *emaillink.Config) { c.Mailer = nil },
		"no route":       func(c *emaillink.Config) { c.DefaultRoute = "" },
		"long TTL":       func(c *emaillink.Config) { c.TTL = time.Hour },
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

func TestPasswordReset(t *testing.T) {
	e := setup(t)
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "u1", Email: "ana@example.com", EmailVerifiedAt: e.clock.Now()})
	e.store.Passwords.Set(ctx, "u1", "$old")
	sm, _ := session.New(e.store.Sessions, session.Config{Prefix: "exs", Now: e.clock.Now})
	before, _ := sm.Issue(ctx, session.IssueRequest{Subject: "u1", Method: yodauth.MethodPassword, Transport: store.TransportBearer})

	if _, err := e.flow.StartReset(ctx, emaillink.StartRequest{Email: "Ana@example.com", IP: ip}); err != nil {
		t.Fatal(err)
	}
	m := e.out.last(t)
	if m.Purpose != yodauth.PurposeResetPassword {
		t.Fatalf("mail %+v", m)
	}
	res, err := e.redeem(code(t, m))
	if err != nil {
		t.Fatal(err)
	}
	if res.Purpose != yodauth.PurposeResetPassword || res.Subject.ID != "u1" || res.Session == nil {
		t.Fatalf("result %+v", res)
	}
	if phc, _ := e.store.Passwords.Get(ctx, "u1"); phc != "" {
		t.Error("the old password survived the reset")
	}
	if _, err := sm.Resolve(ctx, before.Token); err == nil {
		t.Error("a session from before the reset survived")
	}
	if _, err := sm.Resolve(ctx, res.Session.Token); err != nil {
		t.Errorf("the reset's own session: %v", err)
	}
	if !e.events.has(yodauth.EventPasswordReset) {
		t.Error("reset not in events")
	}
}

// A reset never creates a subject, and unknown or disabled addresses get the same answer as known
// ones, with no mail.
func TestPasswordResetUnknownAddress(t *testing.T) {
	e := setup(t)
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "u1", Email: "off@example.com", EmailVerifiedAt: e.clock.Now()})
	e.store.Identities.Disable(ctx, "u1", e.clock.Now())
	for _, email := range []string{"nobody@example.com", "off@example.com"} {
		id, err := e.flow.StartReset(ctx, emaillink.StartRequest{Email: email, IP: ip})
		if err != nil || id == "" {
			t.Fatalf("%s: %q, %v", email, id, err)
		}
	}
	if len(e.out.links()) != 0 {
		t.Fatal("a reset link went to an unknown or disabled address")
	}
}

// A reset link sent before the address moved to another subject does nothing for either.
func TestPasswordResetAfterEmailChange(t *testing.T) {
	e := setup(t)
	e.store.Identities.Create(ctx, yodauth.NewSubject{ID: "u1", Email: "ana@example.com", EmailVerifiedAt: e.clock.Now()})
	if _, err := e.flow.StartReset(ctx, emaillink.StartRequest{Email: "ana@example.com", IP: ip}); err != nil {
		t.Fatal(err)
	}
	m := e.out.last(t)
	e.store.Identities.SetEmail(ctx, "u1", "ana2@example.com", e.clock.Now())
	if _, err := e.redeem(code(t, m)); !errors.Is(err, yodauth.ErrLinkGone) {
		t.Fatalf("stale reset link: %v", err)
	}
}
