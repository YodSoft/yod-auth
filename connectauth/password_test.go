package connectauth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/YodSoft/yod-auth/authtest"
	"github.com/YodSoft/yod-auth/connectauth"
	"github.com/YodSoft/yod-auth/password"
	yodauthv1 "github.com/YodSoft/yod-auth/proto/yodauth/v1"
	"github.com/YodSoft/yod-auth/proto/yodauth/v1/yodauthv1connect"
	"github.com/YodSoft/yod-auth/store/memstore"
)

const newPassword = "a long and memorable passphrase"

func setupPassword(t *testing.T) env {
	t.Helper()
	c := authtest.NewClock()
	s := memstore.New(c.Now)
	out := &outbox{}
	cfg := config(s, c, out)
	cfg.Password = &password.Config{Params: password.Params{Memory: 64, Time: 1, Threads: 1}}
	srv, err := connectauth.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(srv.Handler())
	h := httptest.NewServer(srv.Middleware(mux))
	t.Cleanup(h.Close)
	return env{srv: srv, http: h, client: yodauthv1connect.NewAuthServiceClient(h.Client(), h.URL), out: out, store: s, clock: c}
}

func TestPasswordLifecycle(t *testing.T) {
	e := setupPassword(t)
	first := e.signIn(t, "ana@example.com").Msg.GetRedemption()
	auth := bearer(first.GetToken())

	_, err := e.client.SetPassword(ctx, req(&yodauthv1.SetPasswordRequest{Password: "short"}, auth...))
	if reason(t, err) != yodauthv1.Failure_REASON_PASSWORD_TOO_SHORT {
		t.Fatalf("short password: %v", err)
	}
	if _, err := e.client.SetPassword(ctx, req(&yodauthv1.SetPasswordRequest{Password: newPassword}, auth...)); err != nil {
		t.Fatal(err)
	}

	_, err = e.client.SignInWithPassword(ctx, req(&yodauthv1.SignInWithPasswordRequest{Email: "ana@example.com", Password: "wrong but long enough"}))
	if connect.CodeOf(err) != connect.CodeUnauthenticated || reason(t, err) != yodauthv1.Failure_REASON_INVALID_CREDENTIALS {
		t.Fatalf("wrong password: %v", err)
	}
	in, err := e.client.SignInWithPassword(ctx, req(&yodauthv1.SignInWithPasswordRequest{Email: "Ana@Example.com", Password: newPassword}))
	if err != nil {
		t.Fatal(err)
	}
	if in.Msg.GetToken() == "" || in.Msg.GetSession().GetMethod() != "password" {
		t.Fatalf("sign-in %+v", in.Msg)
	}

	// Forgot it: the reset link signs in, removes the password and ends the other sessions.
	e.clock.Advance(time.Second) // links from before the last redemption are dead
	if _, err := e.client.StartPasswordReset(ctx, req(&yodauthv1.StartPasswordResetRequest{Email: "ana@example.com"})); err != nil {
		t.Fatal(err)
	}
	r, err := e.client.RedeemEmailLink(ctx, req(&yodauthv1.RedeemEmailLinkRequest{Code: e.out.code(t)}))
	if err != nil {
		t.Fatal(err)
	}
	if r.Msg.GetRedemption().GetPurpose() != yodauthv1.LinkPurpose_LINK_PURPOSE_RESET_PASSWORD {
		t.Fatalf("redemption %+v", r.Msg.GetRedemption())
	}
	for _, tok := range []string{first.GetToken(), in.Msg.GetToken()} {
		if _, err := e.client.GetSession(ctx, req(&yodauthv1.GetSessionRequest{}, bearer(tok)...)); connect.CodeOf(err) != connect.CodeUnauthenticated {
			t.Error("a session survived the reset")
		}
	}
	_, err = e.client.SignInWithPassword(ctx, req(&yodauthv1.SignInWithPasswordRequest{Email: "ana@example.com", Password: newPassword}))
	if reason(t, err) != yodauthv1.Failure_REASON_INVALID_CREDENTIALS {
		t.Fatalf("the old password still works: %v", err)
	}
	reset := bearer(r.Msg.GetRedemption().GetToken())
	if _, err := e.client.SetPassword(ctx, req(&yodauthv1.SetPasswordRequest{Password: newPassword + "!"}, reset...)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.client.SignInWithPassword(ctx, req(&yodauthv1.SignInWithPasswordRequest{Email: "ana@example.com", Password: newPassword + "!"})); err != nil {
		t.Fatal(err)
	}
}

func TestPasswordRPCsWithoutPasswords(t *testing.T) {
	e := setup(t)
	_, err := e.client.SignInWithPassword(ctx, req(&yodauthv1.SignInWithPasswordRequest{Email: "ana@example.com", Password: "x"}))
	if connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("sign-in: %v", err)
	}
	_, err = e.client.StartPasswordReset(ctx, req(&yodauthv1.StartPasswordResetRequest{Email: "ana@example.com"}))
	if connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("reset: %v", err)
	}
}
