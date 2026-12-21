package mcpoauth

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/internal/token"
)

// Authenticate resolves an assistant's access token. Expired tokens, revoked grants and
// disabled or deleted subjects are ErrUnauthenticated. The principal's AuthenticatedAt stays
// zero, so no step-up check passes on it.
func (s *Server) Authenticate(ctx context.Context, tok string) (yodauth.Principal, error) {
	if !s.Owns(tok) {
		return yodauth.Principal{}, yodauth.ErrUnauthenticated
	}
	_, g, err := s.cfg.Store.OAuthGrants.ByAccessHash(ctx, token.Hash(tok))
	if err != nil {
		return yodauth.Principal{}, err
	}
	if g == nil || g.Revoked() {
		return yodauth.Principal{}, yodauth.ErrUnauthenticated
	}
	// Grants are revoked when a subject is disabled through the library; this also covers a
	// product that disables the row directly.
	sub, err := s.cfg.Store.Identities.ByID(ctx, g.SubjectID)
	if err != nil {
		return yodauth.Principal{}, err
	}
	if sub == nil || sub.Disabled() {
		return yodauth.Principal{}, yodauth.ErrUnauthenticated
	}
	return yodauth.Principal{
		Subject: g.SubjectID, Kind: yodauth.KindOAuthAccess, Method: yodauth.MethodOAuth,
		GrantID: g.ID, ClientID: g.ClientID, Scopes: slices.Clone(g.Scopes), Resource: g.Resource,
	}, nil
}

// Guard protects the MCP endpoint: next runs only for a valid access token issued for
// Config.Resource that carries scope ("" for any granted scope), with the principal in the
// request's context (yodauth.PrincipalFrom). Otherwise it answers as the MCP spec and RFC 6750
// say:
//
//   - a browser Origin not in Config.AllowedOrigins: 403;
//   - no token, or a bad, expired or revoked one, or one for another resource: 401 with
//     WWW-Authenticate pointing at the protected resource metadata;
//   - a token without the scope: 403 with error="insufficient_scope".
func (s *Server) Guard(scope string, next http.Handler) http.Handler {
	if scope != "" && !s.scopes[scope] {
		panic("mcpoauth: Guard scope " + scope + " is not in Config.Scopes")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if o := r.Header.Get("Origin"); o != "" && !s.origins[o] {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		tok, ok := bearer(r.Header)
		if !ok {
			s.challenge(w, http.StatusUnauthorized, "", scope)
			return
		}
		p, err := s.Authenticate(r.Context(), tok)
		switch {
		case err == nil && p.Resource != s.cfg.Resource:
			// The audience check: a token for another resource never passes here.
			s.challenge(w, http.StatusUnauthorized, "invalid_token", scope)
		case err == nil && scope != "" && !slices.Contains(p.Scopes, scope):
			s.challenge(w, http.StatusForbidden, "insufficient_scope", scope)
		case err == nil:
			next.ServeHTTP(w, r.WithContext(yodauth.WithPrincipal(r.Context(), p)))
		case errors.Is(err, yodauth.ErrUnauthenticated):
			s.challenge(w, http.StatusUnauthorized, "invalid_token", scope)
		default:
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
		}
	})
}

func (s *Server) challenge(w http.ResponseWriter, status int, code, scope string) {
	if scope == "" {
		scope = strings.Join(s.cfg.DefaultScopes, " ")
	}
	v := `Bearer resource_metadata="` + s.prm + `", scope="` + scope + `"`
	if code != "" {
		v += `, error="` + code + `"`
	}
	w.Header().Set("WWW-Authenticate", v)
	http.Error(w, http.StatusText(status), status)
}

func bearer(h http.Header) (string, bool) {
	scheme, tok, ok := strings.Cut(h.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(tok) == "" {
		return "", false
	}
	return strings.TrimSpace(tok), true
}

// Handler serves the metadata documents and the OAuth endpoints. Mount it at the root of
// Config.Issuer, outside connectauth.Middleware: these routes carry no session cookie, and the
// token endpoint is called cross-origin by browser-based clients.
//
//	/.well-known/oauth-protected-resource[/<resource path>]
//	/.well-known/oauth-authorization-server
//	/oauth/authorize, /oauth/authorize/complete, /oauth/token
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	prm := s.metadata(s.protectedResource())
	mux.Handle("GET /.well-known/oauth-protected-resource", prm)
	if path := strings.TrimPrefix(s.prm, s.cfg.Issuer+"/.well-known/oauth-protected-resource"); path != "" {
		mux.Handle("GET /.well-known/oauth-protected-resource"+path, prm)
	}
	mux.Handle("GET /.well-known/oauth-authorization-server", s.metadata(s.authorizationServer()))
	mux.HandleFunc("GET /oauth/authorize", s.authorize)
	mux.HandleFunc("GET /oauth/authorize/complete", s.complete)
	mux.HandleFunc("/oauth/token", s.cors(s.tokenEndpoint))
	return mux
}

// cors opens a route to any origin without credentials: metadata and tokens are public, and
// browser-based clients fetch them cross-origin.
func (s *Server) cors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, MCP-Protocol-Version")
			w.Header().Set("Access-Control-Max-Age", "7200")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func (s *Server) metadata(doc map[string]any) http.Handler {
	return s.cors(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Header().Set("Content-Type", "application/json")
		writeBody(w, doc)
	})
}

func (s *Server) protectedResource() map[string]any {
	return map[string]any{
		"resource":                 s.cfg.Resource,
		"authorization_servers":    []string{s.cfg.Issuer},
		"scopes_supported":         s.cfg.Scopes,
		"bearer_methods_supported": []string{"header"},
	}
}

func (s *Server) authorizationServer() map[string]any {
	return map[string]any{
		"issuer":                                         s.cfg.Issuer,
		"authorization_endpoint":                         s.cfg.Issuer + "/oauth/authorize",
		"token_endpoint":                                 s.cfg.Issuer + "/oauth/token",
		"response_types_supported":                       []string{"code"},
		"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":               []string{"S256"},
		"token_endpoint_auth_methods_supported":          []string{"none"},
		"scopes_supported":                               s.cfg.Scopes,
		"client_id_metadata_document_supported":          true,
		"authorization_response_iss_parameter_supported": true,
	}
}

// Grant is a connected assistant, for the product's "connected assistants" screen.
type Grant struct {
	ID         string
	ClientID   string
	ClientName string // "" when the client has since left the allowlist
	Resource   string
	Scopes     []string
	CreatedAt  time.Time
	LastUsedAt time.Time
}

// Grants lists the subject's live grants, oldest first.
func (s *Server) Grants(ctx context.Context, subjectID string) ([]Grant, error) {
	rows, err := s.cfg.Store.OAuthGrants.ListFor(ctx, subjectID)
	if err != nil {
		return nil, err
	}
	out := make([]Grant, 0, len(rows))
	for _, g := range rows {
		name := ""
		if c := s.clients[g.ClientID]; c != nil {
			name = c.Name
		}
		out = append(out, Grant{
			ID: g.ID, ClientID: g.ClientID, ClientName: name, Resource: g.Resource,
			Scopes: g.Scopes, CreatedAt: g.CreatedAt, LastUsedAt: g.LastUsedAt,
		})
	}
	slices.SortFunc(out, func(a, b Grant) int { return a.CreatedAt.Compare(b.CreatedAt) })
	return out, nil
}

// RevokeGrant disconnects one of the subject's assistants: its access and refresh tokens stop
// working at once. ErrNotFound when the subject has no live grant with that id.
func (s *Server) RevokeGrant(ctx context.Context, subjectID, grantID string) error {
	ok, err := s.cfg.Store.OAuthGrants.Revoke(ctx, subjectID, grantID, "revoked", s.cfg.Now())
	if err != nil {
		return err
	}
	if !ok {
		return yodauth.ErrNotFound
	}
	s.emit(ctx, yodauth.Event{Type: yodauth.EventGrantRevoked, Subject: subjectID, GrantID: grantID})
	return nil
}

// RevokeAll revokes every grant of the subject. connectauth.Server.RevokeAll calls it inside the
// transaction that also ends the subject's sessions.
func (s *Server) RevokeAll(ctx context.Context, subjectID, reason string) (int, error) {
	return s.cfg.Store.OAuthGrants.RevokeAllFor(ctx, subjectID, reason, s.cfg.Now())
}
