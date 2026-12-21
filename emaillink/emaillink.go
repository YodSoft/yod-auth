// Package emaillink signs people in and changes their e-mail address with one-time links, each
// sent with a 6-digit short code. Possession of the mailbox is the factor.
//
// Redemption is never a GET. Mail scanners fetch links before the person does, so the link opens
// a page of the product that calls Describe (which spends nothing) and shows a button; the button
// calls Redeem. The short code covers what links cannot: rewriters that stop a link from opening
// a mobile app, and mail read on another device.
//
// The code travels in the URL fragment, which keeps it out of the API's logs and Referer headers
// but not out of link rewriters, which copy whole URLs. So nothing lives longer than 15 minutes.
package emaillink

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strconv"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/internal/token"
	"github.com/YodSoft/yod-auth/internal/uuid7"
	"github.com/YodSoft/yod-auth/session"
	"github.com/YodSoft/yod-auth/store"
)

// MaxTTL is the longest a link or short code may live.
const MaxTTL = 15 * time.Minute

// Config tunes the flow. Zero values take the defaults where one is given.
type Config struct {
	// RedeemURL is the product page that redeems links, e.g. https://app.example.com/auth/link.
	// The code is appended as a fragment. Required, https only.
	RedeemURL string
	// Prefix of link codes, e.g. "exl". Required, and distinct from the session prefix.
	Prefix string
	// Routes are the names of the places a person may land after redemption ("home",
	// "connect-assistant"). A route is a name the app maps to a screen, never a path or URL, so it
	// can never become an open redirect. DefaultRoute is used when a request names none.
	Routes       []string
	DefaultRoute string
	// TTL of links and short codes. Default and maximum: MaxTTL.
	TTL time.Duration
	// ShortCodeTries is how many wrong short codes kill a flow. Default 5.
	ShortCodeTries int
	// Limits. Defaults per 15 minutes: 5 starts per e-mail, 20 starts per IP, 30 redemptions and
	// 60 descriptions per IP.
	PerEmail, PerIP, RedeemPerIP, DescribePerIP store.Rule

	Admission yodauth.Admission
	Mailer    yodauth.Mailer
	// OnSubjectCreated runs in the transaction that creates a subject. Optional.
	OnSubjectCreated yodauth.SubjectCreated
	// RevokeAll ends everything a subject holds, inside the transaction of a password reset.
	// Default: every session. connectauth sets it to Server.RevokeAll, which revokes assistant
	// grants too.
	RevokeAll func(ctx context.Context, subjectID string) error
	Events    yodauth.Events
	Now       func() time.Time
	Random    io.Reader
}

// Flow runs e-mail links.
type Flow struct {
	cfg      Config
	store    store.Store
	sessions *session.Manager
	redeem   string
}

// New returns a Flow. The store needs Tx, Identities, Ephemeral and Limiter; Passwords is used
// when present.
func New(s store.Store, sessions *session.Manager, cfg Config) (*Flow, error) {
	if s.Tx == nil || s.Identities == nil || s.Ephemeral == nil || s.Limiter == nil {
		return nil, errors.New("emaillink: store needs Tx, Identities, Ephemeral and Limiter")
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
	if cfg.DefaultRoute == "" {
		return nil, errors.New("emaillink: DefaultRoute is required")
	}
	if !slices.Contains(cfg.Routes, cfg.DefaultRoute) {
		cfg.Routes = append(slices.Clone(cfg.Routes), cfg.DefaultRoute)
	}
	if cfg.TTL == 0 {
		cfg.TTL = MaxTTL
	}
	if cfg.TTL < 0 || cfg.TTL > MaxTTL {
		return nil, fmt.Errorf("emaillink: TTL must be at most %v", MaxTTL)
	}
	if cfg.ShortCodeTries == 0 {
		cfg.ShortCodeTries = 5
	}
	def := func(r *store.Rule, d store.Rule) {
		if r.Limit == 0 {
			*r = d
		}
	}
	def(&cfg.PerEmail, store.Rule{Limit: 5, Window: 15 * time.Minute})
	def(&cfg.PerIP, store.Rule{Limit: 20, Window: 15 * time.Minute})
	def(&cfg.RedeemPerIP, store.Rule{Limit: 30, Window: 15 * time.Minute})
	def(&cfg.DescribePerIP, store.Rule{Limit: 60, Window: 15 * time.Minute})
	if cfg.Events == nil {
		cfg.Events = yodauth.NoEvents
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Random == nil {
		cfg.Random = rand.Reader
	}
	if cfg.RevokeAll == nil {
		cfg.RevokeAll = func(ctx context.Context, subjectID string) error {
			_, err := sessions.RevokeAllExcept(ctx, subjectID, "")
			return err
		}
	}
	return &Flow{cfg: cfg, store: s, sessions: sessions, redeem: u.String()}, nil
}

// pending is what Ephemeral keeps under the code's hash.
type pending struct {
	Email     string          `json:"e"`
	Purpose   yodauth.Purpose `json:"p"`
	Route     string          `json:"r"`
	Flow      string          `json:"f"`
	Subject   string          `json:"s,omitempty"`
	CreatedAt int64           `json:"t"` // unix nanoseconds, compared with the address's last redemption
	Admitted  bool            `json:"a"`
}

// flow is what Ephemeral keeps under the flow id: where the code is, and the short code's hash.
type flow struct {
	CodeKey string `json:"k"`
	Short   []byte `json:"h"`
}

func codeKey(hash []byte) string   { return "emaillink:code:" + hex.EncodeToString(hash) }
func flowKey(id string) string     { return "emaillink:flow:" + id }
func triesKey(id string) string    { return "emaillink:tries:" + id }
func doneKey(email string) string  { return "emaillink:done:" + digest(email) }
func limitKey(k, v string) string  { return "emaillink:" + k + ":" + digest(v) }
func shortHash(f, c string) []byte { h := sha256.Sum256([]byte(f + ":" + c)); return h[:] }

// digest keeps raw addresses out of keys, which may show up in a store's logs.
func digest(v string) string {
	h := sha256.Sum256([]byte(v))
	return hex.EncodeToString(h[:16])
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

func (f *Flow) route(r string) (string, error) {
	if r == "" {
		return f.cfg.DefaultRoute, nil
	}
	if !slices.Contains(f.cfg.Routes, r) {
		return "", yodauth.Invalid("unknown route")
	}
	return r, nil
}

// shortCode draws six uniform decimal digits.
func (f *Flow) shortCode() (string, error) {
	var b [4]byte
	for {
		if _, err := io.ReadFull(f.cfg.Random, b[:]); err != nil {
			return "", err
		}
		// Rejecting the top of the range keeps every code equally likely.
		if v := binary.BigEndian.Uint32(b[:]); v < 4_294_000_000 {
			return fmt.Sprintf("%06d", v%1_000_000), nil
		}
	}
}

// StartRequest asks for a sign-in link.
type StartRequest struct {
	Email string
	Route string
	IP    string
}

// Start sends a sign-in link and returns the flow id the short code is redeemed against. It
// answers the same, doing the same work, whether or not the address is known or admitted; the
// only difference is whether the mail is queued, and a refusal shows only in Events.
func (f *Flow) Start(ctx context.Context, req StartRequest) (string, error) {
	email, err := yodauth.NormalizeEmail(req.Email)
	if err != nil {
		return "", err
	}
	route, err := f.route(req.Route)
	if err != nil {
		return "", err
	}
	if err := f.limits(ctx, req.IP, email); err != nil {
		return "", err
	}
	existing, err := f.store.Identities.ByEmail(ctx, email)
	if err != nil {
		return "", fmt.Errorf("emaillink: lookup: %w", err)
	}
	admitted := existing == nil || !existing.Disabled()
	if admitted {
		d, err := f.cfg.Admission.MaySignIn(ctx, yodauth.AdmissionRequest{
			Method: yodauth.MethodEmailLink, Purpose: yodauth.PurposeSignIn, Stage: yodauth.StageStart,
			Email: email, Subject: existing,
		})
		if err != nil {
			return "", fmt.Errorf("emaillink: admission: %w", err)
		}
		admitted = d == yodauth.Allow
	}
	subject := ""
	if existing != nil {
		subject = existing.ID
	}
	return f.issue(ctx, pending{Email: email, Purpose: yodauth.PurposeSignIn, Route: route, Admitted: admitted}, subject, req.IP, "")
}

// StartReset sends a password reset link. Only an existing, live subject gets one, but the answer
// and the work are the same either way. Redeeming it removes the password, ends every session
// and assistant grant, and signs the person in, for the app to ask for a new password.
func (f *Flow) StartReset(ctx context.Context, req StartRequest) (string, error) {
	email, err := yodauth.NormalizeEmail(req.Email)
	if err != nil {
		return "", err
	}
	route, err := f.route(req.Route)
	if err != nil {
		return "", err
	}
	if err := f.limits(ctx, req.IP, email); err != nil {
		return "", err
	}
	existing, err := f.store.Identities.ByEmail(ctx, email)
	if err != nil {
		return "", fmt.Errorf("emaillink: lookup: %w", err)
	}
	admitted := existing != nil && !existing.Disabled()
	subject := ""
	if existing != nil {
		subject = existing.ID
	}
	if admitted {
		d, err := f.cfg.Admission.MaySignIn(ctx, yodauth.AdmissionRequest{
			Method: yodauth.MethodEmailLink, Purpose: yodauth.PurposeResetPassword, Stage: yodauth.StageStart,
			Email: email, Subject: existing,
		})
		if err != nil {
			return "", fmt.Errorf("emaillink: admission: %w", err)
		}
		admitted = d == yodauth.Allow
	}
	return f.issue(ctx, pending{Email: email, Purpose: yodauth.PurposeResetPassword, Route: route, Subject: subject, Admitted: admitted}, subject, req.IP, "")
}

// ChangeRequest asks to move a signed-in subject to a new address. The caller has already
// checked that the sign-in is recent.
type ChangeRequest struct {
	Subject  string
	NewEmail string
	Route    string
	IP       string
}

// StartChange sends a link to the new address and a notice to the old one. A taken address gets
// the same answer and no link, so signed-in callers cannot probe which addresses exist.
func (f *Flow) StartChange(ctx context.Context, req ChangeRequest) (string, error) {
	email, err := yodauth.NormalizeEmail(req.NewEmail)
	if err != nil {
		return "", err
	}
	route, err := f.route(req.Route)
	if err != nil {
		return "", err
	}
	if err := f.limits(ctx, req.IP, email); err != nil {
		return "", err
	}
	s, err := f.liveSubject(ctx, req.Subject)
	if err != nil {
		return "", err
	}
	if s.Email == email {
		return "", yodauth.Invalid("new address equals the current one")
	}
	taken, err := f.store.Identities.ByEmail(ctx, email)
	if err != nil {
		return "", fmt.Errorf("emaillink: lookup: %w", err)
	}
	return f.issue(ctx, pending{Email: email, Purpose: yodauth.PurposeChangeEmail, Route: route, Subject: s.ID, Admitted: taken == nil}, s.ID, req.IP, s.Email)
}

func (f *Flow) limits(ctx context.Context, ip, email string) error {
	if ip == "" {
		return yodauth.ErrUnavailable
	}
	if err := f.allow(ctx, limitKey("start-ip", ip), f.cfg.PerIP); err != nil {
		return err
	}
	return f.allow(ctx, limitKey("start-email", email), f.cfg.PerEmail)
}

// issue stores a link and its short code and, when p is admitted, queues the mail. Refused
// requests do the same work up to the queue.
func (f *Flow) issue(ctx context.Context, p pending, subject, ip, oldEmail string) (string, error) {
	now := f.cfg.Now()
	code, hash, err := token.New(f.cfg.Prefix, f.cfg.Random)
	if err != nil {
		return "", err
	}
	short, err := f.shortCode()
	if err != nil {
		return "", err
	}
	var id [16]byte
	if _, err := io.ReadFull(f.cfg.Random, id[:]); err != nil {
		return "", err
	}
	p.Flow, p.CreatedAt = base64.RawURLEncoding.EncodeToString(id[:]), now.UnixNano()
	pv, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	fv, err := json.Marshal(flow{CodeKey: codeKey(hash), Short: shortHash(p.Flow, short)})
	if err != nil {
		return "", err
	}
	if err := f.store.Ephemeral.Set(ctx, codeKey(hash), pv, f.cfg.TTL); err != nil {
		return "", fmt.Errorf("emaillink: store: %w", err)
	}
	if err := f.store.Ephemeral.Set(ctx, flowKey(p.Flow), fv, f.cfg.TTL); err != nil {
		return "", fmt.Errorf("emaillink: store: %w", err)
	}
	ev := yodauth.Event{At: now, Purpose: p.Purpose, Email: p.Email, IP: ip, Subject: subject, Method: yodauth.MethodEmailLink}
	if !p.Admitted {
		ev.Type = yodauth.EventLinkRefused
		f.cfg.Events.Emit(ctx, ev)
		return p.Flow, nil
	}
	mail := yodauth.LinkMail{
		Kind: yodauth.MailLink, Purpose: p.Purpose, To: p.Email, URL: f.redeem + "#code=" + code,
		ShortCode: short, ExpiresAt: now.Add(f.cfg.TTL), SubjectID: subject, Route: p.Route,
	}
	if err := f.cfg.Mailer.Enqueue(ctx, mail); err != nil {
		// The caller gets the same answer as for a refused address; the failure is for operators.
		ev.Type, ev.Err = yodauth.EventLinkMailFailed, err
		f.cfg.Events.Emit(ctx, ev)
		return p.Flow, nil
	}
	if oldEmail != "" {
		notice := yodauth.LinkMail{
			Kind: yodauth.MailChangeNotice, Purpose: p.Purpose, To: oldEmail, SubjectID: subject,
			NewEmailMasked: yodauth.MaskEmail(p.Email),
		}
		if err := f.cfg.Mailer.Enqueue(ctx, notice); err != nil {
			f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventLinkMailFailed, At: now, Purpose: p.Purpose, Subject: subject, Err: err})
		}
	}
	ev.Type = yodauth.EventLinkQueued
	f.cfg.Events.Emit(ctx, ev)
	return p.Flow, nil
}

// Description is what a redemption page may show before the person presses the button.
type Description struct {
	Purpose     yodauth.Purpose
	EmailMasked string
	Route       string
}

// Describe reads a link without spending it.
func (f *Flow) Describe(ctx context.Context, code, ip string) (Description, error) {
	if ip == "" {
		return Description{}, yodauth.ErrUnavailable
	}
	if err := f.allow(ctx, limitKey("describe-ip", ip), f.cfg.DescribePerIP); err != nil {
		return Description{}, err
	}
	if !token.Has(code, f.cfg.Prefix) {
		return Description{}, yodauth.ErrLinkGone
	}
	raw, ok, err := f.store.Ephemeral.Get(ctx, codeKey(token.Hash(code)))
	if err != nil {
		return Description{}, fmt.Errorf("emaillink: get: %w", err)
	}
	if !ok {
		return Description{}, yodauth.ErrLinkGone
	}
	p, err := decode(raw)
	if err != nil {
		return Description{}, err
	}
	if err := f.alive(ctx, p); err != nil {
		return Description{}, err
	}
	return Description{Purpose: p.Purpose, EmailMasked: yodauth.MaskEmail(p.Email), Route: p.Route}, nil
}

// RedeemRequest redeems a link's code.
type RedeemRequest struct {
	Code      string
	IP        string
	UserAgent string
	// Transport decides the lifetime of the session a sign-in issues.
	Transport store.Transport
	// Subject is the signed-in subject, if any. change_email redeems only for the subject that
	// asked.
	Subject string
}

// ShortCodeRequest redeems a short code against the flow it was sent for.
type ShortCodeRequest struct {
	FlowID    string
	ShortCode string
	IP        string
	UserAgent string
	Transport store.Transport
	Subject   string
}

// Result is a redeemed link. Session is set for sign_in.
type Result struct {
	Purpose yodauth.Purpose
	Subject yodauth.Subject
	Created bool // the subject was created by this redemption
	Route   string
	Session *session.Issued
}

// Redeem consumes a code. An unknown, used or expired code is ErrLinkGone, one answer for all
// three, so the caller learns nothing about which.
func (f *Flow) Redeem(ctx context.Context, req RedeemRequest) (Result, error) {
	if req.IP == "" {
		return Result{}, yodauth.ErrUnavailable
	}
	if err := f.allow(ctx, limitKey("redeem-ip", req.IP), f.cfg.RedeemPerIP); err != nil {
		return Result{}, err
	}
	if !token.Has(req.Code, f.cfg.Prefix) {
		return Result{}, yodauth.ErrLinkGone
	}
	raw, ok, err := f.store.Ephemeral.Take(ctx, codeKey(token.Hash(req.Code)))
	if err != nil {
		return Result{}, fmt.Errorf("emaillink: take: %w", err)
	}
	if !ok {
		return Result{}, yodauth.ErrLinkGone
	}
	p, err := decode(raw)
	if err != nil {
		return Result{}, err
	}
	// The link and its short code are one secret. Spending the code already makes the short code
	// useless (it resolves to this code's key); dropping the flow too keeps nothing behind.
	if _, _, err := f.store.Ephemeral.Take(ctx, flowKey(p.Flow)); err != nil {
		return Result{}, fmt.Errorf("emaillink: take: %w", err)
	}
	return f.finish(ctx, p, req.Subject, req.IP, req.UserAgent, req.Transport)
}

// RedeemShortCode consumes a short code. It works only with the flow id of the Start that sent
// it, and ShortCodeTries wrong guesses kill the flow.
func (f *Flow) RedeemShortCode(ctx context.Context, req ShortCodeRequest) (Result, error) {
	if req.IP == "" {
		return Result{}, yodauth.ErrUnavailable
	}
	if err := f.allow(ctx, limitKey("redeem-ip", req.IP), f.cfg.RedeemPerIP); err != nil {
		return Result{}, err
	}
	if req.FlowID == "" || len(req.FlowID) > 64 {
		return Result{}, yodauth.ErrLinkGone
	}
	n, err := f.store.Ephemeral.Incr(ctx, triesKey(req.FlowID), f.cfg.TTL)
	if err != nil {
		return Result{}, fmt.Errorf("emaillink: count: %w", err)
	}
	if n > int64(f.cfg.ShortCodeTries) {
		// Guesses racing the one that killed the flow may still find it; the counter stops them.
		return Result{}, f.kill(ctx, req.FlowID, req.IP)
	}
	raw, ok, err := f.store.Ephemeral.Get(ctx, flowKey(req.FlowID))
	if err != nil {
		return Result{}, fmt.Errorf("emaillink: get: %w", err)
	}
	if !ok {
		return Result{}, yodauth.ErrLinkGone
	}
	var fl flow
	if err := json.Unmarshal(raw, &fl); err != nil {
		return Result{}, fmt.Errorf("emaillink: corrupt flow: %w", err)
	}
	if subtle.ConstantTimeCompare(fl.Short, shortHash(req.FlowID, req.ShortCode)) != 1 {
		if n == int64(f.cfg.ShortCodeTries) {
			return Result{}, f.kill(ctx, req.FlowID, req.IP)
		}
		return Result{}, yodauth.ErrLinkGone
	}
	if _, ok, err := f.store.Ephemeral.Take(ctx, flowKey(req.FlowID)); err != nil || !ok {
		// Spent concurrently by the link or another correct guess.
		return Result{}, errors.Join(yodauth.ErrLinkGone, err)
	}
	raw, ok, err = f.store.Ephemeral.Take(ctx, fl.CodeKey)
	if err != nil {
		return Result{}, fmt.Errorf("emaillink: take: %w", err)
	}
	if !ok {
		return Result{}, yodauth.ErrLinkGone
	}
	p, err := decode(raw)
	if err != nil {
		return Result{}, err
	}
	return f.finish(ctx, p, req.Subject, req.IP, req.UserAgent, req.Transport)
}

// kill ends a flow after too many wrong short codes; the link it was sent with dies too.
func (f *Flow) kill(ctx context.Context, flowID, ip string) error {
	raw, ok, err := f.store.Ephemeral.Take(ctx, flowKey(flowID))
	if err != nil {
		return fmt.Errorf("emaillink: take: %w", err)
	}
	if ok {
		var fl flow
		if json.Unmarshal(raw, &fl) == nil {
			if _, _, err := f.store.Ephemeral.Take(ctx, fl.CodeKey); err != nil {
				return fmt.Errorf("emaillink: take: %w", err)
			}
		}
		f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventShortCodeExhausted, At: f.cfg.Now(), IP: ip, Method: yodauth.MethodEmailLink})
	}
	return yodauth.ErrLinkGone
}

func decode(raw []byte) (pending, error) {
	var p pending
	if err := json.Unmarshal(raw, &p); err != nil {
		return pending{}, fmt.Errorf("emaillink: corrupt pending link: %w", err)
	}
	return p, nil
}

// alive refuses links older than the last redemption for their address: redeeming one link kills
// every other link still in that inbox.
func (f *Flow) alive(ctx context.Context, p pending) error {
	raw, ok, err := f.store.Ephemeral.Get(ctx, doneKey(p.Email))
	if err != nil {
		return fmt.Errorf("emaillink: get: %w", err)
	}
	if ok {
		done, err := strconv.ParseInt(string(raw), 10, 64)
		if err == nil && p.CreatedAt <= done {
			return yodauth.ErrLinkGone
		}
	}
	return nil
}

func (f *Flow) finish(ctx context.Context, p pending, caller, ip, ua string, transport store.Transport) (Result, error) {
	if err := f.alive(ctx, p); err != nil {
		return Result{}, err
	}
	if !p.Admitted {
		// A refused start stores a pending link only so it costs the same; the code never left
		// the server, so reaching here means something is wrong. Say nothing more than "gone".
		return Result{}, yodauth.ErrLinkGone
	}
	now := f.cfg.Now()
	res := Result{Purpose: p.Purpose, Route: p.Route}
	var err error
	switch p.Purpose {
	case yodauth.PurposeSignIn:
		if transport == "" {
			transport = store.TransportBearer
		}
		err = f.store.Tx.InTx(ctx, func(ctx context.Context) error {
			s, created, err := f.signIn(ctx, p, now)
			if err != nil {
				return err
			}
			is, err := f.sessions.Issue(ctx, session.IssueRequest{Subject: s.ID, Method: yodauth.MethodEmailLink, Transport: transport, UserAgent: ua, IP: ip})
			if err != nil {
				return err
			}
			res.Subject, res.Created, res.Session = s, created, &is
			return nil
		})
	case yodauth.PurposeResetPassword:
		if transport == "" {
			transport = store.TransportBearer
		}
		err = f.store.Tx.InTx(ctx, func(ctx context.Context) error {
			s, err := f.reset(ctx, p, now)
			if err != nil {
				return err
			}
			is, err := f.sessions.Issue(ctx, session.IssueRequest{Subject: s.ID, Method: yodauth.MethodEmailLink, Transport: transport, UserAgent: ua, IP: ip})
			if err != nil {
				return err
			}
			res.Subject, res.Session = s, &is
			return nil
		})
		if err == nil {
			f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventPasswordReset, At: now, Subject: res.Subject.ID, IP: ip})
		}
	case yodauth.PurposeChangeEmail:
		if caller != p.Subject {
			// Opened by someone else: spent anyway, so a forwarded link is dead for everyone.
			return Result{}, yodauth.ErrLinkGone
		}
		err = f.store.Tx.InTx(ctx, func(ctx context.Context) error {
			s, err := f.liveSubject(ctx, p.Subject)
			if err != nil {
				return err
			}
			if err := f.store.Identities.SetEmail(ctx, s.ID, p.Email, now); err != nil {
				if errors.Is(err, store.ErrExists) {
					return yodauth.ErrExists
				}
				return fmt.Errorf("emaillink: change: %w", err)
			}
			s.Email, s.EmailVerifiedAt = p.Email, now
			res.Subject = s
			return nil
		})
		if err == nil {
			f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventEmailChanged, At: now, Subject: p.Subject, Email: p.Email, IP: ip})
		}
	default:
		return Result{}, fmt.Errorf("emaillink: pending link with unknown purpose %q", p.Purpose)
	}
	if err != nil {
		return Result{}, err
	}
	if err := f.store.Ephemeral.Set(ctx, doneKey(p.Email), []byte(strconv.FormatInt(now.UnixNano(), 10)), f.cfg.TTL); err != nil {
		return Result{}, fmt.Errorf("emaillink: store: %w", err)
	}
	f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventLinkRedeemed, At: now, Subject: res.Subject.ID, Purpose: p.Purpose, Email: p.Email, IP: ip, Method: yodauth.MethodEmailLink})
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

// signIn resolves or creates the subject for a sign-in link, inside the caller's transaction,
// asking Admission again: the answer may have changed since the link was sent.
func (f *Flow) signIn(ctx context.Context, p pending, now time.Time) (yodauth.Subject, bool, error) {
	existing, err := f.store.Identities.ByEmail(ctx, p.Email)
	if err != nil {
		return yodauth.Subject{}, false, fmt.Errorf("emaillink: lookup: %w", err)
	}
	if existing != nil && existing.Disabled() {
		return yodauth.Subject{}, false, yodauth.ErrDisabled
	}
	d, err := f.cfg.Admission.MaySignIn(ctx, yodauth.AdmissionRequest{
		Method: yodauth.MethodEmailLink, Purpose: p.Purpose, Stage: yodauth.StageRedeem, Email: p.Email, Subject: existing,
	})
	if err != nil {
		return yodauth.Subject{}, false, fmt.Errorf("emaillink: admission: %w", err)
	}
	if d == yodauth.Deny {
		return yodauth.Subject{}, false, yodauth.ErrNotAdmitted
	}
	if existing != nil {
		if !existing.EmailVerified() {
			if err := f.claim(ctx, existing.ID, p.Email, now); err != nil {
				return yodauth.Subject{}, false, err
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
	if err != nil {
		if errors.Is(err, store.ErrExists) {
			// Two links for one new address redeemed at once; the other won. Failing is safer
			// than signing in to a subject this transaction cannot see committed.
			return yodauth.Subject{}, false, yodauth.ErrLinkGone
		}
		return yodauth.Subject{}, false, fmt.Errorf("emaillink: create: %w", err)
	}
	if f.cfg.OnSubjectCreated != nil {
		if err := f.cfg.OnSubjectCreated(ctx, s); err != nil {
			return yodauth.Subject{}, false, err
		}
	}
	f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSubjectCreated, At: now, Subject: s.ID, Email: p.Email, Method: yodauth.MethodEmailLink})
	return s, true, nil
}

// reset removes the password of the subject the link was sent for and ends everything it holds,
// inside the caller's transaction. The address must still belong to that subject.
func (f *Flow) reset(ctx context.Context, p pending, now time.Time) (yodauth.Subject, error) {
	s, err := f.liveSubject(ctx, p.Subject)
	if err != nil {
		return yodauth.Subject{}, err
	}
	if s.Email != p.Email {
		return yodauth.Subject{}, yodauth.ErrLinkGone // the address moved since the link was sent
	}
	d, err := f.cfg.Admission.MaySignIn(ctx, yodauth.AdmissionRequest{
		Method: yodauth.MethodEmailLink, Purpose: p.Purpose, Stage: yodauth.StageRedeem, Email: p.Email, Subject: &s,
	})
	if err != nil {
		return yodauth.Subject{}, fmt.Errorf("emaillink: admission: %w", err)
	}
	if d == yodauth.Deny {
		return yodauth.Subject{}, yodauth.ErrNotAdmitted
	}
	if !s.EmailVerified() {
		if err := f.claim(ctx, s.ID, p.Email, now); err != nil {
			return yodauth.Subject{}, err
		}
		s.EmailVerifiedAt = now
	}
	if f.store.Passwords != nil {
		if err := f.store.Passwords.Delete(ctx, s.ID); err != nil {
			return yodauth.Subject{}, fmt.Errorf("emaillink: reset: %w", err)
		}
	}
	if err := f.cfg.RevokeAll(ctx, s.ID); err != nil {
		return yodauth.Subject{}, err
	}
	return s, nil
}

// claim is the first proof of an address on a subject that existed unverified. Whoever registered
// the address first must not keep a way in, so the subject's password and external links go
// before the address is marked verified.
func (f *Flow) claim(ctx context.Context, subjectID, email string, now time.Time) error {
	if f.store.Passwords != nil {
		if err := f.store.Passwords.Delete(ctx, subjectID); err != nil {
			return fmt.Errorf("emaillink: claim: %w", err)
		}
	}
	if err := f.store.Identities.UnlinkAllExternal(ctx, subjectID); err != nil {
		return fmt.Errorf("emaillink: claim: %w", err)
	}
	if err := f.store.Identities.SetEmailVerified(ctx, subjectID, now); err != nil {
		return fmt.Errorf("emaillink: claim: %w", err)
	}
	f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventEmailClaimed, At: now, Subject: subjectID, Email: email})
	return nil
}
