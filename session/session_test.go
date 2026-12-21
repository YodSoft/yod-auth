package session_test

import (
	"context"
	"crypto/rand"
	"errors"
	"testing"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/authtest"
	"github.com/YodSoft/yod-auth/session"
	"github.com/YodSoft/yod-auth/store"
	"github.com/YodSoft/yod-auth/store/memstore"
)

func setup(t *testing.T, cfg session.Config) (*session.Manager, store.Store, *authtest.Clock) {
	t.Helper()
	c := authtest.NewClock()
	s := memstore.New(c.Now)
	cfg.Now = c.Now
	if cfg.Prefix == "" {
		cfg.Prefix = "exs"
	}
	m, err := session.New(s.Sessions, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return m, s, c
}

var ctx = context.Background()

func issue(t *testing.T, m *session.Manager, subject string) session.Issued {
	t.Helper()
	is, err := m.Issue(ctx, session.IssueRequest{Subject: subject, Method: yodauth.MethodEmailLink, Transport: store.TransportBearer, UserAgent: "ua"})
	if err != nil {
		t.Fatal(err)
	}
	return is
}

func TestIssueResolve(t *testing.T) {
	m, s, c := setup(t, session.Config{})
	is := issue(t, m, "sub-1")
	res, err := m.Resolve(ctx, is.Token)
	if err != nil {
		t.Fatal(err)
	}
	p := res.Principal
	if p.Subject != "sub-1" || p.SessionID != is.Row.ID || p.Kind != yodauth.KindSession ||
		p.Method != yodauth.MethodEmailLink || !p.AuthenticatedAt.Equal(c.Now()) {
		t.Fatalf("principal %+v", p)
	}
	rows, _ := s.Sessions.ListFor(ctx, "sub-1")
	if len(rows) != 1 || string(rows[0].Hash) == is.Token {
		t.Fatal("stored row must hold the hash, not the token")
	}
}

func TestResolveRejects(t *testing.T) {
	m, _, _ := setup(t, session.Config{})
	other, _, _ := setup(t, session.Config{Prefix: "oth"})
	foreign := issue(t, other, "sub-1")
	for name, tok := range map[string]string{
		"empty":        "",
		"garbage":      "exs_nope",
		"other prefix": foreign.Token,
		"never issued": "exs_" + "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
	} {
		if _, err := m.Resolve(ctx, tok); !errors.Is(err, yodauth.ErrUnauthenticated) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestIdleTimeoutSlides(t *testing.T) {
	m, _, c := setup(t, session.Config{Bearer: session.Lifetime{Idle: 10 * time.Hour, Absolute: 1000 * time.Hour}})
	is := issue(t, m, "sub-1")
	// Used every 9 hours, the session outlives several idle windows.
	for range 5 {
		c.Advance(9 * time.Hour)
		if _, err := m.Resolve(ctx, is.Token); err != nil {
			t.Fatal(err)
		}
	}
	c.Advance(10 * time.Hour)
	if _, err := m.Resolve(ctx, is.Token); !errors.Is(err, yodauth.ErrUnauthenticated) {
		t.Fatalf("idle session resolved: %v", err)
	}
}

func TestTouchIsThrottled(t *testing.T) {
	m, s, c := setup(t, session.Config{TouchEvery: time.Hour})
	is := issue(t, m, "sub-1")
	c.Advance(59 * time.Minute)
	if r, _ := m.Resolve(ctx, is.Token); r.Touched {
		t.Fatal("reported a touch before TouchEvery")
	}
	row, _ := s.Sessions.ByHash(ctx, is.Row.Hash)
	if !row.LastSeenAt.Equal(is.Row.LastSeenAt) {
		t.Fatal("touched before TouchEvery")
	}
	c.Advance(time.Minute)
	r, _ := m.Resolve(ctx, is.Token)
	row, _ = s.Sessions.ByHash(ctx, is.Row.Hash)
	if !row.LastSeenAt.Equal(c.Now()) || !r.Touched || !r.Row.LastSeenAt.Equal(c.Now()) {
		t.Fatal("not touched after TouchEvery")
	}
	if !m.ExpiresAt(r.Row).Equal(c.Now().Add(session.DefaultBearerLifetime.Idle)) {
		t.Fatal("expiry does not follow the touch")
	}
}

func TestAbsoluteTimeout(t *testing.T) {
	m, s, c := setup(t, session.Config{Bearer: session.Lifetime{Idle: 10 * time.Hour, Absolute: 24 * time.Hour}})
	is := issue(t, m, "sub-1")
	for range 2 {
		c.Advance(9 * time.Hour)
		if _, err := m.Resolve(ctx, is.Token); err != nil {
			t.Fatal(err)
		}
	}
	c.Advance(6 * time.Hour)
	if _, err := m.Resolve(ctx, is.Token); !errors.Is(err, yodauth.ErrUnauthenticated) {
		t.Fatalf("session past its absolute limit resolved: %v", err)
	}
	if row, _ := s.Sessions.ByHash(ctx, is.Row.Hash); row != nil {
		t.Fatal("expired row not deleted")
	}
}

func TestCapEvictsLeastRecentlyUsed(t *testing.T) {
	m, _, c := setup(t, session.Config{MaxPerSubject: 3, TouchEvery: time.Minute})
	var toks []session.Issued
	for range 3 {
		toks = append(toks, issue(t, m, "sub-1"))
		c.Advance(time.Hour)
	}
	// Use the oldest, so the second becomes least recently used.
	if _, err := m.Resolve(ctx, toks[0].Token); err != nil {
		t.Fatal(err)
	}
	issue(t, m, "sub-1")
	if _, err := m.Resolve(ctx, toks[1].Token); !errors.Is(err, yodauth.ErrUnauthenticated) {
		t.Fatal("least recently used session survived the cap")
	}
	for _, i := range []int{0, 2} {
		if _, err := m.Resolve(ctx, toks[i].Token); err != nil {
			t.Fatalf("session %d evicted: %v", i, err)
		}
	}
	if l, _ := m.List(ctx, "sub-1"); len(l) != 3 {
		t.Fatalf("%d sessions, want 3", len(l))
	}
}

func TestRevoke(t *testing.T) {
	m, _, _ := setup(t, session.Config{})
	a, b := issue(t, m, "sub-1"), issue(t, m, "sub-1")
	other := issue(t, m, "sub-2")

	if err := m.Revoke(ctx, "sub-1", other.Row.ID); !errors.Is(err, yodauth.ErrNotFound) {
		t.Fatalf("revoked another subject's session: %v", err)
	}
	if err := m.Revoke(ctx, "sub-1", a.Row.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Resolve(ctx, a.Token); !errors.Is(err, yodauth.ErrUnauthenticated) {
		t.Fatal("revoked session resolves")
	}
	if err := m.RevokeToken(ctx, b.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Resolve(ctx, b.Token); !errors.Is(err, yodauth.ErrUnauthenticated) {
		t.Fatal("signed-out session resolves")
	}
	if _, err := m.Resolve(ctx, other.Token); err != nil {
		t.Fatal("other subject affected")
	}
}

func TestCookieSessionsAreShorter(t *testing.T) {
	m, _, c := setup(t, session.Config{})
	cookie, err := m.Issue(ctx, session.IssueRequest{Subject: "sub-1", Method: yodauth.MethodEmailLink, Transport: store.TransportCookie})
	if err != nil {
		t.Fatal(err)
	}
	bearer := issue(t, m, "sub-1")
	c.Advance(session.DefaultCookieLifetime.Idle)
	if _, err := m.Resolve(ctx, cookie.Token); err == nil {
		t.Fatal("cookie session outlived its idle limit")
	}
	if _, err := m.Resolve(ctx, bearer.Token); err != nil {
		t.Fatal("bearer session ended with the cookie's limit")
	}
	if _, err := m.Issue(ctx, session.IssueRequest{Subject: "sub-1", Transport: "carrier-pigeon"}); err == nil {
		t.Fatal("unknown transport accepted")
	}
}

func TestRevokeAllExcept(t *testing.T) {
	m, _, _ := setup(t, session.Config{})
	a, b, c := issue(t, m, "sub-1"), issue(t, m, "sub-1"), issue(t, m, "sub-1")
	n, err := m.RevokeAllExcept(ctx, "sub-1", b.Row.ID)
	if err != nil || n != 2 {
		t.Fatalf("RevokeAll = %d, %v", n, err)
	}
	for _, x := range []session.Issued{a, c} {
		if _, err := m.Resolve(ctx, x.Token); err == nil {
			t.Fatal("session survived RevokeAll")
		}
	}
	if _, err := m.Resolve(ctx, b.Token); err != nil {
		t.Fatal("kept session revoked")
	}
	if n, _ := m.RevokeAllExcept(ctx, "sub-1", ""); n != 1 {
		t.Fatal("an empty except id must keep nothing")
	}
}

func TestListHidesHashes(t *testing.T) {
	m, _, _ := setup(t, session.Config{})
	issue(t, m, "sub-1")
	l, _ := m.List(ctx, "sub-1")
	if len(l) != 1 || l[0].Hash != nil {
		t.Fatalf("List = %+v", l)
	}
}

func TestNewValidates(t *testing.T) {
	s := memstore.New(nil)
	for _, cfg := range []session.Config{
		{Prefix: ""},
		{Prefix: "exs", MaxPerSubject: -1},
		{Prefix: "exs", TouchEvery: 48 * time.Hour, Cookie: session.Lifetime{Idle: 24 * time.Hour, Absolute: 48 * time.Hour}},
		{Prefix: "exs", Bearer: session.Lifetime{Idle: 48 * time.Hour, Absolute: 24 * time.Hour}},
	} {
		if _, err := session.New(s.Sessions, cfg); err == nil {
			t.Errorf("accepted %+v", cfg)
		}
	}
	if _, err := session.New(s.Sessions, session.Config{Prefix: "exs", Random: rand.Reader}); err != nil {
		t.Fatal(err)
	}
}
