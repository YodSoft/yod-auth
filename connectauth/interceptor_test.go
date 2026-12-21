package connectauth

import (
	"context"
	"net/http"
	"net/netip"
	"testing"
	"time"

	"connectrpc.com/connect"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/emaillink"
	"github.com/YodSoft/yod-auth/session"
	"github.com/YodSoft/yod-auth/store"
	"github.com/YodSoft/yod-auth/store/memstore"
)

type assistants struct{}

func (assistants) Authenticate(_ context.Context, tok string) (yodauth.Principal, bool, error) {
	return yodauth.Principal{Subject: "s1", Kind: yodauth.KindOAuthAccess}, tok == "assistant", nil
}

func newServer(t *testing.T) (*Server, context.Context) {
	t.Helper()
	st := memstore.New(nil)
	st.Identities.Create(context.Background(), yodauth.NewSubject{ID: "s1", CreatedAt: time.Now()})
	s, err := New(Config{
		Store:   st,
		Session: session.Config{Prefix: "exs"},
		EmailLink: emaillink.Config{RedeemURL: "https://app.example.com/l", Prefix: "exl", DefaultRoute: "home",
			Admission: yodauth.AdmitAll, Mailer: mailerFunc(func(context.Context, yodauth.LinkMail) error { return nil })},
		AppOrigins:          []string{"https://app.example.com"},
		ClientIP:            PeerIP,
		AssistantProcedures: []string{"/example.v1.Tools/Read", "/yodauth.v1.AuthService/GetSession"},
		Fallback:            assistants{},
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(context.Background(), requestInfoKey{}, requestInfo{ip: netip.MustParseAddr("192.0.2.1")})
	return s, ctx
}

type mailerFunc func(context.Context, yodauth.LinkMail) error

func (f mailerFunc) Enqueue(ctx context.Context, m yodauth.LinkMail) error { return f(ctx, m) }

func TestGETUnderCookieRefused(t *testing.T) {
	s, ctx := newServer(t)
	is, err := s.sessions.Issue(ctx, session.IssueRequest{Subject: "s1", Transport: store.TransportCookie})
	if err != nil {
		t.Fatal(err)
	}
	h := http.Header{"Cookie": {s.cookie + "=" + is.Token}}
	if _, _, err := s.authenticate(ctx, "/example.v1.Tools/Read", http.MethodGet, h); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("GET with cookie: %v", err)
	}
	if _, _, err := s.authenticate(ctx, "/example.v1.Tools/Read", http.MethodPost, h); err != nil {
		t.Fatalf("POST with cookie: %v", err)
	}
	// A bearer is no CSRF risk: GET stays allowed.
	is2, _ := s.sessions.Issue(ctx, session.IssueRequest{Subject: "s1", Transport: store.TransportBearer})
	if _, _, err := s.authenticate(ctx, "/example.v1.Tools/Read", http.MethodGet, http.Header{"Authorization": {"Bearer " + is2.Token}}); err != nil {
		t.Fatalf("GET with bearer: %v", err)
	}
}

type legacy struct{}

func (legacy) Authenticate(_ context.Context, tok string) (yodauth.Principal, bool, error) {
	return yodauth.Principal{Subject: "s1", Kind: yodauth.KindSession}, tok == "legacy", nil
}

func TestFallbackRefusesDisabledSubject(t *testing.T) {
	s, ctx := newServer(t)
	s.cfg.Fallback = legacy{}
	h := http.Header{"Authorization": {"Bearer legacy"}}
	if _, _, err := s.authenticate(ctx, "/example.v1.Tools/Read", http.MethodPost, h); err != nil {
		t.Fatal(err)
	}
	s.cfg.Store.Identities.Disable(ctx, "s1", time.Now())
	if _, _, err := s.authenticate(ctx, "/example.v1.Tools/Read", http.MethodPost, h); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("legacy token of a disabled subject: %v", err)
	}
	s.cfg.Store.Identities.Delete(ctx, "s1")
	if _, _, err := s.authenticate(ctx, "/example.v1.Tools/Read", http.MethodPost, h); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("legacy token of a deleted subject: %v", err)
	}
}

func TestAssistantOnlyWhereListed(t *testing.T) {
	s, ctx := newServer(t)
	h := http.Header{"Authorization": {"Bearer assistant"}}
	if _, _, err := s.authenticate(ctx, "/example.v1.Tools/Read", http.MethodPost, h); err != nil {
		t.Fatalf("listed procedure: %v", err)
	}
	for _, p := range []string{"/example.v1.Tools/Write", "/yodauth.v1.AuthService/GetSession"} {
		_, _, err := s.authenticate(ctx, p, http.MethodPost, h)
		if f, _ := FailureOf(err); f == nil || int(f.GetReason()) != int(yodauth.ReasonAssistantRefused) {
			t.Errorf("%s: %v", p, err)
		}
	}
}
