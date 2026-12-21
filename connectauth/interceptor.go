package connectauth

import (
	"context"
	"errors"
	"net/http"

	"connectrpc.com/connect"

	yodauth "github.com/YodSoft/yod-auth"
)

// credential is how the caller authenticated, kept so handlers can answer in kind (a cookie
// caller signs out by clearing the cookie).
type credential struct {
	token    string
	byCookie bool
}

type credentialKey struct{}

// Interceptor authenticates every call. Procedures not listed as public fail without a valid
// credential; public ones run with a principal when one is valid and without one otherwise, so a
// stale cookie never blocks signing in again.
func (s *Server) Interceptor() connect.Interceptor { return interceptor{s} }

type interceptor struct{ s *Server }

func (i interceptor) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		if req.Spec().IsClient {
			return next(ctx, req)
		}
		ctx, err := i.s.authenticate(ctx, req.Spec().Procedure, req.Header())
		if err != nil {
			return nil, err
		}
		return next(ctx, req)
	}
}

func (i interceptor) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return next
}

func (i interceptor) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, conn connect.StreamingHandlerConn) error {
		ctx, err := i.s.authenticate(ctx, conn.Spec().Procedure, conn.RequestHeader())
		if err != nil {
			return err
		}
		return next(ctx, conn)
	}
}

func (s *Server) authenticate(ctx context.Context, procedure string, h http.Header) (context.Context, error) {
	public := s.public[procedure]
	p, cred, err := s.resolve(ctx, h)
	switch {
	case err == nil:
		ctx = context.WithValue(ctx, credentialKey{}, cred)
		return yodauth.WithPrincipal(ctx, p), nil
	case public && errors.Is(err, yodauth.ErrUnauthenticated):
		return ctx, nil
	default:
		return ctx, toConnect(err)
	}
}

func (s *Server) resolve(ctx context.Context, h http.Header) (yodauth.Principal, credential, error) {
	cookie, hasCookie := s.cookieToken(h)
	tok, hasBearer := bearer(h)
	if hasCookie && hasBearer {
		// Neither may shadow the other: a stale cookie must not win over an explicit bearer, and
		// an injected header must not win over the cookie.
		return yodauth.Principal{}, credential{}, yodauth.ErrAmbiguousCredentials
	}
	switch {
	case hasCookie:
		p, err := s.sessions.Resolve(ctx, cookie)
		return p, credential{token: cookie, byCookie: true}, err
	case hasBearer:
		if tok == "" {
			return yodauth.Principal{}, credential{}, yodauth.ErrUnauthenticated
		}
		if s.sessions.Owns(tok) {
			p, err := s.sessions.Resolve(ctx, tok)
			return p, credential{token: tok}, err
		}
		if s.cfg.Fallback != nil {
			p, ok, err := s.cfg.Fallback.Authenticate(ctx, tok)
			if err != nil {
				return yodauth.Principal{}, credential{}, err
			}
			if ok {
				s.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventFallbackAccepted, At: s.cfg.Now(), Subject: p.Subject})
				return p, credential{token: tok}, nil
			}
		}
		return yodauth.Principal{}, credential{}, yodauth.ErrUnauthenticated
	default:
		return yodauth.Principal{}, credential{}, yodauth.ErrUnauthenticated
	}
}
