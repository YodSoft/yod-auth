// Package connectauth puts the library on the wire: Server wires the methods together from one
// Config, its interceptor turns a cookie or a bearer token into a yodauth.Principal, it serves
// the yodauth.v1.AuthService, and its HTTP middleware does CORS, cross-origin protection and the
// client-address rule that cookie authentication and rate limits need.
package connectauth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"connectrpc.com/connect"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/emaillink"
	"github.com/YodSoft/yod-auth/idtoken"
	"github.com/YodSoft/yod-auth/mcpoauth"
	"github.com/YodSoft/yod-auth/password"
	"github.com/YodSoft/yod-auth/proto/yodauth/v1/yodauthv1connect"
	"github.com/YodSoft/yod-auth/session"
	"github.com/YodSoft/yod-auth/store"
)

// Authenticator resolves bearer tokens the library does not own. It exists for the cut-over from
// a hosted provider, when the product must accept the old provider's tokens for a fixed window.
// ok false means "not mine". The principal's subject must exist in Identities and be live.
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
	// protection trusts. "*" is refused: it cannot carry cookies. Required.
	AppOrigins []string
	// ClientIP returns the caller's address under the product's trusted-proxy rule. Behind a
	// reverse proxy RemoteAddr is the proxy, and a per-IP limit keyed on it throttles everyone at
	// once, so there is no default. Required.
	ClientIP func(r *http.Request) netip.Addr
	// CookieName is the session cookie's name without the __Host- prefix. Default "session".
	CookieName string
	// Public lists the product's own procedures ("/pkg.Service/Method") that run without a
	// principal. Everything else needs one: the interceptor fails closed.
	Public []string
	// AssistantProcedures lists the procedures an assistant's (OAuth) token may call. Default
	// none. The AuthService is never callable with one, whatever this says.
	AssistantProcedures []string
	// StepUp is how recent a sign-in must be for StartEmailChange. Default 10 minutes.
	StepUp time.Duration
	// Fallback resolves bearer tokens that carry none of the library's prefixes. Optional.
	Fallback Authenticator
	// OAuth turns on the authorization server for assistants (MCP clients). Optional. Store,
	// ClientIP, StepUp, Events, Now and Random default to this Config's.
	OAuth *mcpoauth.Config
	// IDToken turns on sign-in with Google and Apple. Optional. Admission and OnSubjectCreated
	// default to EmailLink's; StepUp, Events, Now and Random to this Config's.
	IDToken *idtoken.Config
	// Password turns on password sign-in. Optional. Admission defaults to EmailLink's; StepUp,
	// Events, Now and Random to this Config's. Resets go through EmailLink either way.
	Password *password.Config

	Events yodauth.Events
	Now    func() time.Time
	Random io.Reader
}

// Server is the wired library.
type Server struct {
	cfg        Config
	sessions   *session.Manager
	links      *emaillink.Flow
	oauth      *mcpoauth.Server
	idt        *idtoken.Flow
	pw         *password.Flow
	public     map[string]bool
	assistants map[string]bool
	cookie     string
	cop        *http.CrossOriginProtection
	origins    map[string]bool
}

// New checks the configuration and wires sessions and e-mail links.
func New(cfg Config) (*Server, error) {
	st := cfg.Store
	if st.Tx == nil || st.Identities == nil || st.Sessions == nil || st.Ephemeral == nil {
		return nil, errors.New("connectauth: the store needs Tx, Identities, Sessions and Ephemeral")
	}
	if st.Limiter == nil {
		// Every unauthenticated endpoint is rate limited; without a limiter that promise breaks,
		// so the library refuses to start.
		return nil, errors.New("connectauth: a Limiter is required")
	}
	if cfg.ClientIP == nil {
		return nil, errors.New("connectauth: ClientIP is required")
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
	if cfg.StepUp == 0 {
		cfg.StepUp = yodauth.DefaultStepUp
	}
	if cfg.CookieName == "" {
		cfg.CookieName = "session"
	}
	if !validCookieName(cfg.CookieName) {
		return nil, fmt.Errorf("connectauth: invalid cookie name %q", cfg.CookieName)
	}
	if len(cfg.AppOrigins) == 0 {
		return nil, errors.New("connectauth: at least one app origin is required")
	}
	s := &Server{
		cfg: cfg, cookie: "__Host-" + cfg.CookieName, origins: map[string]bool{},
		cop: http.NewCrossOriginProtection(), assistants: map[string]bool{},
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
	sc.Now, sc.Random, sc.Events = orNow(sc.Now, cfg.Now), orRand(sc.Random, cfg.Random), orEvents(sc.Events, cfg.Events)
	var err error
	if s.sessions, err = session.New(st.Sessions, sc); err != nil {
		return nil, err
	}
	lc := cfg.EmailLink
	lc.Now, lc.Random, lc.Events = orNow(lc.Now, cfg.Now), orRand(lc.Random, cfg.Random), orEvents(lc.Events, cfg.Events)
	if lc.RevokeAll == nil {
		// A reset ends assistant grants too, not only sessions.
		lc.RevokeAll = s.revokeAll
	}
	if s.links, err = emaillink.New(st, s.sessions, lc); err != nil {
		return nil, err
	}
	if cfg.OAuth != nil {
		oc := *cfg.OAuth
		if oc.Store == (store.Store{}) {
			oc.Store = st
		}
		if oc.ClientIP == nil {
			oc.ClientIP = cfg.ClientIP
		}
		if oc.StepUp == 0 {
			oc.StepUp = cfg.StepUp
		}
		oc.Now, oc.Random, oc.Events = orNow(oc.Now, cfg.Now), orRand(oc.Random, cfg.Random), orEvents(oc.Events, cfg.Events)
		if s.oauth, err = mcpoauth.New(oc); err != nil {
			return nil, err
		}
		if s.oauth.Owns(prefixProbe(cfg.Session.Prefix)) {
			return nil, errors.New("connectauth: the OAuth access prefix equals the session prefix")
		}
	}
	if cfg.IDToken != nil {
		ic := *cfg.IDToken
		if ic.Admission == nil {
			ic.Admission = cfg.EmailLink.Admission
		}
		if ic.OnSubjectCreated == nil {
			ic.OnSubjectCreated = cfg.EmailLink.OnSubjectCreated
		}
		if ic.StepUp == 0 {
			ic.StepUp = cfg.StepUp
		}
		ic.Now, ic.Random, ic.Events = orNow(ic.Now, cfg.Now), orRand(ic.Random, cfg.Random), orEvents(ic.Events, cfg.Events)
		if s.idt, err = idtoken.New(st, s.sessions, ic); err != nil {
			return nil, err
		}
	}
	if cfg.Password != nil {
		pc := *cfg.Password
		if pc.Admission == nil {
			pc.Admission = cfg.EmailLink.Admission
		}
		if pc.StepUp == 0 {
			pc.StepUp = cfg.StepUp
		}
		pc.Now, pc.Random, pc.Events = orNow(pc.Now, cfg.Now), orRand(pc.Random, cfg.Random), orEvents(pc.Events, cfg.Events)
		if s.pw, err = password.New(st, s.sessions, pc); err != nil {
			return nil, err
		}
	}
	s.public = map[string]bool{
		yodauthv1connect.AuthServiceStartEmailLinkProcedure:      true,
		yodauthv1connect.AuthServiceDescribeEmailLinkProcedure:   true,
		yodauthv1connect.AuthServiceRedeemEmailLinkProcedure:     true,
		yodauthv1connect.AuthServiceRedeemShortCodeProcedure:     true,
		yodauthv1connect.AuthServiceExchangeLegacyTokenProcedure: true,
		yodauthv1connect.AuthServiceGetIDTokenNonceProcedure:     true,
		yodauthv1connect.AuthServiceSignInWithIDTokenProcedure:   true,
		yodauthv1connect.AuthServiceStartPasswordResetProcedure:  true,
		yodauthv1connect.AuthServiceSignInWithPasswordProcedure:  true,
	}
	for _, p := range cfg.Public {
		s.public[p] = true
	}
	for _, p := range cfg.AssistantProcedures {
		s.assistants[p] = true
	}
	return s, nil
}

func isAuthService(procedure string) bool {
	return strings.HasPrefix(procedure, "/"+yodauthv1connect.AuthServiceName+"/")
}

func orNow(f, d func() time.Time) func() time.Time {
	if f != nil {
		return f
	}
	return d
}

func orRand(r, d io.Reader) io.Reader {
	if r != nil {
		return r
	}
	return d
}

func orEvents(e, d yodauth.Events) yodauth.Events {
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

// PeerIP is a ClientIP for a server that faces the internet directly: the TCP peer. Behind any
// proxy it is wrong; write a ClientIP that reads the header your proxy sets, trusting it only
// from the proxy's address.
func PeerIP(r *http.Request) netip.Addr {
	ap, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	return ap.Addr().Unmap()
}

// Sessions is the session manager, for product code that lists or revokes sessions itself.
func (s *Server) Sessions() *session.Manager { return s.sessions }

// Links is the e-mail link flow, for product code that starts links itself.
func (s *Server) Links() *emaillink.Flow { return s.links }

// OAuth is the authorization server for assistants, nil unless Config.OAuth is set. Mount its
// Handler at the root of the API host, outside Middleware, and wrap the MCP endpoint in its Guard.
func (s *Server) OAuth() *mcpoauth.Server { return s.oauth }

// IDToken is the Google and Apple sign-in, nil unless Config.IDToken is set. With Apple's web
// flow, mount its AppleCallback at AppleConfig.RedirectURI, outside Middleware.
func (s *Server) IDToken() *idtoken.Flow { return s.idt }

// Password is the password sign-in, nil unless Config.Password is set.
func (s *Server) Password() *password.Flow { return s.pw }

// prefixProbe is a well-formed token with the prefix p, to ask Owns whether two prefixes clash.
func prefixProbe(p string) string { return p + "_" + strings.Repeat("A", 43) }

// RevokeAll ends every session of a subject in one transaction. Disabling, deleting and "sign out
// everywhere" go through it; with the OAuth server it also revokes every assistant grant, so an
// assistant an attacker connected does not survive the remedy.
func (s *Server) RevokeAll(ctx context.Context, subjectID string) error {
	if err := s.cfg.Store.Tx.InTx(ctx, func(ctx context.Context) error { return s.revokeAll(ctx, subjectID) }); err != nil {
		return err
	}
	s.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventRevokedAll, At: s.cfg.Now(), Subject: subjectID})
	return nil
}

// revokeAll is RevokeAll inside the caller's transaction.
func (s *Server) revokeAll(ctx context.Context, subjectID string) error {
	if _, err := s.sessions.RevokeAllExcept(ctx, subjectID, ""); err != nil {
		return err
	}
	if s.oauth != nil {
		if _, err := s.oauth.RevokeAll(ctx, subjectID, "revoke_all"); err != nil {
			return err
		}
	}
	return nil
}

// DisableSubject stops a subject from signing in and ends everything it holds.
func (s *Server) DisableSubject(ctx context.Context, subjectID string) error {
	now := s.cfg.Now()
	err := s.cfg.Store.Tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.cfg.Store.Identities.Disable(ctx, subjectID, now); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return yodauth.ErrNotFound
			}
			return err
		}
		return s.RevokeAll(ctx, subjectID)
	})
	if err != nil {
		return err
	}
	s.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSubjectDisabled, At: now, Subject: subjectID})
	return nil
}

// DeleteSubject removes a subject and everything stored below it. The product deletes its own
// rows in the same transaction by calling this from inside its own Store.Tx.InTx.
//
// With Apple configured it first revokes the subject's Apple sign-in, as Apple requires of apps
// that delete accounts. That is a call to Apple, so it happens before the transaction; if it
// fails nothing is deleted and the error is returned, for the product to retry.
func (s *Server) DeleteSubject(ctx context.Context, subjectID string) error {
	if s.idt != nil {
		if err := s.idt.RevokeApple(ctx, subjectID); err != nil {
			return err
		}
	}
	err := s.cfg.Store.Tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.RevokeAll(ctx, subjectID); err != nil {
			return err
		}
		return s.cfg.Store.Identities.Delete(ctx, subjectID)
	})
	if err != nil {
		return err
	}
	s.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSubjectDeleted, At: s.cfg.Now(), Subject: subjectID})
	return nil
}

// Handler returns the AuthService route and handler, with the interceptor installed. Mount it,
// like every handler that accepts the session cookie, behind Middleware.
func (s *Server) Handler(opts ...connect.HandlerOption) (string, http.Handler) {
	opts = append([]connect.HandlerOption{connect.WithInterceptors(s.Interceptor())}, opts...)
	return yodauthv1connect.NewAuthServiceHandler(&authService{s: s}, opts...)
}

type requestInfoKey struct{}

type requestInfo struct{ ip netip.Addr }

func clientIP(ctx context.Context) (string, bool) {
	ri, ok := ctx.Value(requestInfoKey{}).(requestInfo)
	if !ok || !ri.ip.IsValid() {
		return "", false
	}
	return ri.ip.String(), true
}

// Middleware is the HTTP layer the library needs in front of every handler that accepts its
// cookie:
//
//   - CORS for the app origins only. It answers preflights itself; a proxy in front must pass
//     CORS through untouched, never answer preflights or overwrite Access-Control-Allow-Origin.
//   - net/http.CrossOriginProtection, trusting only the app origins.
//   - The client address, from Config.ClientIP, for rate limits.
//
// The interceptor refuses every call that did not pass through it, so forgetting it fails
// closed.
func (s *Server) Middleware(next http.Handler) http.Handler {
	protected := s.cop.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), requestInfoKey{}, requestInfo{ip: s.cfg.ClientIP(r)})
		next.ServeHTTP(w, r.WithContext(ctx))
	}))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Add("Vary", "Origin")
		origin := r.Header.Get("Origin")
		if origin != "" && s.origins[origin] {
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Set("Access-Control-Expose-Headers", exposedHeaders)
		}
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			if origin != "" && s.origins[origin] {
				h.Set("Access-Control-Allow-Methods", "POST")
				h.Set("Access-Control-Allow-Headers", allowedHeaders)
				h.Set("Access-Control-Max-Age", "7200")
			}
			w.WriteHeader(http.StatusNoContent)
			return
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

// sessionCookie builds the cookie. __Host- makes the browser insist on Secure, Path=/ and no
// Domain, so the cookie belongs to the API host alone. Max-Age follows the session's expiry.
func (s *Server) sessionCookie(token string, expires time.Time) string {
	c := &http.Cookie{
		Name: s.cookie, Value: token, Path: "/", Secure: true, HttpOnly: true,
		SameSite: http.SameSiteLaxMode, MaxAge: max(1, int(expires.Sub(s.cfg.Now()).Seconds())),
	}
	return c.String()
}

func (s *Server) clearCookie() string {
	c := &http.Cookie{Name: s.cookie, Value: "", Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1}
	return c.String()
}

// isBrowser tells browser callers from native ones. Browsers send Origin on every POST and
// Sec-Fetch-Site on every request; native HTTP stacks send neither.
func isBrowser(h http.Header) bool {
	return h.Get("Origin") != "" || h.Get("Sec-Fetch-Site") != ""
}

func transportOf(h http.Header) store.Transport {
	if isBrowser(h) {
		return store.TransportCookie
	}
	return store.TransportBearer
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
