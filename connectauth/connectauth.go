// Package connectauth puts the library on the wire: a ConnectRPC interceptor that turns a cookie
// or a bearer token into a yodauth.Principal, the yodauth.v1.AuthService handler, and the HTTP
// middleware (CORS, cross-origin protection) that cookie authentication needs.
package connectauth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"connectrpc.com/connect"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/emaillink"
	"github.com/YodSoft/yod-auth/proto/yodauth/v1/yodauthv1connect"
	"github.com/YodSoft/yod-auth/session"
	"github.com/YodSoft/yod-auth/store"
)

// Authenticator resolves bearer tokens the library does not own. It exists for the cut-over from
// a hosted provider, when the product must accept the old provider's tokens for a fixed window.
// ok false means "not mine": the request is then unauthenticated.
type Authenticator interface {
	Authenticate(ctx context.Context, token string) (p yodauth.Principal, ok bool, err error)
}

// Config wires the library into a product.
type Config struct {
	Store     store.Store
	Session   session.Config
	EmailLink emaillink.Config

	// AppOrigins are the exact origins of the product's browser apps, e.g.
	// "https://app.example.com". They are the only origins CORS answers and cross-origin
	// protection trusts. "*" is refused: it cannot carry cookies.
	AppOrigins []string
	// CookieName is the session cookie's name without the __Host- prefix. Default "session".
	CookieName string
	// Public lists the product's own procedures ("/pkg.Service/Method") that run without a
	// principal. Everything else needs one: the interceptor fails closed.
	Public []string
	// ClientIP extracts the caller's address for rate limits. Behind a proxy the product must
	// supply it, reading the header its proxy sets. Default: the TCP peer's host.
	ClientIP func(peer string, h http.Header) string
	// Fallback resolves bearer tokens that carry none of the library's prefixes. Optional.
	Fallback Authenticator

	Events yodauth.Events
	Now    func() time.Time
	Random io.Reader
}

// Server is the wired library.
type Server struct {
	cfg      Config
	sessions *session.Manager
	links    *emaillink.Flow
	public   map[string]bool
	cookie   string
	cop      *http.CrossOriginProtection
	origins  map[string]bool
}

// New checks the configuration and wires sessions and e-mail links.
func New(cfg Config) (*Server, error) {
	if cfg.Store.Identities == nil || cfg.Store.Sessions == nil || cfg.Store.Ephemeral == nil {
		return nil, errors.New("connectauth: incomplete store")
	}
	if cfg.Store.Limiter == nil {
		// Every unauthenticated endpoint is rate limited; running without a limiter is refusing
		// that guarantee, so the library refuses to start.
		return nil, errors.New("connectauth: a Limiter is required")
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Random == nil {
		cfg.Random = rand.Reader
	}
	if cfg.Events == nil {
		cfg.Events = yodauth.NoEvents
	}
	if cfg.ClientIP == nil {
		cfg.ClientIP = peerHost
	}
	if cfg.CookieName == "" {
		cfg.CookieName = "session"
	}
	if !validCookieName(cfg.CookieName) {
		return nil, fmt.Errorf("connectauth: invalid cookie name %q", cfg.CookieName)
	}
	s := &Server{cfg: cfg, cookie: "__Host-" + cfg.CookieName, origins: map[string]bool{}, cop: http.NewCrossOriginProtection()}
	if len(cfg.AppOrigins) == 0 {
		return nil, errors.New("connectauth: at least one app origin is required")
	}
	for _, o := range cfg.AppOrigins {
		if err := checkOrigin(o); err != nil {
			return nil, err
		}
		if err := s.cop.AddTrustedOrigin(o); err != nil {
			return nil, fmt.Errorf("connectauth: %w", err)
		}
		s.origins[o] = true
	}

	sc := cfg.Session
	sc.Now, sc.Random, sc.Events = or(sc.Now, cfg.Now), orR(sc.Random, cfg.Random), orE(sc.Events, cfg.Events)
	var err error
	if s.sessions, err = session.New(cfg.Store.Sessions, sc); err != nil {
		return nil, err
	}
	lc := cfg.EmailLink
	lc.Now, lc.Random, lc.Events = or(lc.Now, cfg.Now), orR(lc.Random, cfg.Random), orE(lc.Events, cfg.Events)
	if s.links, err = emaillink.New(cfg.Store, s.sessions, lc); err != nil {
		return nil, err
	}
	s.public = map[string]bool{
		yodauthv1connect.AuthServiceStartEmailLinkProcedure:  true,
		yodauthv1connect.AuthServiceRedeemEmailLinkProcedure: true,
	}
	for _, p := range cfg.Public {
		s.public[p] = true
	}
	return s, nil
}

func or(f, d func() time.Time) func() time.Time {
	if f != nil {
		return f
	}
	return d
}

func orR(r, d io.Reader) io.Reader {
	if r != nil {
		return r
	}
	return d
}

func orE(e, d yodauth.Events) yodauth.Events {
	if e != nil {
		return e
	}
	return d
}

func checkOrigin(o string) error {
	u, err := url.Parse(o)
	if err != nil || o == "*" || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return fmt.Errorf("connectauth: app origin must be scheme://host[:port], got %q", o)
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && isLoopback(u.Hostname())) {
		return fmt.Errorf("connectauth: app origin must be https (http only for localhost), got %q", o)
	}
	return nil
}

func isLoopback(h string) bool {
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func validCookieName(n string) bool {
	for _, c := range n {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return n != "" && len(n) <= 64
}

func peerHost(peer string, _ http.Header) string {
	if h, _, err := net.SplitHostPort(peer); err == nil {
		return h
	}
	return peer
}

// Sessions is the session manager, for product code that revokes sessions itself.
func (s *Server) Sessions() *session.Manager { return s.sessions }

// Links is the e-mail link flow, for product code that sends invitations.
func (s *Server) Links() *emaillink.Flow { return s.links }

// DisableSubject stops a subject from signing in and ends every session it has.
func (s *Server) DisableSubject(ctx context.Context, subjectID string) error {
	now := s.cfg.Now()
	if err := s.cfg.Store.Identities.Disable(ctx, subjectID, now); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return yodauth.ErrNotFound
		}
		return err
	}
	if _, err := s.sessions.RevokeAll(ctx, subjectID, ""); err != nil {
		return err
	}
	s.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSubjectDisabled, At: now, Subject: subjectID})
	return nil
}

// Handler returns the AuthService route and handler, with the interceptor installed. Mount it
// behind Middleware.
func (s *Server) Handler(opts ...connect.HandlerOption) (string, http.Handler) {
	opts = append([]connect.HandlerOption{connect.WithInterceptors(s.Interceptor())}, opts...)
	return yodauthv1connect.NewAuthServiceHandler(&authService{s: s}, opts...)
}

// Middleware answers CORS for the app origins only and refuses cross-origin requests from
// anywhere else (net/http.CrossOriginProtection). Wrap every handler that accepts the session
// cookie with it: the AuthService and the product's own ConnectRPC services.
func (s *Server) Middleware(next http.Handler) http.Handler {
	protected := s.cop.Handler(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && s.origins[origin] {
			h := w.Header()
			h.Add("Vary", "Origin")
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Set("Access-Control-Expose-Headers", exposedHeaders)
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				h.Set("Access-Control-Allow-Methods", "GET, POST")
				h.Set("Access-Control-Allow-Headers", allowedHeaders)
				h.Set("Access-Control-Max-Age", "7200")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		protected.ServeHTTP(w, r)
	})
}

// The headers the Connect, gRPC and gRPC-Web protocols send and read.
const (
	allowedHeaders = "Authorization, Content-Type, Connect-Protocol-Version, Connect-Timeout-Ms, " +
		"Connect-Accept-Encoding, Connect-Content-Encoding, Grpc-Timeout, X-Grpc-Web, X-User-Agent"
	exposedHeaders = "Grpc-Status, Grpc-Message, Grpc-Status-Details-Bin, Connect-Content-Encoding, Content-Encoding"
)

// sessionCookie builds the cookie. __Host- forces Secure, Path=/ and no Domain in the browser, so
// the cookie belongs to the API host alone.
func (s *Server) sessionCookie(token string, maxAge time.Duration) *http.Cookie {
	return &http.Cookie{
		Name: s.cookie, Value: token, Path: "/", Secure: true, HttpOnly: true,
		SameSite: http.SameSiteLaxMode, MaxAge: int(maxAge.Seconds()),
	}
}

func (s *Server) clearCookie() *http.Cookie {
	return &http.Cookie{Name: s.cookie, Value: "", Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1}
}

// isBrowser tells browser callers from native ones. Browsers send Origin on every POST and
// Sec-Fetch-Site on every request; native HTTP stacks send neither.
func isBrowser(h http.Header) bool {
	return h.Get("Origin") != "" || h.Get("Sec-Fetch-Site") != ""
}

func bearer(h http.Header) (string, bool) {
	v := h.Get("Authorization")
	if v == "" {
		return "", false
	}
	scheme, tok, ok := strings.Cut(v, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", true // present but unusable: still counts as a credential
	}
	return strings.TrimSpace(tok), true
}

func (s *Server) cookieToken(h http.Header) (string, bool) {
	for _, line := range h.Values("Cookie") {
		cs, err := http.ParseCookie(line)
		if err != nil {
			continue
		}
		for _, c := range cs {
			if c.Name == s.cookie {
				return c.Value, true
			}
		}
	}
	return "", false
}
