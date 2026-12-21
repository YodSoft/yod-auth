package connectauth

import (
	"context"
	"errors"
	"net/http"

	"connectrpc.com/connect"

	yodauth "github.com/YodSoft/yod-auth"
)

// credential is how the caller authenticated, kept so handlers can answer in kind.
type credential struct {
	token    string
	byCookie bool
	session  bool // a library session, as opposed to a Fallback principal
}

type credentialKey struct{}

// Interceptor authenticates every call. It refuses:
//
//   - calls that did not pass through Middleware;
//   - procedures not listed as public, without a valid credential;
//   - GET under cookie authentication: cross-origin protection lets every GET through, and
//     connect-go serves GET for side-effect-free procedures;
//   - an assistant's (OAuth) token outside Config.AssistantProcedures, and always on the
//     AuthService.
//
// Public procedures run with a principal when the credential is valid and without one
// otherwise, so a stale cookie never blocks signing in again.
func (s *Server) Interceptor() connect.Interceptor { return interceptor{s} }

type interceptor struct{ s *Server }

func (i interceptor) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		if req.Spec().IsClient {
			return next(ctx, req)
		}
		ctx, a, err := i.s.authenticate(ctx, req.Spec().Procedure, req.HTTPMethod(), req.Header())
		if err != nil {
			return nil, err
		}
		resp, err := next(ctx, req)
		if err == nil && a.refresh != "" && resp != nil {
			resp.Header().Add("Set-Cookie", a.refresh)
		}
		return resp, err
	}
}

func (i interceptor) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return next
}

func (i interceptor) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, conn connect.StreamingHandlerConn) error {
		ctx, a, err := i.s.authenticate(ctx, conn.Spec().Procedure, http.MethodPost, conn.RequestHeader())
		if err != nil {
			return err
		}
		if a.refresh != "" {
			conn.ResponseHeader().Add("Set-Cookie", a.refresh)
		}
		return next(ctx, conn)
	}
}

type authResult struct {
	refresh string // a Set-Cookie value when the session slid and rides a cookie
}

func (s *Server) authenticate(ctx context.Context, procedure, method string, h http.Header) (context.Context, authResult, error) {
	if _, ok := ctx.Value(requestInfoKey{}).(requestInfo); !ok {
		return ctx, authResult{}, toConnect(&yodauth.Error{Reason: yodauth.ReasonUnavailable, Detail: "connectauth.Middleware is not mounted"})
	}
	public := s.public[procedure]
	p, cred, refresh, err := s.resolve(ctx, h)
	if err != nil {
		if public && errors.Is(err, yodauth.ErrUnauthenticated) {
			return ctx, authResult{}, nil
		}
		return ctx, authResult{}, toConnect(err)
	}
	if cred.byCookie && method == http.MethodGet {
		return ctx, authResult{}, toConnect(yodauth.Invalid("GET under cookie authentication"))
	}
	if p.Kind == yodauth.KindOAuthAccess && (isAuthService(procedure) || !s.assistants[procedure]) {
		s.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventAssistantRefused, At: s.cfg.Now(), Subject: p.Subject})
		return ctx, authResult{}, toConnect(yodauth.ErrAssistantRefused)
	}
	ctx = context.WithValue(ctx, credentialKey{}, cred)
	return yodauth.WithPrincipal(ctx, p), authResult{refresh: refresh}, nil
}

func (s *Server) resolve(ctx context.Context, h http.Header) (yodauth.Principal, credential, string, error) {
	cookie, hasCookie := s.cookieToken(h)
	tok, hasBearer := bearer(h)
	assistant := hasBearer && s.oauth != nil && s.oauth.Owns(tok)
	libraryBearer := hasBearer && (s.sessions.Owns(tok) || assistant)
	if hasCookie && libraryBearer {
		// Neither may shadow the other: a stale cookie must not win over an explicit bearer, and
		// an injected header must not win over the cookie.
		return yodauth.Principal{}, credential{}, "", yodauth.ErrAmbiguousCredentials
	}
	switch {
	case hasCookie:
		// A bearer only the Fallback would know is ignored beside a library cookie.
		r, err := s.sessions.Resolve(ctx, cookie)
		if err != nil {
			return yodauth.Principal{}, credential{}, "", err
		}
		refresh := ""
		if r.Touched {
			refresh = s.sessionCookie(cookie, s.sessions.ExpiresAt(r.Row))
		}
		return r.Principal, credential{token: cookie, byCookie: true, session: true}, refresh, nil
	case assistant:
		p, err := s.oauth.Authenticate(ctx, tok)
		return p, credential{token: tok}, "", err
	case libraryBearer:
		r, err := s.sessions.Resolve(ctx, tok)
		return r.Principal, credential{token: tok, session: true}, "", err
	case hasBearer && tok != "" && s.cfg.Fallback != nil:
		p, err := s.fallback(ctx, tok)
		return p, credential{token: tok}, "", err
	default:
		return yodauth.Principal{}, credential{}, "", yodauth.ErrUnauthenticated
	}
}

// fallback resolves a legacy token. Its subject must still exist and be live here, so disabling
// or deleting a subject takes effect on old tokens too.
func (s *Server) fallback(ctx context.Context, tok string) (yodauth.Principal, error) {
	p, ok, err := s.cfg.Fallback.Authenticate(ctx, tok)
	if err != nil {
		return yodauth.Principal{}, err
	}
	if !ok {
		return yodauth.Principal{}, yodauth.ErrUnauthenticated
	}
	sub, err := s.cfg.Store.Identities.ByID(ctx, p.Subject)
	if err != nil {
		return yodauth.Principal{}, err
	}
	if sub == nil || sub.Disabled() {
		return yodauth.Principal{}, yodauth.ErrUnauthenticated
	}
	s.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventFallbackAccepted, At: s.cfg.Now(), Subject: p.Subject})
	return p, nil
}
