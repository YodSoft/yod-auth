package mcpoauth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
)

// pending is an authorization request waiting for the person's decision.
type pending struct {
	ClientID    string   `json:"c"`
	RedirectURI string   `json:"r"`
	Challenge   string   `json:"p"`
	State       string   `json:"s"`
	Resource    string   `json:"u"`
	Scopes      []string `json:"o"`
	Binding     []byte   `json:"b"` // SHA-256 of the binding cookie
}

// ticket is the person's decision, waiting for the browser that holds the binding cookie.
type ticket struct {
	Request []byte   `json:"q"` // SHA-256 of the request id
	Pending pending  `json:"p"`
	Subject string   `json:"s"`
	Allow   bool     `json:"a"`
	Scopes  []string `json:"o"`
}

// code is an issued authorization code.
type code struct {
	Subject     string   `json:"s"`
	ClientID    string   `json:"c"`
	RedirectURI string   `json:"r"`
	Challenge   string   `json:"p"`
	Resource    string   `json:"u"`
	Scopes      []string `json:"o"`
}

func digest(s string) []byte {
	h := sha256.Sum256([]byte(s))
	return h[:]
}

func key(kind, secret string) string {
	return "mcpoauth:" + kind + ":" + hex.EncodeToString(digest(secret))
}

// random returns 32 random bytes, base64url: request ids, tickets, codes and binding values,
// none of which is a bearer credential to the API.
func (s *Server) random() (string, error) {
	b := make([]byte, 32)
	if _, err := io.ReadFull(s.cfg.Random, b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (s *Server) put(ctx context.Context, k string, v any, ttl time.Duration) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return s.cfg.Store.Ephemeral.Set(ctx, k, b, ttl)
}

func (s *Server) allow(w http.ResponseWriter, r *http.Request) bool {
	ip := s.cfg.ClientIP(r)
	if !ip.IsValid() {
		http.Error(w, "client address unknown", http.StatusServiceUnavailable)
		return false
	}
	ok, retry, err := s.cfg.Store.Limiter.Allow(r.Context(), "mcpoauth:ip:"+ip.String(), s.cfg.PerIP)
	if err != nil {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return false
	}
	if !ok {
		w.Header().Set("Retry-After", strconv.Itoa(max(1, int(retry.Seconds()))))
		http.Error(w, "slow down", http.StatusTooManyRequests)
		return false
	}
	return true
}

// single returns the parameters, refusing any given more than once (RFC 6749 §3.1).
func single(v url.Values) (map[string]string, bool) {
	out := make(map[string]string, len(v))
	for k, vs := range v {
		if len(vs) != 1 {
			return nil, false
		}
		out[k] = vs[0]
	}
	return out, true
}

// validChallenge accepts a base64url SHA-256: 43 characters.
func validChallenge(c string) bool {
	b, err := base64.RawURLEncoding.DecodeString(c)
	return err == nil && len(b) == sha256.Size && len(c) == 43
}

// authorize is GET /oauth/authorize.
func (s *Server) authorize(w http.ResponseWriter, r *http.Request) {
	if !s.allow(w, r) {
		return
	}
	q, ok := single(r.URL.Query())
	c, _ := s.client(q["client_id"], q["redirect_uri"])
	if c == nil || !ok {
		// Never redirect to an unverified URI: that is an open redirect.
		http.Error(w, "invalid_request: unknown client_id or redirect_uri", http.StatusBadRequest)
		return
	}
	fail := func(code string) { s.redirect(w, r, q["redirect_uri"], q["state"], url.Values{"error": {code}}) }
	switch {
	case q["response_type"] != "code":
		fail("unsupported_response_type")
		return
	case q["code_challenge_method"] != "S256" || !validChallenge(q["code_challenge"]):
		fail("invalid_request")
		return
	case q["resource"] != s.cfg.Resource:
		fail("invalid_target")
		return
	}
	scopes, ok := s.scopeList(q["scope"])
	if !ok {
		fail("invalid_scope")
		return
	}
	binding, err := s.random()
	if err != nil {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	id, err := s.random()
	if err != nil {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	p := pending{
		ClientID: c.ClientID, RedirectURI: q["redirect_uri"], Challenge: q["code_challenge"],
		State: q["state"], Resource: s.cfg.Resource, Scopes: scopes, Binding: digest(binding),
	}
	if err := s.put(r.Context(), key("req", id), p, s.cfg.RequestTTL); err != nil {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: s.cookie, Value: binding, Path: "/", Secure: true, HttpOnly: true,
		SameSite: http.SameSiteLaxMode, MaxAge: int(s.cfg.RequestTTL.Seconds()),
	})
	consent, _ := url.Parse(s.cfg.ConsentURL)
	cq := consent.Query()
	cq.Set("request", id)
	consent.RawQuery = cq.Encode()
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, consent.String(), http.StatusSeeOther)
}

// redirect answers to the client's verified redirect URI, with state and iss (RFC 9207).
func (s *Server) redirect(w http.ResponseWriter, r *http.Request, to, state string, params url.Values) {
	u, _ := url.Parse(to)
	q := u.Query()
	for k, v := range params {
		q[k] = v
	}
	if state != "" {
		q.Set("state", state)
	}
	q.Set("iss", s.cfg.Issuer)
	u.RawQuery = q.Encode()
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, u.String(), http.StatusSeeOther)
}

// RequestInfo is what the consent screen shows.
type RequestInfo struct {
	ClientName  string
	ClientID    string
	RedirectURI string
	// Loopback is true when the code goes to a program on the person's own computer.
	Loopback bool
	Scopes   []string
	Resource string
}

func (s *Server) pendingFor(ctx context.Context, requestID, binding string, take bool) (pending, error) {
	if requestID == "" || binding == "" {
		return pending{}, yodauth.ErrRequestGone
	}
	get := s.cfg.Store.Ephemeral.Get
	if take {
		get = s.cfg.Store.Ephemeral.Take
	}
	b, ok, err := get(ctx, key("req", requestID))
	if err != nil {
		return pending{}, err
	}
	var p pending
	if !ok || json.Unmarshal(b, &p) != nil || subtle.ConstantTimeCompare(p.Binding, digest(binding)) != 1 {
		return pending{}, yodauth.ErrRequestGone
	}
	return p, nil
}

// Request returns a pending request for the consent screen without deciding it. binding is the
// binding cookie of the browser asking (BindingFrom): a request started in another browser is
// ErrRequestGone.
func (s *Server) Request(ctx context.Context, requestID, binding string) (RequestInfo, error) {
	p, err := s.pendingFor(ctx, requestID, binding, false)
	if err != nil {
		return RequestInfo{}, err
	}
	c, loop := s.client(p.ClientID, p.RedirectURI)
	if c == nil {
		return RequestInfo{}, yodauth.ErrRequestGone
	}
	return RequestInfo{
		ClientName: c.Name, ClientID: c.ClientID, RedirectURI: p.RedirectURI, Loopback: loop,
		Scopes: slices.Clone(p.Scopes), Resource: p.Resource,
	}, nil
}

// Decide records the person's answer to a pending request and returns the URL to send the
// browser to, which completes the flow. It is one-shot: a second decision on the same request is
// ErrRequestGone. Allowing needs a session with a recent sign-in; scopes, when given, narrow the
// requested ones.
func (s *Server) Decide(ctx context.Context, p yodauth.Principal, requestID, binding string, allow bool, scopes []string) (string, error) {
	if p.Kind != yodauth.KindSession {
		return "", yodauth.ErrAssistantRefused
	}
	if allow {
		if err := yodauth.RequireRecentSignIn(p, s.cfg.Now(), s.cfg.StepUp); err != nil {
			return "", err
		}
	}
	// Check before taking, so a stale step-up does not burn the request; then take, so only one
	// decision ever wins.
	if _, err := s.pendingFor(ctx, requestID, binding, false); err != nil {
		return "", err
	}
	pend, err := s.pendingFor(ctx, requestID, binding, true)
	if err != nil {
		return "", err
	}
	granted := pend.Scopes
	if allow && len(scopes) > 0 {
		granted = nil
		for _, sc := range scopes {
			if !slices.Contains(pend.Scopes, sc) {
				return "", yodauth.Invalid("scope not requested: " + sc)
			}
			if !slices.Contains(granted, sc) {
				granted = append(granted, sc)
			}
		}
	}
	t, err := s.random()
	if err != nil {
		return "", err
	}
	tk := ticket{Request: digest(requestID), Pending: pend, Subject: p.Subject, Allow: allow, Scopes: granted}
	if err := s.put(ctx, key("ticket", t), tk, s.cfg.TicketTTL); err != nil {
		return "", err
	}
	return s.cfg.Issuer + "/oauth/authorize/complete?" + url.Values{"request": {requestID}, "ticket": {t}}.Encode(), nil
}

// complete is GET /oauth/authorize/complete: the browser that started the request, holding its
// binding cookie, collects the code.
func (s *Server) complete(w http.ResponseWriter, r *http.Request) {
	if !s.allow(w, r) {
		return
	}
	ctx := r.Context()
	q, ok := single(r.URL.Query())
	binding := s.BindingFrom(r.Header)
	if !ok || q["ticket"] == "" || binding == "" {
		http.Error(w, "invalid_request", http.StatusBadRequest)
		return
	}
	b, found, err := s.cfg.Store.Ephemeral.Take(ctx, key("ticket", q["ticket"]))
	if err != nil {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	var tk ticket
	if !found || json.Unmarshal(b, &tk) != nil ||
		subtle.ConstantTimeCompare(tk.Request, digest(q["request"])) != 1 ||
		subtle.ConstantTimeCompare(tk.Pending.Binding, digest(binding)) != 1 {
		// A consent link forwarded to someone else ends here: their browser lacks the cookie.
		http.Error(w, "invalid_request: request gone", http.StatusBadRequest)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: s.cookie, Value: "", Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	p := tk.Pending
	if !tk.Allow {
		s.redirect(w, r, p.RedirectURI, p.State, url.Values{"error": {"access_denied"}})
		return
	}
	c, err := s.random()
	if err != nil {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	rec := code{Subject: tk.Subject, ClientID: p.ClientID, RedirectURI: p.RedirectURI, Challenge: p.Challenge, Resource: p.Resource, Scopes: tk.Scopes}
	if err := s.put(ctx, key("code", c), rec, s.cfg.CodeTTL); err != nil {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	s.redirect(w, r, p.RedirectURI, p.State, url.Values{"code": {c}})
}
