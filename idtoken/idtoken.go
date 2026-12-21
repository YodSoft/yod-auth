// Package idtoken signs people in with Google and Apple ID tokens obtained by the platform SDKs.
//
// The client asks for a nonce (Nonce), runs the SDK with it, and sends the ID token back
// (SignIn). The token is verified against the provider's keys, its audience against the
// configured client IDs, and its nonce against the one issued, which is spent. A subject is found
// by (issuer, sub). A new (issuer, sub) joins an existing subject by e-mail only where the
// provider vouches for the address today; otherwise the person proves the mailbox with an e-mail
// link first (ErrEmailProofRequired) and signs in with the provider again while signed in.
//
// For Apple, the authorization code is exchanged for a refresh token, kept sealed by the
// product's key, so RevokeApple can revoke the person's Apple sign-in when the account is
// deleted, as the App Store requires.
package idtoken

import (
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/internal/uuid7"
	"github.com/YodSoft/yod-auth/session"
	"github.com/YodSoft/yod-auth/store"
)

// Provider names an identity provider.
type Provider string

// Providers.
const (
	Google Provider = "google"
	Apple  Provider = "apple"
)

// Issuers, as stored with external links.
const (
	GoogleIssuer = "https://accounts.google.com"
	AppleIssuer  = "https://appleid.apple.com"
)

// Sealer encrypts the provider tokens the library keeps, with the product's key.
// NewAESSealer is one.
type Sealer interface {
	Seal(plain []byte) ([]byte, error)
	Open(sealed []byte) ([]byte, error)
}

// AppleConfig turns on Sign in with Apple.
type AppleConfig struct {
	// ClientIDs are the app's bundle IDs and the Services ID used on the web and Android:
	// every value a token's aud may carry. Required.
	ClientIDs []string
	// TeamID, KeyID and PrivateKey are the Sign in with Apple key (the .p8 file), used to sign
	// the client secret for Apple's token and revoke endpoints. Without them no refresh token is
	// kept and RevokeApple cannot revoke; the App Store requires it for apps that let people
	// delete their account.
	TeamID, KeyID string
	PrivateKey    *ecdsa.PrivateKey
	// Sealer seals Apple's refresh token before it is stored. Required with PrivateKey.
	Sealer Sealer
	// RedirectURI is the Services ID's return URL, where Apple posts the web and Android result
	// (mount AppleCallback there). It is also sent when exchanging codes that arrived that way.
	RedirectURI string
	// ReturnURL is the app page AppleCallback sends the browser to, with ?state=; the page
	// then calls SignIn with that state.
	ReturnURL string
	// Endpoint is Apple's base URL; tests point it elsewhere. Default AppleIssuer.
	Endpoint string
	// Keys overrides Apple's published keys; tests use it.
	Keys oidc.KeySet
}

// Config sets up ID-token sign-in. Zero values take the defaults.
type Config struct {
	// GoogleClientIDs are the OAuth client IDs of the product's apps (Android, iOS, web): every
	// value a Google token's aud may carry. Empty turns Google off.
	GoogleClientIDs []string
	// GoogleKeys overrides Google's published keys; tests use it.
	GoogleKeys oidc.KeySet
	// Apple turns Sign in with Apple on.
	Apple *AppleConfig

	// Admission decides who may sign in. Required.
	Admission yodauth.Admission
	// OnSubjectCreated runs in the transaction that creates a subject. Optional.
	OnSubjectCreated yodauth.SubjectCreated
	// NonceTTL bounds how long a nonce waits for its token. Default 10 minutes.
	NonceTTL time.Duration
	// Skew is the clock skew tolerated on exp and iat. Default 1 minute.
	Skew time.Duration
	// StepUp is how recent a signed-in caller's sign-in must be to link a provider to the
	// caller's subject. Default 10 minutes.
	StepUp time.Duration
	// PerIP limits nonces and sign-ins per client address. Default 30 per 15 minutes.
	PerIP store.Rule
	// HTTPClient calls Apple's token and revoke endpoints and fetches the providers' keys.
	// Default http.DefaultClient.
	HTTPClient *http.Client

	Events yodauth.Events
	Now    func() time.Time
	Random io.Reader
}

// Flow verifies ID tokens and signs people in with them.
type Flow struct {
	cfg      Config
	store    store.Store
	sessions *session.Manager
	google   *oidc.IDTokenVerifier
	apple    *oidc.IDTokenVerifier
}

// New checks cfg and returns a Flow.
func New(st store.Store, sessions *session.Manager, cfg Config) (*Flow, error) {
	if st.Tx == nil || st.Identities == nil || st.Ephemeral == nil || st.Limiter == nil || sessions == nil {
		return nil, errors.New("idtoken: the store needs Tx, Identities, Ephemeral and Limiter, and a session manager")
	}
	if cfg.Admission == nil {
		return nil, errors.New("idtoken: Admission is required")
	}
	if len(cfg.GoogleClientIDs) == 0 && cfg.Apple == nil {
		return nil, errors.New("idtoken: configure Google, Apple or both")
	}
	def := func(d *time.Duration, v time.Duration) {
		if *d == 0 {
			*d = v
		}
	}
	def(&cfg.NonceTTL, 10*time.Minute)
	def(&cfg.Skew, time.Minute)
	def(&cfg.StepUp, yodauth.DefaultStepUp)
	if cfg.PerIP == (store.Rule{}) {
		cfg.PerIP = store.Rule{Limit: 30, Window: 15 * time.Minute}
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = http.DefaultClient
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
	f := &Flow{store: st, sessions: sessions}
	keysCtx := oidc.ClientContext(context.Background(), cfg.HTTPClient)
	// Issuer, audience and expiry are checked here, not by go-oidc: Google uses two issuer
	// spellings, the audience is any of several client IDs, and exp needs the skew allowance.
	vc := &oidc.Config{SkipClientIDCheck: true, SkipIssuerCheck: true, SkipExpiryCheck: true, SupportedSigningAlgs: []string{oidc.RS256}}
	if len(cfg.GoogleClientIDs) > 0 {
		keys := cfg.GoogleKeys
		if keys == nil {
			keys = oidc.NewRemoteKeySet(keysCtx, "https://www.googleapis.com/oauth2/v3/certs")
		}
		f.google = oidc.NewVerifier(GoogleIssuer, keys, vc)
	}
	if cfg.Apple != nil {
		ac := *cfg.Apple // defaults below must not write into the caller's struct
		a := &ac
		cfg.Apple = a
		if len(a.ClientIDs) == 0 {
			return nil, errors.New("idtoken: Apple needs ClientIDs")
		}
		if a.PrivateKey != nil && (a.TeamID == "" || a.KeyID == "" || a.Sealer == nil) {
			return nil, errors.New("idtoken: Apple's key needs TeamID, KeyID and a Sealer")
		}
		if a.Endpoint == "" {
			a.Endpoint = AppleIssuer
		}
		keys := a.Keys
		if keys == nil {
			keys = oidc.NewRemoteKeySet(keysCtx, a.Endpoint+"/auth/keys")
		}
		f.apple = oidc.NewVerifier(AppleIssuer, keys, vc)
	}
	f.cfg = cfg
	return f, nil
}

func (f *Flow) emit(ctx context.Context, e yodauth.Event) {
	e.At = f.cfg.Now()
	e.Method = yodauth.MethodIDToken
	f.cfg.Events.Emit(ctx, e)
}

func (f *Flow) allow(ctx context.Context, ip string) error {
	if ip == "" {
		return yodauth.ErrUnavailable
	}
	ok, retry, err := f.store.Limiter.Allow(ctx, "idtoken:ip:"+ip, f.cfg.PerIP)
	if err != nil {
		return err
	}
	if !ok {
		return yodauth.RateLimited(retry)
	}
	return nil
}

func digestHex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// Nonce issues a single-use nonce for one sign-in. Google's SDK takes it as is; Apple's takes its
// SHA-256 in hex (AppleNonce), which is what Apple's token then carries.
func (f *Flow) Nonce(ctx context.Context, ip string) (nonce string, expires time.Time, err error) {
	if err := f.allow(ctx, ip); err != nil {
		return "", time.Time{}, err
	}
	b := make([]byte, 32)
	if _, err := io.ReadFull(f.cfg.Random, b); err != nil {
		return "", time.Time{}, err
	}
	n := base64.RawURLEncoding.EncodeToString(b)
	if err := f.store.Ephemeral.Set(ctx, "idtoken:nonce:"+digestHex(n), []byte{1}, f.cfg.NonceTTL); err != nil {
		return "", time.Time{}, err
	}
	return n, f.cfg.Now().Add(f.cfg.NonceTTL), nil
}

// AppleNonce is what the client passes to Apple for the raw nonce n. Apple echoes whatever it
// receives, so the convention is the library's, and the Dart client applies the same.
func AppleNonce(n string) string { return digestHex(n) }

// claims is what the library reads from an ID token.
type claims struct {
	Iss           string   `json:"iss"`
	Sub           string   `json:"sub"`
	Email         string   `json:"email"`
	EmailVerified flexBool `json:"email_verified"`
	HostedDomain  string   `json:"hd"`
	PrivateEmail  flexBool `json:"is_private_email"`
	Nonce         string   `json:"nonce"`
	aud           string   // the configured client ID the token was issued to
}

// flexBool reads Apple's booleans, which arrive as true or as "true".
type flexBool bool

func (b *flexBool) UnmarshalJSON(data []byte) error {
	s := strings.Trim(string(data), `"`)
	*b = flexBool(s == "true")
	return nil
}

func (f *Flow) verify(ctx context.Context, p Provider, raw, nonce string) (claims, error) {
	var (
		v       *oidc.IDTokenVerifier
		aud     []string
		issuers []string
		want    string
	)
	switch {
	case p == Google && f.google != nil:
		v, aud, want = f.google, f.cfg.GoogleClientIDs, nonce
		issuers = []string{GoogleIssuer, "accounts.google.com"}
	case p == Apple && f.apple != nil:
		v, aud, want = f.apple, f.cfg.Apple.ClientIDs, AppleNonce(nonce)
		issuers = []string{AppleIssuer}
	default:
		return claims{}, yodauth.Invalid("provider not configured: " + string(p))
	}
	tok, err := v.Verify(ctx, raw)
	if err != nil {
		return claims{}, &yodauth.Error{Reason: yodauth.ReasonUnauthenticated, Detail: "id token: " + err.Error()}
	}
	now := f.cfg.Now()
	var c claims
	switch {
	case tok.Claims(&c) != nil:
		return claims{}, &yodauth.Error{Reason: yodauth.ReasonUnauthenticated, Detail: "id token claims"}
	case !slices.Contains(issuers, c.Iss):
		return claims{}, &yodauth.Error{Reason: yodauth.ReasonUnauthenticated, Detail: "id token issuer"}
	case !slices.ContainsFunc(tok.Audience, func(a string) bool { return slices.Contains(aud, a) }):
		return claims{}, &yodauth.Error{Reason: yodauth.ReasonUnauthenticated, Detail: "id token audience"}
	case !now.Before(tok.Expiry.Add(f.cfg.Skew)):
		return claims{}, &yodauth.Error{Reason: yodauth.ReasonUnauthenticated, Detail: "id token expired"}
	case tok.IssuedAt.After(now.Add(f.cfg.Skew)):
		return claims{}, &yodauth.Error{Reason: yodauth.ReasonUnauthenticated, Detail: "id token issued in the future"}
	case c.Sub == "":
		return claims{}, &yodauth.Error{Reason: yodauth.ReasonUnauthenticated, Detail: "id token without sub"}
	case c.Nonce == "" || c.Nonce != want:
		// A token without a nonce could have been minted for another app's sign-in and replayed.
		return claims{}, &yodauth.Error{Reason: yodauth.ReasonUnauthenticated, Detail: "id token nonce"}
	}
	for _, a := range tok.Audience {
		if slices.Contains(aud, a) {
			c.aud = a
			break
		}
	}
	// One issuer string per provider, so (issuer, sub) links never split.
	if p == Google {
		c.Iss = GoogleIssuer
	}
	return c, nil
}

// vouched reports whether the provider vouches today that the token's subject owns the address.
// Google does for gmail.com and for addresses in the token's managed Workspace domain (hd); for
// any other address ownership may have changed since the Google account was made. Apple vouches
// only for its own private-relay addresses, which are distinct addresses that never link.
func vouched(p Provider, c claims, email string) bool {
	if !bool(c.EmailVerified) || email == "" {
		return false
	}
	domain := email[strings.LastIndexByte(email, '@')+1:]
	switch p {
	case Google:
		return domain == "gmail.com" || c.HostedDomain != "" && strings.EqualFold(domain, c.HostedDomain)
	case Apple:
		return bool(c.PrivateEmail)
	}
	return false
}

// SignInRequest is a sign-in with an ID token.
type SignInRequest struct {
	Provider Provider
	// IDToken is the token from the SDK. For Apple's web and Android flow, leave it empty and set
	// AppleState: the token waits server-side (AppleCallback).
	IDToken string
	// Nonce is the raw nonce from Nonce, as issued.
	Nonce string
	// AuthorizationCode is Apple's code, exchanged for the refresh token RevokeApple needs.
	AuthorizationCode string
	AppleState        string

	IP        string
	UserAgent string
	Transport store.Transport
	// Caller is the signed-in caller, if any. With a recent sign-in, the provider is linked to
	// the caller's subject: that is how a person whose address the provider does not vouch for
	// links it after proving the mailbox.
	Caller *yodauth.Principal
}

// Result is a completed sign-in.
type Result struct {
	Subject yodauth.Subject
	Created bool
	// Linked is true when this sign-in linked the provider to the subject.
	Linked bool
	Issued session.Issued
}

// SignIn verifies the token, spends the nonce, finds, links or creates the subject, and issues a
// session.
func (f *Flow) SignIn(ctx context.Context, req SignInRequest) (Result, error) {
	if err := f.allow(ctx, req.IP); err != nil {
		return Result{}, err
	}
	fromCallback := false
	if req.AppleState != "" {
		if req.Provider != Apple || req.IDToken != "" {
			return Result{}, yodauth.Invalid("apple_state goes alone, with provider apple")
		}
		tok, code, err := f.takeCallback(ctx, req.AppleState)
		if err != nil {
			return Result{}, err
		}
		req.IDToken, req.AuthorizationCode, fromCallback = tok, code, true
	}
	if req.IDToken == "" || req.Nonce == "" {
		return Result{}, yodauth.Invalid("id token and nonce are required")
	}
	// The nonce is spent first, whatever follows: one nonce, one attempt.
	if _, ok, err := f.store.Ephemeral.Take(ctx, "idtoken:nonce:"+digestHex(req.Nonce)); err != nil {
		return Result{}, err
	} else if !ok {
		return Result{}, &yodauth.Error{Reason: yodauth.ReasonUnauthenticated, Detail: "unknown or spent nonce"}
	}
	c, err := f.verify(ctx, req.Provider, req.IDToken, req.Nonce)
	if err != nil {
		return Result{}, err
	}
	email := ""
	if c.Email != "" {
		if email, err = yodauth.NormalizeEmail(c.Email); err != nil {
			email = "" // an address the library cannot store is not one it can link by
		}
	}
	var res Result
	err = f.store.Tx.InTx(ctx, func(ctx context.Context) error {
		var err error
		res, err = f.resolve(ctx, req, c, email)
		if err != nil {
			return err
		}
		res.Issued, err = f.sessions.Issue(ctx, session.IssueRequest{
			Subject: res.Subject.ID, Method: yodauth.MethodIDToken, Transport: req.Transport,
			UserAgent: req.UserAgent, IP: req.IP,
		})
		return err
	})
	if err != nil {
		return Result{}, err
	}
	if req.Provider == Apple && req.AuthorizationCode != "" {
		f.keepAppleToken(ctx, res.Subject.ID, req.AuthorizationCode, c, fromCallback)
	}
	return res, nil
}

func (f *Flow) admit(ctx context.Context, c claims, email string, ok bool, sub *yodauth.Subject) error {
	d, err := f.cfg.Admission.MaySignIn(ctx, yodauth.AdmissionRequest{
		Method: yodauth.MethodIDToken, Purpose: yodauth.PurposeSignIn, Stage: yodauth.StageRedeem,
		Email: email, Issuer: c.Iss, HostedDomain: c.HostedDomain, EmailVouched: ok, Subject: sub,
	})
	if err != nil {
		return fmt.Errorf("idtoken: admission: %w", err)
	}
	if d == yodauth.Deny {
		return yodauth.ErrNotAdmitted
	}
	return nil
}

func (f *Flow) resolve(ctx context.Context, req SignInRequest, c claims, email string) (Result, error) {
	ids := f.store.Identities
	now := f.cfg.Now()
	ok := vouched(req.Provider, c, email)
	live := func(s *yodauth.Subject) error {
		if s.Disabled() {
			return yodauth.ErrDisabled
		}
		return f.admit(ctx, c, email, ok, s)
	}
	link := func(s *yodauth.Subject) (Result, error) {
		if err := live(s); err != nil {
			return Result{}, err
		}
		if err := ids.LinkExternal(ctx, s.ID, c.Iss, c.Sub); err != nil {
			if errors.Is(err, store.ErrExists) {
				return Result{}, yodauth.ErrExists // linked meanwhile, maybe to another subject
			}
			return Result{}, err
		}
		f.emit(ctx, yodauth.Event{Type: yodauth.EventExternalLinked, Subject: s.ID, Email: email})
		return Result{Subject: *s, Linked: true}, nil
	}

	known, err := ids.ByExternal(ctx, c.Iss, c.Sub)
	if err != nil {
		return Result{}, err
	}
	if known != nil {
		if req.Caller != nil && req.Caller.Subject != known.ID {
			return Result{}, yodauth.ErrExists // this provider account belongs to another subject
		}
		if err := live(known); err != nil {
			return Result{}, err
		}
		return Result{Subject: *known}, nil
	}

	if req.Caller != nil {
		// A signed-in person connecting a provider: their own recent sign-in is the proof.
		if err := yodauth.RequireRecentSignIn(*req.Caller, now, f.cfg.StepUp); err != nil {
			return Result{}, err
		}
		s, err := ids.ByID(ctx, req.Caller.Subject)
		if err != nil {
			return Result{}, err
		}
		if s == nil {
			return Result{}, yodauth.ErrUnauthenticated
		}
		return link(s)
	}

	if email != "" {
		existing, err := ids.ByEmail(ctx, email)
		if err != nil {
			return Result{}, err
		}
		if existing != nil {
			if !ok {
				return Result{}, yodauth.ErrEmailProofRequired
			}
			if !existing.EmailVerified() {
				// The provider's word is the first proof of this address: whoever registered it
				// unverified loses the ways in they set up, as with a first e-mail link.
				if err := f.claim(ctx, existing.ID, now); err != nil {
					return Result{}, err
				}
				existing.EmailVerifiedAt = now
			}
			return link(existing)
		}
	}

	if err := f.admit(ctx, c, email, ok, nil); err != nil {
		return Result{}, err
	}
	id, err := uuid7.New(now, f.cfg.Random)
	if err != nil {
		return Result{}, err
	}
	n := yodauth.NewSubject{ID: id, Email: email, CreatedAt: now}
	if ok {
		// An address the provider does not vouch for is kept unverified, so the first e-mail
		// link for it claims the subject from this provider account.
		n.EmailVerifiedAt = now
	}
	s, err := ids.Create(ctx, n)
	if err != nil {
		if errors.Is(err, store.ErrExists) {
			return Result{}, yodauth.ErrExists // the same account signing in twice at once
		}
		return Result{}, err
	}
	if err := ids.LinkExternal(ctx, s.ID, c.Iss, c.Sub); err != nil {
		if errors.Is(err, store.ErrExists) {
			return Result{}, yodauth.ErrExists
		}
		return Result{}, err
	}
	if f.cfg.OnSubjectCreated != nil {
		if err := f.cfg.OnSubjectCreated(ctx, s); err != nil {
			return Result{}, err
		}
	}
	f.emit(ctx, yodauth.Event{Type: yodauth.EventSubjectCreated, Subject: s.ID, Email: email})
	return Result{Subject: s, Created: true, Linked: true}, nil
}

func (f *Flow) claim(ctx context.Context, subjectID string, now time.Time) error {
	if f.store.Passwords != nil {
		if err := f.store.Passwords.Delete(ctx, subjectID); err != nil {
			return err
		}
	}
	if err := f.store.Identities.UnlinkAllExternal(ctx, subjectID); err != nil {
		return err
	}
	if err := f.store.Identities.SetEmailVerified(ctx, subjectID, now); err != nil {
		return err
	}
	f.emit(ctx, yodauth.Event{Type: yodauth.EventEmailClaimed, Subject: subjectID})
	return nil
}

// callbackResult is Apple's form_post result, waiting for the app page.
type callbackResult struct {
	IDToken string `json:"t"`
	Code    string `json:"c"`
}

// AppleCallback receives Sign in with Apple's form_post on the web and Android: a cross-site
// POST, which a Lax cookie does not ride. It keeps the result under the state for 10 minutes and
// answers 303 to AppleConfig.ReturnURL with the state; the page then calls SignIn with it, in a
// normal same-site request that carries the session cookie. Mount it at AppleConfig.RedirectURI,
// outside connectauth.Middleware (cross-origin protection would refuse Apple's POST).
func (f *Flow) AppleCallback() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || f.cfg.Apple == nil || f.cfg.Apple.ReturnURL == "" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		state := r.PostForm.Get("state")
		tok := r.PostForm.Get("id_token")
		if len(state) < 16 || tok == "" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		b, _ := json.Marshal(callbackResult{IDToken: tok, Code: r.PostForm.Get("code")})
		if err := f.store.Ephemeral.Set(r.Context(), "idtoken:apple:"+digestHex(state), b, 10*time.Minute); err != nil {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		sep := "?"
		if strings.Contains(f.cfg.Apple.ReturnURL, "?") {
			sep = "&"
		}
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, f.cfg.Apple.ReturnURL+sep+"state="+urlQueryEscape(state), http.StatusSeeOther)
	})
}

func (f *Flow) takeCallback(ctx context.Context, state string) (string, string, error) {
	// Taken rather than read to free the slot; single use comes from the nonce the token carries.
	b, ok, err := f.store.Ephemeral.Take(ctx, "idtoken:apple:"+digestHex(state))
	if err != nil {
		return "", "", err
	}
	var cr callbackResult
	if !ok || json.Unmarshal(b, &cr) != nil {
		return "", "", &yodauth.Error{Reason: yodauth.ReasonUnauthenticated, Detail: "unknown or spent apple state"}
	}
	return cr.IDToken, cr.Code, nil
}
