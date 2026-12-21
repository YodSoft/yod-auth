package connectauth

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/emaillink"
	yodauthv1 "github.com/YodSoft/yod-auth/proto/yodauth/v1"
	"github.com/YodSoft/yod-auth/store"
)

type authService struct{ s *Server }

var purposes = map[yodauthv1.LinkPurpose]yodauth.Purpose{
	yodauthv1.LinkPurpose_LINK_PURPOSE_SIGN_IN:      yodauth.PurposeSignIn,
	yodauthv1.LinkPurpose_LINK_PURPOSE_VERIFY_EMAIL: yodauth.PurposeVerifyEmail,
	yodauthv1.LinkPurpose_LINK_PURPOSE_CHANGE_EMAIL: yodauth.PurposeChangeEmail,
	yodauthv1.LinkPurpose_LINK_PURPOSE_INVITE:       yodauth.PurposeInvite,
}

func purposeToProto(p yodauth.Purpose) yodauthv1.LinkPurpose {
	for k, v := range purposes {
		if v == p {
			return k
		}
	}
	return yodauthv1.LinkPurpose_LINK_PURPOSE_UNSPECIFIED
}

func (a *authService) StartEmailLink(ctx context.Context, req *connect.Request[yodauthv1.StartEmailLinkRequest]) (*connect.Response[yodauthv1.StartEmailLinkResponse], error) {
	m := req.Msg
	purpose, ok := purposes[m.GetPurpose()]
	if !ok || purpose == yodauth.PurposeInvite {
		return nil, toConnect(yodauth.Invalid("purpose"))
	}
	sr := emaillink.StartRequest{
		Email: m.GetEmail(), Purpose: purpose, ContinuePath: m.GetContinuePath(),
		IP: a.s.cfg.ClientIP(req.Peer().Addr, req.Header()),
	}
	if purpose != yodauth.PurposeSignIn {
		p, err := yodauth.RequirePrincipal(ctx)
		if err != nil {
			return nil, toConnect(err)
		}
		sr.Subject = p.Subject
	}
	if err := a.s.links.Start(ctx, sr); err != nil {
		return nil, toConnect(err)
	}
	return connect.NewResponse(&yodauthv1.StartEmailLinkResponse{}), nil
}

func (a *authService) RedeemEmailLink(ctx context.Context, req *connect.Request[yodauthv1.RedeemEmailLinkRequest]) (*connect.Response[yodauthv1.RedeemEmailLinkResponse], error) {
	rr := emaillink.RedeemRequest{
		Code: req.Msg.GetCode(), UserAgent: req.Header().Get("User-Agent"),
		IP: a.s.cfg.ClientIP(req.Peer().Addr, req.Header()),
	}
	if p, ok := yodauth.PrincipalFrom(ctx); ok {
		rr.Subject = p.Subject
	}
	res, err := a.s.links.Redeem(ctx, rr)
	if err != nil {
		return nil, toConnect(err)
	}
	out := &yodauthv1.RedeemEmailLinkResponse{
		Purpose: purposeToProto(res.Purpose), Subject: subjectToProto(res.Subject),
		Created: res.Created, ContinuePath: res.ContinuePath,
	}
	resp := connect.NewResponse(out)
	if res.Session != nil {
		out.Session = sessionToProto(res.Session.Row, res.Session.Row.ID)
		if isBrowser(req.Header()) {
			resp.Header().Add("Set-Cookie", a.s.sessionCookie(res.Session.Token, a.s.sessions.AbsoluteTimeout()).String())
		} else {
			out.Token = res.Session.Token
		}
	}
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
	if p.Kind == yodauth.KindSession {
		rows, err := a.s.sessions.List(ctx, p.Subject)
		if err != nil {
			return nil, toConnect(err)
		}
		for _, r := range rows {
			if r.ID == p.SessionID {
				out.Session = sessionToProto(r, p.SessionID)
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
		out.Sessions = append(out.Sessions, sessionToProto(r, p.SessionID))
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

func (a *authService) SignOut(ctx context.Context, req *connect.Request[yodauthv1.SignOutRequest]) (*connect.Response[yodauthv1.SignOutResponse], error) {
	p, err := yodauth.RequirePrincipal(ctx)
	if err != nil {
		return nil, toConnect(err)
	}
	cred, _ := ctx.Value(credentialKey{}).(credential)
	if req.Msg.GetEverywhere() {
		_, err = a.s.sessions.RevokeAll(ctx, p.Subject, "")
	} else if p.Kind == yodauth.KindSession {
		err = a.s.sessions.RevokeToken(ctx, cred.token)
	}
	if err != nil {
		return nil, toConnect(err)
	}
	resp := connect.NewResponse(&yodauthv1.SignOutResponse{})
	if cred.byCookie {
		resp.Header().Add("Set-Cookie", a.s.clearCookie().String())
	}
	return resp, nil
}

func subjectToProto(s yodauth.Subject) *yodauthv1.Subject {
	return &yodauthv1.Subject{Id: s.ID, Email: s.Email, EmailVerified: s.EmailVerified()}
}

func sessionToProto(r store.SessionRow, current string) *yodauthv1.Session {
	return &yodauthv1.Session{
		Id: r.ID, Method: string(r.Method), CreatedAt: timestamppb.New(r.CreatedAt),
		AuthenticatedAt: timestamppb.New(r.AuthenticatedAt), LastSeenAt: timestamppb.New(r.LastSeenAt),
		UserAgent: r.UserAgent, Current: r.ID == current,
	}
}
