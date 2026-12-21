// Package emaillink signs people in, verifies and changes e-mail addresses with one-time links.
// Possession of the mailbox is the factor.
//
// Redemption is never a GET. Corporate mail scanners fetch links before the person does, so the
// link opens a page of the product that shows a button, and the button calls Redeem. The code
// travels in the URL fragment, which never reaches a server log, a proxy or a Referer.
package emaillink

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/internal/token"
	"github.com/YodSoft/yod-auth/internal/uuid7"
	"github.com/YodSoft/yod-auth/session"
	"github.com/YodSoft/yod-auth/store"
)

// Config tunes the flow. Zero values take the defaults where one is given.
type Config struct {
	// RedeemURL is the product page that redeems links, e.g. https://app.example.com/auth/link.
	// The code is appended as a fragment. Required, https only.
	RedeemURL string
	// Prefix of link codes, e.g. "exl". Required, and distinct from the session prefix.
	Prefix string
	// TTL per purpose. Defaults: 15 minutes, and 7 days for invites.
	TTL map[yodauth.Purpose]time.Duration
	// Limits. Defaults: 5 starts per e-mail per 15 minutes, 20 starts and 30 redemptions per IP
	// per 15 minutes.
	PerEmail, PerIP, RedeemPerIP store.Rule

	Admission yodauth.Admission
	Mailer    yodauth.Mailer
	Events    yodauth.Events
	Now       func() time.Time
	Random    io.Reader
}

// Flow runs e-mail links.
type Flow struct {
	cfg      Config
	store    store.Store
	sessions *session.Manager
	redeem   *url.URL
}

// New returns a Flow. The store must have Identities, Ephemeral and Limiter.
func New(s store.Store, sessions *session.Manager, cfg Config) (*Flow, error) {
	if s.Identities == nil || s.Ephemeral == nil || s.Limiter == nil {
		return nil, errors.New("emaillink: store needs Identities, Ephemeral and Limiter")
	}
	if sessions == nil {
		return nil, errors.New("emaillink: nil session manager")
	}
	u, err := url.Parse(cfg.RedeemURL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.Fragment != "" || u.User != nil {
		return nil, fmt.Errorf("emaillink: RedeemURL must be an https URL without fragment, got %q", cfg.RedeemURL)
	}
	if !token.ValidPrefix(cfg.Prefix) || cfg.Prefix == sessions.Prefix() {
		return nil, fmt.Errorf("emaillink: invalid prefix %q", cfg.Prefix)
	}
	if cfg.Admission == nil || cfg.Mailer == nil {
		return nil, errors.New("emaillink: Admission and Mailer are required")
	}
	ttl := map[yodauth.Purpose]time.Duration{
		yodauth.PurposeSignIn:      15 * time.Minute,
		yodauth.PurposeVerifyEmail: 15 * time.Minute,
		yodauth.PurposeChangeEmail: 15 * time.Minute,
		yodauth.PurposeInvite:      7 * 24 * time.Hour,
	}
	for p, d := range cfg.TTL {
		if _, ok := ttl[p]; !ok || d <= 0 {
			return nil, fmt.Errorf("emaillink: bad TTL for %q", p)
		}
		ttl[p] = d
	}
	cfg.TTL = ttl
	def := func(r *store.Rule, d store.Rule) {
		if r.Limit == 0 {
			*r = d
		}
	}
	def(&cfg.PerEmail, store.Rule{Limit: 5, Window: 15 * time.Minute})
	def(&cfg.PerIP, store.Rule{Limit: 20, Window: 15 * time.Minute})
	def(&cfg.RedeemPerIP, store.Rule{Limit: 30, Window: 15 * time.Minute})
	if cfg.Events == nil {
		cfg.Events = yodauth.NoEvents
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Random == nil {
		cfg.Random = rand.Reader
	}
	return &Flow{cfg: cfg, store: s, sessions: sessions, redeem: u}, nil
}

// StartRequest asks for a link.
type StartRequest struct {
	Email   string
	Purpose yodauth.Purpose
	// ContinuePath is where the product sends the person after redemption: a path on the app,
	// returned by Redeem. It is checked to keep it from becoming an open redirect.
	ContinuePath string
	// Subject is the signed-in subject, required for verify_email and change_email.
	Subject string
	IP      string
}

// pending is what the Ephemeral store keeps under the code's hash.
type pending struct {
	Email        string          `json:"e"`
	Purpose      yodauth.Purpose `json:"p"`
	ContinuePath string          `json:"c,omitempty"`
	Subject      string          `json:"s,omitempty"`
}

func key(hash []byte) string { return "emaillink:" + hex.EncodeToString(hash) }

func limitKey(kind, v string) string {
	h := sha256.Sum256([]byte(v)) // keeps raw addresses out of limiter keys, which may be logged
	return "emaillink:" + kind + ":" + hex.EncodeToString(h[:16])
}

func (f *Flow) allow(ctx context.Context, k string, r store.Rule) error {
	ok, retry, err := f.store.Limiter.Allow(ctx, k, r)
	if err != nil {
		return fmt.Errorf("emaillink: limiter: %w", err)
	}
	if !ok {
		return yodauth.RateLimited(retry)
	}
	return nil
}

// Start sends a link. For sign_in and invite it answers the same whether or not the address is
// known or admitted, so it cannot be used to enumerate accounts; a refusal shows only in Events.
func (f *Flow) Start(ctx context.Context, req StartRequest) error {
	email, err := yodauth.NormalizeEmail(req.Email)
	if err != nil {
		return err
	}
	if err := CheckContinuePath(req.ContinuePath); err != nil {
		return err
	}
	ttl, ok := f.cfg.TTL[req.Purpose]
	if !ok {
		return yodauth.Invalid("unknown purpose")
	}
	needsSubject := req.Purpose == yodauth.PurposeVerifyEmail || req.Purpose == yodauth.PurposeChangeEmail
	if needsSubject != (req.Subject != "") {
		return yodauth.Invalid("subject must be set exactly for verify_email and change_email")
	}
	if req.IP != "" {
		if err := f.allow(ctx, limitKey("ip", req.IP), f.cfg.PerIP); err != nil {
			return err
		}
	}
	if err := f.allow(ctx, limitKey("email", email), f.cfg.PerEmail); err != nil {
		return err
	}

	now := f.cfg.Now()
	ev := yodauth.Event{At: now, Purpose: req.Purpose, Email: email, IP: req.IP, Method: yodauth.MethodEmailLink}
	existing, err := f.store.Identities.ByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("emaillink: lookup: %w", err)
	}

	switch req.Purpose {
	case yodauth.PurposeSignIn, yodauth.PurposeInvite:
		refused := existing != nil && existing.Disabled()
		if !refused {
			d, err := f.cfg.Admission.MaySignIn(ctx, yodauth.AdmissionRequest{
				Method: yodauth.MethodEmailLink, Purpose: req.Purpose, Email: email, Subject: existing, Stage: yodauth.StageStart,
			})
			if err != nil {
				return fmt.Errorf("emaillink: admission: %w", err)
			}
			refused = d == yodauth.Deny
		}
		if refused {
			ev.Type = yodauth.EventLinkRefused
			if existing != nil {
				ev.Subject = existing.ID
			}
			f.cfg.Events.Emit(ctx, ev)
			return nil
		}
		if existing != nil {
			req.Subject = existing.ID
		}
	case yodauth.PurposeVerifyEmail:
		s, err := f.store.Identities.ByID(ctx, req.Subject)
		if err != nil {
			return fmt.Errorf("emaillink: lookup: %w", err)
		}
		if s == nil || s.Disabled() || s.Email != email {
			return yodauth.Invalid("verify_email is for the subject's current address")
		}
	case yodauth.PurposeChangeEmail:
		// A taken address gets no link but the same answer: telling the caller would turn this
		// into an enumeration oracle for signed-in users.
		if existing != nil {
			ev.Type, ev.Subject = yodauth.EventLinkRefused, req.Subject
			f.cfg.Events.Emit(ctx, ev)
			return nil
		}
	}

	code, hash, err := token.New(f.cfg.Prefix, f.cfg.Random)
	if err != nil {
		return err
	}
	val, err := json.Marshal(pending{Email: email, Purpose: req.Purpose, ContinuePath: req.ContinuePath, Subject: req.Subject})
	if err != nil {
		return err
	}
	if err := f.store.Ephemeral.Set(ctx, key(hash), val, ttl); err != nil {
		return fmt.Errorf("emaillink: store: %w", err)
	}
	u := *f.redeem
	u.Fragment = ""
	link := u.String() + "#code=" + code
	ev.Subject = req.Subject
	if err := f.cfg.Mailer.SendLink(ctx, yodauth.LinkMail{To: email, URL: link, Purpose: req.Purpose, ExpiresAt: now.Add(ttl), SubjectID: req.Subject}); err != nil {
		// The caller gets the same answer as for a refused address; the failure is for operators.
		ev.Type, ev.Err = yodauth.EventLinkMailFailed, err
		f.cfg.Events.Emit(ctx, ev)
		return nil
	}
	ev.Type = yodauth.EventLinkSent
	f.cfg.Events.Emit(ctx, ev)
	return nil
}

// RedeemRequest redeems a code.
type RedeemRequest struct {
	Code      string
	IP        string
	UserAgent string
	// Subject is the signed-in subject, if any. change_email links redeem only for the subject
	// that asked for them.
	Subject string
}

// Result is a redeemed link. Session is set for sign_in and invite.
type Result struct {
	Purpose      yodauth.Purpose
	Subject      yodauth.Subject
	Created      bool // the subject was created by this redemption
	ContinuePath string
	Session      *session.Issued
}

// Redeem consumes a code. An unknown, used or expired code is ErrLinkGone, one answer for all
// three, so the caller learns nothing about which.
func (f *Flow) Redeem(ctx context.Context, req RedeemRequest) (Result, error) {
	if req.IP != "" {
		if err := f.allow(ctx, limitKey("redeem-ip", req.IP), f.cfg.RedeemPerIP); err != nil {
			return Result{}, err
		}
	}
	if !token.Has(req.Code, f.cfg.Prefix) {
		return Result{}, yodauth.ErrLinkGone
	}
	raw, ok, err := f.store.Ephemeral.Take(ctx, key(token.Hash(req.Code)))
	if err != nil {
		return Result{}, fmt.Errorf("emaillink: take: %w", err)
	}
	if !ok {
		return Result{}, yodauth.ErrLinkGone
	}
	var p pending
	if err := json.Unmarshal(raw, &p); err != nil {
		return Result{}, fmt.Errorf("emaillink: corrupt pending link: %w", err)
	}
	now := f.cfg.Now()
	res := Result{Purpose: p.Purpose, ContinuePath: p.ContinuePath}

	switch p.Purpose {
	case yodauth.PurposeSignIn, yodauth.PurposeInvite:
		s, created, err := f.signIn(ctx, p, now)
		if err != nil {
			return Result{}, err
		}
		is, err := f.sessions.Issue(ctx, session.IssueRequest{Subject: s.ID, Method: yodauth.MethodEmailLink, UserAgent: req.UserAgent, IP: req.IP})
		if err != nil {
			return Result{}, err
		}
		res.Subject, res.Created, res.Session = s, created, &is

	case yodauth.PurposeVerifyEmail:
		s, err := f.liveSubject(ctx, p.Subject)
		if err != nil {
			return Result{}, err
		}
		if s.Email != p.Email {
			// The address changed after the link was sent; verifying it would verify the wrong one.
			return Result{}, yodauth.ErrLinkGone
		}
		if err := f.store.Identities.SetEmailVerified(ctx, s.ID, now); err != nil {
			return Result{}, fmt.Errorf("emaillink: verify: %w", err)
		}
		s.EmailVerifiedAt = now
		res.Subject = s
		f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventEmailVerified, At: now, Subject: s.ID, Email: p.Email, IP: req.IP})

	case yodauth.PurposeChangeEmail:
		if req.Subject != p.Subject {
			// Opened by someone else: consumed anyway, so a forwarded link is dead for everyone.
			return Result{}, yodauth.ErrLinkGone
		}
		s, err := f.liveSubject(ctx, p.Subject)
		if err != nil {
			return Result{}, err
		}
		if err := f.store.Identities.SetEmail(ctx, s.ID, p.Email, now); err != nil {
			if errors.Is(err, store.ErrExists) {
				return Result{}, yodauth.ErrExists
			}
			return Result{}, fmt.Errorf("emaillink: change: %w", err)
		}
		s.Email, s.EmailVerifiedAt = p.Email, now
		res.Subject = s
		f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventEmailChanged, At: now, Subject: s.ID, Email: p.Email, IP: req.IP})

	default:
		return Result{}, fmt.Errorf("emaillink: pending link with unknown purpose %q", p.Purpose)
	}
	f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventLinkRedeemed, At: now, Subject: res.Subject.ID, Purpose: p.Purpose, Email: p.Email, IP: req.IP, Method: yodauth.MethodEmailLink})
	return res, nil
}

func (f *Flow) liveSubject(ctx context.Context, id string) (yodauth.Subject, error) {
	s, err := f.store.Identities.ByID(ctx, id)
	if err != nil {
		return yodauth.Subject{}, fmt.Errorf("emaillink: lookup: %w", err)
	}
	if s == nil {
		return yodauth.Subject{}, yodauth.ErrLinkGone
	}
	if s.Disabled() {
		return yodauth.Subject{}, yodauth.ErrDisabled
	}
	return *s, nil
}

// signIn resolves or creates the subject for a sign-in link, asking Admission again: the answer
// may have changed since the link was sent.
func (f *Flow) signIn(ctx context.Context, p pending, now time.Time) (yodauth.Subject, bool, error) {
	existing, err := f.store.Identities.ByEmail(ctx, p.Email)
	if err != nil {
		return yodauth.Subject{}, false, fmt.Errorf("emaillink: lookup: %w", err)
	}
	if existing != nil && existing.Disabled() {
		return yodauth.Subject{}, false, yodauth.ErrDisabled
	}
	d, err := f.cfg.Admission.MaySignIn(ctx, yodauth.AdmissionRequest{
		Method: yodauth.MethodEmailLink, Purpose: p.Purpose, Email: p.Email, Subject: existing, Stage: yodauth.StageRedeem,
	})
	if err != nil {
		return yodauth.Subject{}, false, fmt.Errorf("emaillink: admission: %w", err)
	}
	if d == yodauth.Deny {
		return yodauth.Subject{}, false, yodauth.ErrNotAdmitted
	}
	if existing != nil {
		if !existing.EmailVerified() {
			if err := f.store.Identities.SetEmailVerified(ctx, existing.ID, now); err != nil {
				return yodauth.Subject{}, false, fmt.Errorf("emaillink: verify: %w", err)
			}
			existing.EmailVerifiedAt = now
		}
		return *existing, false, nil
	}
	id, err := uuid7.New(now, f.cfg.Random)
	if err != nil {
		return yodauth.Subject{}, false, err
	}
	s, err := f.store.Identities.Create(ctx, yodauth.NewSubject{ID: id, Email: p.Email, EmailVerifiedAt: now, CreatedAt: now})
	if errors.Is(err, store.ErrExists) {
		// Two links for one new address redeemed at once: the other won; sign in as that subject.
		got, lerr := f.store.Identities.ByEmail(ctx, p.Email)
		if lerr != nil || got == nil {
			return yodauth.Subject{}, false, fmt.Errorf("emaillink: create: %w", err)
		}
		return *got, false, nil
	}
	if err != nil {
		return yodauth.Subject{}, false, fmt.Errorf("emaillink: create: %w", err)
	}
	f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSubjectCreated, At: now, Subject: s.ID, Email: p.Email, Method: yodauth.MethodEmailLink})
	return s, true, nil
}

// CheckContinuePath accepts "" or an absolute path on the app's own origin. Anything a browser
// could read as another origin ("//host", "/\host", a scheme) is refused.
func CheckContinuePath(p string) error {
	if p == "" {
		return nil
	}
	bad := yodauth.Invalid("continue path must be a path on the app")
	if len(p) > 2048 || p[0] != '/' || strings.HasPrefix(p, "//") || strings.ContainsAny(p, "\\\x00\r\n\t") {
		return bad
	}
	for _, c := range p {
		if c < 0x20 || c == 0x7f {
			return bad
		}
	}
	u, err := url.Parse(p)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil || u.Opaque != "" {
		return bad
	}
	return nil
}
