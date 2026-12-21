package connectauth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/emaillink"
	"github.com/YodSoft/yod-auth/idtoken"
	"github.com/YodSoft/yod-auth/password"
	yodauthv1 "github.com/YodSoft/yod-auth/proto/yodauth/v1"
	"github.com/YodSoft/yod-auth/session"
	"github.com/YodSoft/yod-auth/store"
)

// legacyOnce is how long an exchanged legacy token stays remembered as spent: longer than any
// hosted provider's ID tokens live.
const legacyOnce = 7 * 24 * time.Hour

var legacyPerIP = store.Rule{Limit: 30, Window: 15 * time.Minute}

type authService struct{ s *Server }

var purposes = map[yodauth.Purpose]yodauthv1.LinkPurpose{
	yodauth.PurposeSignIn:        yodauthv1.LinkPurpose_LINK_PURPOSE_SIGN_IN,
	yodauth.PurposeChangeEmail:   yodauthv1.LinkPurpose_LINK_PURPOSE_CHANGE_EMAIL,
	yodauth.PurposeResetPassword: yodauthv1.LinkPurpose_LINK_PURPOSE_RESET_PASSWORD,
}

func (a *authService) StartEmailLink(ctx context.Context, req *connect.Request[yodauthv1.StartEmailLinkRequest]) (*connect.Response[yodauthv1.StartEmailLinkResponse], error) {
	ip, _ := clientIP(ctx)
	id, err := a.s.links.Start(ctx, emaillink.StartRequest{Email: req.Msg.GetEmail(), Route: req.Msg.GetRoute(), IP: ip})
	if err != nil {
		return nil, toConnect(err)
	}
	return connect.NewResponse(&yodauthv1.StartEmailLinkResponse{FlowId: id}), nil
}

func (a *authService) DescribeEmailLink(ctx context.Context, req *connect.Request[yodauthv1.DescribeEmailLinkRequest]) (*connect.Response[yodauthv1.DescribeEmailLinkResponse], error) {
	ip, _ := clientIP(ctx)
	d, err := a.s.links.Describe(ctx, req.Msg.GetCode(), ip)
	if err != nil {
		return nil, toConnect(err)
	}
	return connect.NewResponse(&yodauthv1.DescribeEmailLinkResponse{
		Purpose: purposes[d.Purpose], EmailMasked: d.EmailMasked, Route: d.Route,
	}), nil
}

func (a *authService) RedeemEmailLink(ctx context.Context, req *connect.Request[yodauthv1.RedeemEmailLinkRequest]) (*connect.Response[yodauthv1.RedeemEmailLinkResponse], error) {
	ip, _ := clientIP(ctx)
	res, err := a.s.links.Redeem(ctx, emaillink.RedeemRequest{
		Code: req.Msg.GetCode(), IP: ip, UserAgent: req.Header().Get("User-Agent"),
		Transport: transportOf(req.Header()), Subject: callerSubject(ctx),
	})
	if err != nil {
		return nil, toConnect(err)
	}
	out := &yodauthv1.RedeemEmailLinkResponse{}
	resp := connect.NewResponse(out)
	out.Redemption = a.redemption(res, resp.Header())
	return resp, nil
}

func (a *authService) RedeemShortCode(ctx context.Context, req *connect.Request[yodauthv1.RedeemShortCodeRequest]) (*connect.Response[yodauthv1.RedeemShortCodeResponse], error) {
	ip, _ := clientIP(ctx)
	res, err := a.s.links.RedeemShortCode(ctx, emaillink.ShortCodeRequest{
		FlowID: req.Msg.GetFlowId(), ShortCode: req.Msg.GetShortCode(), IP: ip,
		UserAgent: req.Header().Get("User-Agent"), Transport: transportOf(req.Header()), Subject: callerSubject(ctx),
	})
	if err != nil {
		return nil, toConnect(err)
	}
	out := &yodauthv1.RedeemShortCodeResponse{}
	resp := connect.NewResponse(out)
	out.Redemption = a.redemption(res, resp.Header())
	return resp, nil
}

func callerSubject(ctx context.Context) string {
	if p, ok := yodauth.PrincipalFrom(ctx); ok {
		return p.Subject
	}
	return ""
}

type headers interface{ Add(string, string) }

// deliver hands a new session to the caller in the only form its transport allows: a cookie for
// browsers, the token in the body for everyone else.
func (a *authService) deliver(is *session.Issued, h headers) string {
	if is.Row.Transport == store.TransportCookie {
		h.Add("Set-Cookie", a.s.sessionCookie(is.Token, a.s.sessions.ExpiresAt(is.Row)))
		return ""
	}
	return is.Token
}

func (a *authService) redemption(res emaillink.Result, h headers) *yodauthv1.Redemption {
	out := &yodauthv1.Redemption{
		Purpose: purposes[res.Purpose], Subject: subjectToProto(res.Subject),
		Created: res.Created, Route: res.Route,
	}
	if res.Session != nil {
		out.Session = a.sessionToProto(res.Session.Row, res.Session.Row.ID)
		out.Token = a.deliver(res.Session, h)
	}
	return out
}

func (a *authService) StartEmailChange(ctx context.Context, req *connect.Request[yodauthv1.StartEmailChangeRequest]) (*connect.Response[yodauthv1.StartEmailChangeResponse], error) {
	p, err := yodauth.RequirePrincipal(ctx)
	if err != nil {
		return nil, toConnect(err)
	}
	if err := yodauth.RequireRecentSignIn(p, a.s.cfg.Now(), a.s.cfg.StepUp); err != nil {
		return nil, toConnect(err)
	}
	ip, _ := clientIP(ctx)
	id, err := a.s.links.StartChange(ctx, emaillink.ChangeRequest{Subject: p.Subject, NewEmail: req.Msg.GetNewEmail(), Route: req.Msg.GetRoute(), IP: ip})
	if err != nil {
		return nil, toConnect(err)
	}
	return connect.NewResponse(&yodauthv1.StartEmailChangeResponse{FlowId: id}), nil
}

func (a *authService) ExchangeLegacyToken(ctx context.Context, req *connect.Request[yodauthv1.ExchangeLegacyTokenRequest]) (*connect.Response[yodauthv1.ExchangeLegacyTokenResponse], error) {
	s := a.s
	ip, ok := clientIP(ctx)
	if !ok {
		return nil, toConnect(yodauth.ErrUnavailable)
	}
	if s.cfg.Fallback == nil {
		return nil, toConnect(yodauth.ErrNotFound)
	}
	allowed, retry, err := s.cfg.Store.Limiter.Allow(ctx, "legacy:ip:"+ip, legacyPerIP)
	if err != nil {
		return nil, toConnect(err)
	}
	if !allowed {
		return nil, toConnect(yodauth.RateLimited(retry))
	}
	tok := req.Msg.GetLegacyToken()
	if tok == "" || s.sessions.Owns(tok) {
		return nil, toConnect(yodauth.ErrUnauthenticated)
	}
	p, err := s.fallback(ctx, tok)
	if err != nil {
		return nil, toConnect(err)
	}
	h := sha256.Sum256([]byte(tok))
	first, err := s.cfg.Store.Ephemeral.SetNX(ctx, "legacy:"+hex.EncodeToString(h[:]), []byte{1}, legacyOnce)
	if err != nil {
		return nil, toConnect(err)
	}
	if !first {
		return nil, toConnect(yodauth.ErrUnauthenticated)
	}
	sub, err := s.cfg.Store.Identities.ByID(ctx, p.Subject)
	if err != nil || sub == nil {
		return nil, toConnect(yodauth.ErrUnauthenticated)
	}
	is, err := s.sessions.Issue(ctx, session.IssueRequest{
		Subject: p.Subject, Method: yodauth.MethodLegacy, Transport: transportOf(req.Header()),
		UserAgent: req.Header().Get("User-Agent"), IP: ip, Unproven: true,
	})
	if err != nil {
		return nil, toConnect(err)
	}
	s.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventLegacyExchanged, At: s.cfg.Now(), Subject: p.Subject, SessionID: is.Row.ID, IP: ip})
	out := &yodauthv1.ExchangeLegacyTokenResponse{Subject: subjectToProto(*sub), Session: a.sessionToProto(is.Row, is.Row.ID)}
	resp := connect.NewResponse(out)
	out.Token = a.deliver(&is, resp.Header())
	return resp, nil
}

func (a *authService) GetSession(ctx context.Context, _ *connect.Request[yodauthv1.GetSessionRequest]) (*connect.Response[yodauthv1.GetSessionResponse], error) {
	p, err := yodauth.RequirePrincipal(ctx)
	if err != nil {
		return nil, toConnect(err)
	}
	sub, err := a.s.cfg.Store.Identities.ByID(ctx, p.Subject)
	if err != nil {
		return nil, toConnect(err)
	}
	if sub == nil || sub.Disabled() {
		return nil, toConnect(yodauth.ErrUnauthenticated)
	}
	out := &yodauthv1.GetSessionResponse{Subject: subjectToProto(*sub)}
	if p.Kind == yodauth.KindSession && p.SessionID != "" {
		rows, err := a.s.sessions.List(ctx, p.Subject)
		if err != nil {
			return nil, toConnect(err)
		}
		for _, r := range rows {
			if r.ID == p.SessionID {
				out.Session = a.sessionToProto(r, p.SessionID)
			}
		}
	}
	return connect.NewResponse(out), nil
}

func (a *authService) ListSessions(ctx context.Context, _ *connect.Request[yodauthv1.ListSessionsRequest]) (*connect.Response[yodauthv1.ListSessionsResponse], error) {
	p, err := yodauth.RequirePrincipal(ctx)
	if err != nil {
		return nil, toConnect(err)
	}
	rows, err := a.s.sessions.List(ctx, p.Subject)
	if err != nil {
		return nil, toConnect(err)
	}
	out := &yodauthv1.ListSessionsResponse{}
	for _, r := range rows {
		out.Sessions = append(out.Sessions, a.sessionToProto(r, p.SessionID))
	}
	return connect.NewResponse(out), nil
}

func (a *authService) RevokeSession(ctx context.Context, req *connect.Request[yodauthv1.RevokeSessionRequest]) (*connect.Response[yodauthv1.RevokeSessionResponse], error) {
	p, err := yodauth.RequirePrincipal(ctx)
	if err != nil {
		return nil, toConnect(err)
	}
	if err := a.s.sessions.Revoke(ctx, p.Subject, req.Msg.GetSessionId()); err != nil {
		return nil, toConnect(err)
	}
	return connect.NewResponse(&yodauthv1.RevokeSessionResponse{}), nil
}

func (a *authService) SignOut(ctx context.Context, _ *connect.Request[yodauthv1.SignOutRequest]) (*connect.Response[yodauthv1.SignOutResponse], error) {
	if _, err := yodauth.RequirePrincipal(ctx); err != nil {
		return nil, toConnect(err)
	}
	cred, _ := ctx.Value(credentialKey{}).(credential)
	if cred.session {
		if err := a.s.sessions.RevokeToken(ctx, cred.token); err != nil {
			return nil, toConnect(err)
		}
	}
	resp := connect.NewResponse(&yodauthv1.SignOutResponse{})
	if cred.byCookie {
		resp.Header().Add("Set-Cookie", a.s.clearCookie())
	}
	return resp, nil
}

func (a *authService) SignOutEverywhere(ctx context.Context, _ *connect.Request[yodauthv1.SignOutEverywhereRequest]) (*connect.Response[yodauthv1.SignOutEverywhereResponse], error) {
	p, err := yodauth.RequirePrincipal(ctx)
	if err != nil {
		return nil, toConnect(err)
	}
	if err := a.s.RevokeAll(ctx, p.Subject); err != nil {
		return nil, toConnect(err)
	}
	resp := connect.NewResponse(&yodauthv1.SignOutEverywhereResponse{})
	if cred, _ := ctx.Value(credentialKey{}).(credential); cred.byCookie {
		resp.Header().Add("Set-Cookie", a.s.clearCookie())
	}
	return resp, nil
}

func (a *authService) requireOAuth(ctx context.Context) (yodauth.Principal, error) {
	if a.s.oauth == nil {
		return yodauth.Principal{}, connect.NewError(connect.CodeUnimplemented, errors.New("the OAuth server is not configured"))
	}
	p, err := yodauth.RequirePrincipal(ctx)
	if err != nil {
		return yodauth.Principal{}, toConnect(err)
	}
	return p, nil
}

func (a *authService) GetOAuthRequest(ctx context.Context, req *connect.Request[yodauthv1.GetOAuthRequestRequest]) (*connect.Response[yodauthv1.GetOAuthRequestResponse], error) {
	if _, err := a.requireOAuth(ctx); err != nil {
		return nil, err
	}
	info, err := a.s.oauth.Request(ctx, req.Msg.GetRequestId(), a.s.oauth.BindingFrom(req.Header()))
	if err != nil {
		return nil, toConnect(err)
	}
	return connect.NewResponse(&yodauthv1.GetOAuthRequestResponse{
		ClientName: info.ClientName, ClientId: info.ClientID, RedirectUri: info.RedirectURI,
		Loopback: info.Loopback, Scopes: info.Scopes, Resource: info.Resource,
	}), nil
}

func (a *authService) DecideOAuthRequest(ctx context.Context, req *connect.Request[yodauthv1.DecideOAuthRequestRequest]) (*connect.Response[yodauthv1.DecideOAuthRequestResponse], error) {
	p, err := a.requireOAuth(ctx)
	if err != nil {
		return nil, err
	}
	next, err := a.s.oauth.Decide(ctx, p, req.Msg.GetRequestId(), a.s.oauth.BindingFrom(req.Header()), req.Msg.GetAllow(), req.Msg.GetScopes())
	if err != nil {
		return nil, toConnect(err)
	}
	return connect.NewResponse(&yodauthv1.DecideOAuthRequestResponse{RedirectUrl: next}), nil
}

func (a *authService) ListGrants(ctx context.Context, _ *connect.Request[yodauthv1.ListGrantsRequest]) (*connect.Response[yodauthv1.ListGrantsResponse], error) {
	p, err := a.requireOAuth(ctx)
	if err != nil {
		return nil, err
	}
	grants, err := a.s.oauth.Grants(ctx, p.Subject)
	if err != nil {
		return nil, toConnect(err)
	}
	out := &yodauthv1.ListGrantsResponse{}
	for _, g := range grants {
		out.Grants = append(out.Grants, &yodauthv1.Grant{
			Id: g.ID, ClientId: g.ClientID, ClientName: g.ClientName, Resource: g.Resource,
			Scopes: g.Scopes, CreatedAt: ts(g.CreatedAt), LastUsedAt: ts(g.LastUsedAt),
		})
	}
	return connect.NewResponse(out), nil
}

func (a *authService) RevokeGrant(ctx context.Context, req *connect.Request[yodauthv1.RevokeGrantRequest]) (*connect.Response[yodauthv1.RevokeGrantResponse], error) {
	p, err := a.requireOAuth(ctx)
	if err != nil {
		return nil, err
	}
	if err := a.s.oauth.RevokeGrant(ctx, p.Subject, req.Msg.GetGrantId()); err != nil {
		return nil, toConnect(err)
	}
	return connect.NewResponse(&yodauthv1.RevokeGrantResponse{}), nil
}

func subjectToProto(s yodauth.Subject) *yodauthv1.Subject {
	return &yodauthv1.Subject{Id: s.ID, Email: s.Email, EmailVerified: s.EmailVerified()}
}

func ts(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}

var providers = map[yodauthv1.IDTokenProvider]idtoken.Provider{
	yodauthv1.IDTokenProvider_ID_TOKEN_PROVIDER_GOOGLE: idtoken.Google,
	yodauthv1.IDTokenProvider_ID_TOKEN_PROVIDER_APPLE:  idtoken.Apple,
}

func (a *authService) requireIDToken() error {
	if a.s.idt == nil {
		return connect.NewError(connect.CodeUnimplemented, errors.New("ID-token sign-in is not configured"))
	}
	return nil
}

func (a *authService) GetIDTokenNonce(ctx context.Context, _ *connect.Request[yodauthv1.GetIDTokenNonceRequest]) (*connect.Response[yodauthv1.GetIDTokenNonceResponse], error) {
	if err := a.requireIDToken(); err != nil {
		return nil, err
	}
	ip, _ := clientIP(ctx)
	n, exp, err := a.s.idt.Nonce(ctx, ip)
	if err != nil {
		return nil, toConnect(err)
	}
	return connect.NewResponse(&yodauthv1.GetIDTokenNonceResponse{Nonce: n, ExpiresAt: ts(exp)}), nil
}

func (a *authService) SignInWithIDToken(ctx context.Context, req *connect.Request[yodauthv1.SignInWithIDTokenRequest]) (*connect.Response[yodauthv1.SignInWithIDTokenResponse], error) {
	if err := a.requireIDToken(); err != nil {
		return nil, err
	}
	prov, ok := providers[req.Msg.GetProvider()]
	if !ok {
		return nil, toConnect(yodauth.Invalid("unknown provider"))
	}
	ip, _ := clientIP(ctx)
	sr := idtoken.SignInRequest{
		Provider: prov, IDToken: req.Msg.GetIdToken(), Nonce: req.Msg.GetNonce(),
		AuthorizationCode: req.Msg.GetAuthorizationCode(), AppleState: req.Msg.GetAppleState(),
		IP: ip, UserAgent: req.Header().Get("User-Agent"), Transport: transportOf(req.Header()),
	}
	// Only a person's own session may link a provider; the interceptor already refused assistants.
	if p, ok := yodauth.PrincipalFrom(ctx); ok && p.Kind == yodauth.KindSession {
		sr.Caller = &p
	}
	res, err := a.s.idt.SignIn(ctx, sr)
	if err != nil {
		return nil, toConnect(err)
	}
	out := &yodauthv1.SignInWithIDTokenResponse{
		Subject: subjectToProto(res.Subject), Created: res.Created, Linked: res.Linked,
		Session: a.sessionToProto(res.Issued.Row, res.Issued.Row.ID),
	}
	resp := connect.NewResponse(out)
	out.Token = a.deliver(&res.Issued, resp.Header())
	return resp, nil
}

func (a *authService) StartPasswordReset(ctx context.Context, req *connect.Request[yodauthv1.StartPasswordResetRequest]) (*connect.Response[yodauthv1.StartPasswordResetResponse], error) {
	if err := a.requirePassword(); err != nil {
		return nil, err
	}
	ip, _ := clientIP(ctx)
	id, err := a.s.links.StartReset(ctx, emaillink.StartRequest{Email: req.Msg.GetEmail(), Route: req.Msg.GetRoute(), IP: ip})
	if err != nil {
		return nil, toConnect(err)
	}
	return connect.NewResponse(&yodauthv1.StartPasswordResetResponse{FlowId: id}), nil
}

func (a *authService) requirePassword() error {
	if a.s.pw == nil {
		return connect.NewError(connect.CodeUnimplemented, errors.New("passwords are not configured"))
	}
	return nil
}

func (a *authService) SignInWithPassword(ctx context.Context, req *connect.Request[yodauthv1.SignInWithPasswordRequest]) (*connect.Response[yodauthv1.SignInWithPasswordResponse], error) {
	if err := a.requirePassword(); err != nil {
		return nil, err
	}
	ip, _ := clientIP(ctx)
	res, err := a.s.pw.SignIn(ctx, password.SignInRequest{
		Email: req.Msg.GetEmail(), Password: req.Msg.GetPassword(), IP: ip,
		UserAgent: req.Header().Get("User-Agent"), Transport: transportOf(req.Header()),
	})
	if err != nil {
		return nil, toConnect(err)
	}
	out := &yodauthv1.SignInWithPasswordResponse{Subject: subjectToProto(res.Subject), Session: a.sessionToProto(res.Issued.Row, res.Issued.Row.ID)}
	resp := connect.NewResponse(out)
	out.Token = a.deliver(&res.Issued, resp.Header())
	return resp, nil
}

func (a *authService) SetPassword(ctx context.Context, req *connect.Request[yodauthv1.SetPasswordRequest]) (*connect.Response[yodauthv1.SetPasswordResponse], error) {
	if err := a.requirePassword(); err != nil {
		return nil, err
	}
	p, err := yodauth.RequirePrincipal(ctx)
	if err != nil {
		return nil, toConnect(err)
	}
	if err := a.s.pw.Set(ctx, p, req.Msg.GetPassword()); err != nil {
		return nil, toConnect(err)
	}
	return connect.NewResponse(&yodauthv1.SetPasswordResponse{}), nil
}

func (a *authService) sessionToProto(r store.SessionRow, current string) *yodauthv1.Session {
	return &yodauthv1.Session{
		Id: r.ID, Method: string(r.Method), CreatedAt: ts(r.CreatedAt), AuthenticatedAt: ts(r.AuthenticatedAt),
		LastSeenAt: ts(r.LastSeenAt), ExpiresAt: ts(a.s.sessions.ExpiresAt(r)), UserAgent: r.UserAgent,
		Current: r.ID == current,
	}
}
