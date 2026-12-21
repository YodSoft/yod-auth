// Package mcpoauth is the OAuth 2.1 authorization server that lets assistants (MCP clients) act
// for a person with a token the person granted and can revoke, and the guard for the product's
// MCP endpoint, which checks those tokens.
//
// It implements the authorization side of the MCP authorization spec: protected resource
// metadata (RFC 9728), authorization server metadata (RFC 8414), the authorization code flow
// with PKCE (S256 only), resource indicators (RFC 8707), the iss parameter (RFC 9207), and
// refresh tokens that rotate on every use. Clients are an allowlist; there is no dynamic
// registration and nothing is fetched from a client.
//
// The consent screen is the product's. Handler's /oauth/authorize stores the request and sends
// the browser to Config.ConsentURL; the screen, signed in, shows Request and calls Decide (both
// on the AuthService through connectauth) and then sends the browser to the URL Decide returns.
package mcpoauth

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
	"slices"
	"strings"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/internal/token"
	"github.com/YodSoft/yod-auth/store"
)

// Client is an assistant allowed to ask for grants.
type Client struct {
	// Name is how the consent screen names it, e.g. "Example Assistant".
	Name string
	// ClientID is the client's https URL (its client metadata document), as it sends it.
	ClientID string
	// RedirectURIs are matched exactly, except that a loopback http URI (127.0.0.1 or [::1])
	// matches on any port, as RFC 8252 requires for native clients.
	RedirectURIs []string
}

// Config sets up the authorization server and the guard.
type Config struct {
	// Issuer is the origin the authorization server is served from, e.g.
	// "https://api.example.com": Handler is mounted at its root. It must be the host that
	// serves the AuthService, because the browser-binding cookie set here must ride the
	// consent screen's Decide call. Required.
	Issuer string
	// Resource is the MCP endpoint's URL, e.g. "https://api.example.com/mcp". Tokens are issued
	// for it alone and the guard accepts no other. Required.
	Resource string
	// ConsentURL is the product's consent screen; the request id is appended as ?request=.
	// Required.
	ConsentURL string
	// Clients is the allowlist. Required.
	Clients []Client
	// Scopes the product defines, e.g. "read", "operate". What each allows is the product's
	// rule. Required. DefaultScopes are granted to a request that names none; default Scopes.
	Scopes        []string
	DefaultScopes []string
	// AllowedOrigins are the browser origins that may call the MCP endpoint; the guard refuses a
	// request with any other Origin (the DNS-rebinding defence the MCP spec asks for). Requests
	// without Origin, which is every non-browser client, pass.
	AllowedOrigins []string

	// AccessPrefix and RefreshPrefix prefix the tokens, per product, e.g. "exa" and "exr".
	// Required and distinct.
	AccessPrefix, RefreshPrefix string
	// Lifetimes. Defaults: access 1 h, refresh 30 days (each rotation issues a fresh one),
	// code 60 s, pending request 10 min, consent ticket 2 min, refresh grace 30 s.
	AccessTTL, RefreshTTL, CodeTTL, RequestTTL, TicketTTL, Grace time.Duration
	// StepUp is how recent the person's sign-in must be to allow a grant. Default 10 minutes.
	StepUp time.Duration
	// BindingCookie names the browser-binding cookie, without the __Host- prefix. Default
	// "oauth-binding".
	BindingCookie string
	// PerIP limits /oauth/authorize, /oauth/authorize/complete and /oauth/token per client
	// address. Default 60 per 15 minutes.
	PerIP store.Rule

	Store store.Store
	// ClientIP is the product's trusted-proxy rule, as in connectauth. Required.
	ClientIP func(r *http.Request) netip.Addr
	Events   yodauth.Events
	Now      func() time.Time
	Random   io.Reader
}

// Server is the authorization server and guard.
type Server struct {
	cfg     Config
	clients map[string]*Client
	scopes  map[string]bool
	origins map[string]bool
	cookie  string
	prm     string // the protected resource metadata URL for the MCP endpoint
}

// New checks cfg and returns a Server.
func New(cfg Config) (*Server, error) {
	st := cfg.Store
	if st.Tx == nil || st.Identities == nil || st.Ephemeral == nil || st.Limiter == nil || st.OAuthGrants == nil {
		return nil, errors.New("mcpoauth: the store needs Tx, Identities, Ephemeral, Limiter and OAuthGrants")
	}
	if cfg.ClientIP == nil {
		return nil, errors.New("mcpoauth: ClientIP is required")
	}
	iss, err := url.Parse(cfg.Issuer)
	if err != nil || !webURL(iss) || iss.Path != "" || iss.RawQuery != "" {
		return nil, fmt.Errorf("mcpoauth: Issuer must be an https origin, got %q", cfg.Issuer)
	}
	res, err := url.Parse(cfg.Resource)
	if err != nil || !webURL(res) || res.RawQuery != "" {
		return nil, fmt.Errorf("mcpoauth: Resource must be an https URL without query, got %q", cfg.Resource)
	}
	if u, err := url.Parse(cfg.ConsentURL); err != nil || !webURL(u) {
		return nil, fmt.Errorf("mcpoauth: ConsentURL must be an https URL, got %q", cfg.ConsentURL)
	}
	if !token.ValidPrefix(cfg.AccessPrefix) || !token.ValidPrefix(cfg.RefreshPrefix) || cfg.AccessPrefix == cfg.RefreshPrefix {
		return nil, errors.New("mcpoauth: AccessPrefix and RefreshPrefix must be valid and distinct")
	}
	s := &Server{cfg: cfg, clients: map[string]*Client{}, scopes: map[string]bool{}, origins: map[string]bool{}}
	if len(cfg.Clients) == 0 {
		return nil, errors.New("mcpoauth: at least one client is required")
	}
	for i := range cfg.Clients {
		c := &s.cfg.Clients[i]
		if u, err := url.Parse(c.ClientID); err != nil || u.Scheme != "https" || u.Host == "" {
			return nil, fmt.Errorf("mcpoauth: client id must be an https URL, got %q", c.ClientID)
		}
		if s.clients[c.ClientID] != nil {
			return nil, fmt.Errorf("mcpoauth: client %q listed twice", c.ClientID)
		}
		if len(c.RedirectURIs) == 0 {
			return nil, fmt.Errorf("mcpoauth: client %q has no redirect URI", c.ClientID)
		}
		for _, r := range c.RedirectURIs {
			if u, err := url.Parse(r); err != nil || !webURL(u) || u.Fragment != "" {
				return nil, fmt.Errorf("mcpoauth: redirect URI must be https (http for loopback), got %q", r)
			}
		}
		s.clients[c.ClientID] = c
	}
	if len(cfg.Scopes) == 0 {
		return nil, errors.New("mcpoauth: at least one scope is required")
	}
	for _, sc := range cfg.Scopes {
		if sc == "" || strings.ContainsAny(sc, " \"\\") {
			return nil, fmt.Errorf("mcpoauth: invalid scope %q", sc)
		}
		s.scopes[sc] = true
	}
	if len(cfg.DefaultScopes) == 0 {
		s.cfg.DefaultScopes = cfg.Scopes
	}
	for _, sc := range s.cfg.DefaultScopes {
		if !s.scopes[sc] {
			return nil, fmt.Errorf("mcpoauth: default scope %q is not in Scopes", sc)
		}
	}
	for _, o := range cfg.AllowedOrigins {
		s.origins[o] = true
	}
	def := func(d *time.Duration, v time.Duration) {
		if *d == 0 {
			*d = v
		}
	}
	c := &s.cfg
	def(&c.AccessTTL, time.Hour)
	def(&c.RefreshTTL, 30*24*time.Hour)
	def(&c.CodeTTL, time.Minute)
	def(&c.RequestTTL, 10*time.Minute)
	def(&c.TicketTTL, 2*time.Minute)
	def(&c.Grace, 30*time.Second)
	def(&c.StepUp, yodauth.DefaultStepUp)
	if c.PerIP == (store.Rule{}) {
		c.PerIP = store.Rule{Limit: 60, Window: 15 * time.Minute}
	}
	if c.BindingCookie == "" {
		c.BindingCookie = "oauth-binding"
	}
	s.cookie = "__Host-" + c.BindingCookie
	if c.Now == nil {
		c.Now = time.Now
	}
	if c.Random == nil {
		c.Random = rand.Reader
	}
	if c.Events == nil {
		c.Events = yodauth.NoEvents
	}
	s.prm = c.Issuer + "/.well-known/oauth-protected-resource" + strings.TrimSuffix(res.Path, "/")
	return s, nil
}

// webURL accepts https, and http only on loopback, where development and native clients live.
func webURL(u *url.URL) bool {
	if u.Host == "" || u.User != nil || u.Fragment != "" {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http" && loopback(u.Hostname())
}

func loopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// Owns reports whether tok is one of this server's access tokens, without a lookup.
func (s *Server) Owns(tok string) bool { return token.Has(tok, s.cfg.AccessPrefix) }

// BindingCookieName is the cookie that binds an authorization request to the browser that
// started it. connectauth reads it on the consent screen's calls.
func (s *Server) BindingCookieName() string { return s.cookie }

// BindingFrom returns the binding cookie's value from request headers, or "".
func (s *Server) BindingFrom(h http.Header) string {
	for _, line := range h.Values("Cookie") {
		cs, err := http.ParseCookie(line)
		if err != nil {
			continue
		}
		for _, c := range cs {
			if c.Name == s.cookie {
				return c.Value
			}
		}
	}
	return ""
}

func (s *Server) emit(ctx context.Context, e yodauth.Event) {
	e.At = s.cfg.Now()
	s.cfg.Events.Emit(ctx, e)
}

// scopeList parses a space-separated scope parameter: every scope known, none repeated. Empty
// means the defaults.
func (s *Server) scopeList(param string) ([]string, bool) {
	if strings.TrimSpace(param) == "" {
		return slices.Clone(s.cfg.DefaultScopes), true
	}
	var out []string
	for sc := range strings.FieldsSeq(param) {
		if !s.scopes[sc] {
			return nil, false
		}
		if !slices.Contains(out, sc) {
			out = append(out, sc)
		}
	}
	return out, true
}

// client returns the allowlisted client for clientID whose redirect URIs include redirect, and
// whether redirect is a loopback one.
func (s *Server) client(clientID, redirect string) (*Client, bool) {
	c := s.clients[clientID]
	if c == nil || redirect == "" {
		return nil, false
	}
	p, err := url.Parse(redirect)
	if err != nil || p.Fragment != "" || p.User != nil {
		return nil, false
	}
	for _, r := range c.RedirectURIs {
		if r == redirect {
			return c, isLoopbackRedirect(p)
		}
		reg, _ := url.Parse(r)
		if isLoopbackRedirect(reg) && p.Scheme == "http" && p.Hostname() == reg.Hostname() &&
			p.Path == reg.Path && p.RawQuery == reg.RawQuery {
			return c, true
		}
	}
	return nil, false
}

func isLoopbackRedirect(u *url.URL) bool {
	if u.Scheme != "http" {
		return false
	}
	ip := net.ParseIP(u.Hostname())
	return ip != nil && ip.IsLoopback()
}
