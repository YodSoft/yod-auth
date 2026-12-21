// Package password signs people in with an e-mail and a password, hashed with Argon2id.
//
// Passwords are optional; the e-mail link is the default method and the way to reset one. New
// hashes are Argon2id PHC strings that libsodium and other common libraries read; imported bcrypt
// hashes are verified and replaced at the first sign-in.
package password

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/session"
	"github.com/YodSoft/yod-auth/store"
)

// MaxBytes is the longest password accepted, after normalisation. Longer input is refused before
// any hashing.
const MaxBytes = 256

// Blocklist holds passwords the product refuses: common and breached ones, and words from the
// context (the product's name, the person's e-mail). context carries the person's e-mail and its
// local part, then Config.ContextWords.
type Blocklist interface {
	Contains(ctx context.Context, password string, context []string) (bool, error)
}

// Config configures password sign-in.
type Config struct {
	// Params for new hashes. Default DefaultParams. Stored hashes below them are rehashed at the
	// next successful sign-in.
	Params Params
	// Caps bound the parameters a stored hash may ask for. Default DefaultCaps, raised to Params
	// when those are higher.
	Caps Params
	// Legacy verifiers for imported hashes, by PHC prefix. Default: Bcrypt{}.
	Legacy []LegacyVerifier
	// MinLength in characters (code points). Default 15, as NIST SP 800-63B-4 asks when the
	// password is the only factor; 8 is the floor, for products that enforce a second factor.
	MinLength int
	// Blocklist is checked when a password is set. Optional, and strongly advised.
	Blocklist Blocklist
	// ContextWords are passed to Blocklist with every check, e.g. the product's name.
	ContextWords []string
	// Admission is asked at every sign-in. Required.
	Admission yodauth.Admission
	// Concurrency caps hash computations running at once (default 4); each holds Params.Memory.
	// A call waits at most Wait (default 2 seconds) for a slot and then fails with
	// ErrUnavailable, for the client to retry.
	Concurrency int
	Wait        time.Duration
	// PerEmail and PerIP limit sign-in attempts. Defaults 10 and 50 per 15 minutes. The limit is
	// time-based: a locked address opens again when the window passes.
	PerEmail, PerIP store.Rule
	// StepUp is how recent a sign-in must be to set a password. Default yodauth.DefaultStepUp.
	StepUp time.Duration

	Events yodauth.Events
	Now    func() time.Time
	Random io.Reader
}

// Flow signs in with passwords and sets them.
type Flow struct {
	cfg      Config
	store    store.Store
	sessions *session.Manager
	legacy   map[string]LegacyVerifier
	slots    chan struct{}
	dummy    argonHash
	hashes   atomic.Int64 // Argon2id computations, for tests
}

// New checks the configuration and computes the dummy hash unknown addresses are checked against.
func New(st store.Store, sessions *session.Manager, cfg Config) (*Flow, error) {
	if st.Tx == nil || st.Identities == nil || st.Passwords == nil || st.Limiter == nil || sessions == nil {
		return nil, errors.New("password: the store needs Tx, Identities, Passwords and Limiter, and a session manager")
	}
	if cfg.Admission == nil {
		return nil, errors.New("password: Admission is required")
	}
	if cfg.Params == (Params{}) {
		cfg.Params = DefaultParams
	}
	if cfg.Params.Memory < 8*uint32(cfg.Params.Threads) || cfg.Params.Time == 0 || cfg.Params.Threads == 0 {
		return nil, errors.New("password: invalid Argon2id parameters")
	}
	if cfg.Caps == (Params{}) {
		cfg.Caps = DefaultCaps
	}
	cfg.Caps.Memory = max(cfg.Caps.Memory, cfg.Params.Memory)
	cfg.Caps.Time = max(cfg.Caps.Time, cfg.Params.Time)
	cfg.Caps.Threads = max(cfg.Caps.Threads, cfg.Params.Threads)
	if cfg.Legacy == nil {
		cfg.Legacy = []LegacyVerifier{Bcrypt{}}
	}
	if cfg.MinLength == 0 {
		cfg.MinLength = 15
	}
	if cfg.MinLength < 8 {
		return nil, errors.New("password: MinLength below 8")
	}
	if cfg.Concurrency == 0 {
		cfg.Concurrency = 4
	}
	if cfg.Wait == 0 {
		cfg.Wait = 2 * time.Second
	}
	if cfg.PerEmail == (store.Rule{}) {
		cfg.PerEmail = store.Rule{Limit: 10, Window: 15 * time.Minute}
	}
	if cfg.PerIP == (store.Rule{}) {
		cfg.PerIP = store.Rule{Limit: 50, Window: 15 * time.Minute}
	}
	if cfg.StepUp == 0 {
		cfg.StepUp = yodauth.DefaultStepUp
	}
	if cfg.Events == nil {
		cfg.Events = yodauth.NoEvents
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Random == nil {
		cfg.Random = rand.Reader
	}
	f := &Flow{cfg: cfg, store: st, sessions: sessions, legacy: map[string]LegacyVerifier{}, slots: make(chan struct{}, cfg.Concurrency)}
	for _, l := range cfg.Legacy {
		for _, p := range l.Prefixes() {
			if p == argon2Prefix || p == "$2x$" {
				return nil, fmt.Errorf("password: a legacy verifier may not claim %q", p)
			}
			f.legacy[p] = l
		}
	}
	secret := make([]byte, 32)
	if _, err := io.ReadFull(cfg.Random, secret); err != nil {
		return nil, err
	}
	phc, err := newArgon(secret, cfg.Params, cfg.Random)
	if err != nil {
		return nil, err
	}
	if f.dummy, err = parseArgon(phc, cfg.Caps); err != nil {
		return nil, err
	}
	return f, nil
}

// Normalize is what new hashes are computed over: the password in Unicode NFC, as NIST SP
// 800-63B-4 asks, so the same password typed on different keyboards hashes the same. It refuses
// invalid UTF-8 and anything over MaxBytes.
func Normalize(pw string) (string, error) {
	if !utf8.ValidString(pw) {
		return "", yodauth.Invalid("password is not UTF-8")
	}
	n := norm.NFC.String(pw)
	if len(n) > MaxBytes {
		return "", yodauth.ErrPasswordTooLong
	}
	return n, nil
}

// acquire takes a hashing slot, waiting at most Wait. One slot covers a verification and the
// rehash after it.
func (f *Flow) acquire(ctx context.Context) (func(), error) {
	ctx, cancel := context.WithTimeout(ctx, f.cfg.Wait)
	defer cancel()
	select {
	case f.slots <- struct{}{}:
		return func() { <-f.slots }, nil
	case <-ctx.Done():
		return nil, &yodauth.Error{Reason: yodauth.ReasonUnavailable, Detail: "password hashing busy"}
	}
}

func (f *Flow) hash(pw string) (string, error) {
	f.hashes.Add(1)
	return newArgon([]byte(pw), f.cfg.Params, f.cfg.Random)
}

func (f *Flow) argonVerify(h argonHash, pw string) bool {
	f.hashes.Add(1)
	return h.verify([]byte(pw))
}

func digest(v string) string {
	h := sha256.Sum256([]byte(v))
	return hex.EncodeToString(h[:8])
}

func (f *Flow) allow(ctx context.Context, key string, r store.Rule) error {
	ok, retry, err := f.store.Limiter.Allow(ctx, key, r)
	if err != nil {
		return err
	}
	if !ok {
		return yodauth.RateLimited(retry)
	}
	return nil
}

// SignInRequest is a sign-in with an e-mail and password.
type SignInRequest struct {
	Email     string
	Password  string
	IP        string
	UserAgent string
	Transport store.Transport
}

// Result is a completed sign-in.
type Result struct {
	Subject yodauth.Subject
	Issued  session.Issued
}

// SignIn checks the password and issues a session. A wrong password, an unknown address and an
// address without a password all fail with ErrInvalidCredentials after the same Argon2id work.
func (f *Flow) SignIn(ctx context.Context, req SignInRequest) (Result, error) {
	if req.IP == "" {
		return Result{}, yodauth.ErrUnavailable
	}
	email, err := yodauth.NormalizeEmail(req.Email)
	if err != nil {
		return Result{}, err
	}
	if len(req.Password) > MaxBytes*4 {
		// No normalisation shrinks input this far; refuse before spending anything on it.
		return Result{}, yodauth.ErrInvalidCredentials
	}
	if err := f.allow(ctx, "password:ip:"+req.IP, f.cfg.PerIP); err != nil {
		return Result{}, err
	}
	if err := f.allow(ctx, "password:email:"+digest(email), f.cfg.PerEmail); err != nil {
		return Result{}, err
	}
	sub, err := f.store.Identities.ByEmail(ctx, email)
	if err != nil {
		return Result{}, err
	}
	phc := ""
	if sub != nil {
		if phc, err = f.store.Passwords.Get(ctx, sub.ID); err != nil {
			return Result{}, err
		}
	}
	release, err := f.acquire(ctx)
	if err != nil {
		return Result{}, err
	}
	ok, rehash := f.check(ctx, sub, phc, req.Password)
	if ok && rehash {
		f.rehash(ctx, sub.ID, phc, req.Password)
	}
	release()
	if !ok {
		if sub != nil && phc != "" {
			f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventPasswordFailed, At: f.cfg.Now(), Subject: sub.ID, IP: req.IP, Method: yodauth.MethodPassword})
		}
		return Result{}, yodauth.ErrInvalidCredentials
	}
	if sub.Disabled() {
		return Result{}, yodauth.ErrDisabled
	}
	d, err := f.cfg.Admission.MaySignIn(ctx, yodauth.AdmissionRequest{
		Method: yodauth.MethodPassword, Purpose: yodauth.PurposeSignIn, Stage: yodauth.StageRedeem, Email: email, Subject: sub,
	})
	if err != nil {
		return Result{}, err
	}
	if d != yodauth.Allow {
		return Result{}, yodauth.ErrNotAdmitted
	}
	transport := req.Transport
	if transport == "" {
		transport = store.TransportBearer
	}
	is, err := f.sessions.Issue(ctx, session.IssueRequest{Subject: sub.ID, Method: yodauth.MethodPassword, Transport: transport, UserAgent: req.UserAgent, IP: req.IP})
	if err != nil {
		return Result{}, err
	}
	f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSignedIn, At: f.cfg.Now(), Subject: sub.ID, SessionID: is.Row.ID, IP: req.IP, Method: yodauth.MethodPassword})
	return Result{Subject: *sub, Issued: is}, nil
}

// check verifies pw against phc, or against the dummy hash when there is nothing to verify, and
// reports whether the stored hash should be replaced.
func (f *Flow) check(ctx context.Context, sub *yodauth.Subject, phc, raw string) (ok, rehash bool) {
	if sub != nil && strings.HasPrefix(phc, argon2Prefix) {
		h, err := parseArgon(phc, f.cfg.Caps)
		if err == nil {
			pw, err := Normalize(raw)
			if err != nil {
				f.argonVerify(f.dummy, raw)
				return false, false
			}
			return f.argonVerify(h, pw), h.below(f.cfg.Params)
		}
		f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventPasswordFailed, At: f.cfg.Now(), Subject: sub.ID, Err: err})
	} else if sub != nil && len(phc) >= 4 {
		if l, found := f.legacy[phc[:4]]; found {
			ok, err := l.Verify(phc, []byte(raw))
			if err != nil {
				f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventPasswordFailed, At: f.cfg.Now(), Subject: sub.ID, Err: err})
			}
			return ok && err == nil, true
		}
	}
	f.argonVerify(f.dummy, raw)
	return false, false
}

// rehash replaces a weak or legacy hash. Replace writes only if the stored hash is still the one
// just verified, so a password set or reset in between wins. A failure is reported, not returned:
// the sign-in itself succeeded.
func (f *Flow) rehash(ctx context.Context, subjectID, old, raw string) {
	pw, err := Normalize(raw)
	if err != nil {
		return // a legacy password the new policy cannot hold; it stays legacy
	}
	phc, err := f.hash(pw)
	if err == nil {
		var wrote bool
		if wrote, err = f.store.Passwords.Replace(ctx, subjectID, old, phc); err == nil && wrote {
			f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventPasswordRehashed, At: f.cfg.Now(), Subject: subjectID})
		}
	}
	if err != nil {
		f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventPasswordRehashed, At: f.cfg.Now(), Subject: subjectID, Err: err})
	}
}

// Check applies the policy to a new password for the subject with the given e-mail and returns
// the normalised password.
func (f *Flow) Check(ctx context.Context, email, pw string) (string, error) {
	n, err := Normalize(pw)
	if err != nil {
		return "", err
	}
	if utf8.RuneCountInString(n) < f.cfg.MinLength {
		return "", yodauth.ErrPasswordTooShort
	}
	if f.cfg.Blocklist != nil {
		words := []string{email}
		if local, _, ok := strings.Cut(email, "@"); ok {
			words = append(words, local)
		}
		words = append(words, f.cfg.ContextWords...)
		blocked, err := f.cfg.Blocklist.Contains(ctx, n, words)
		if err != nil {
			return "", err
		}
		if blocked {
			return "", yodauth.ErrPasswordBlocked
		}
	}
	return n, nil
}

// Set sets the caller's password. It needs the caller's own session with a recent sign-in, and
// ends the subject's other sessions; the caller's stays.
func (f *Flow) Set(ctx context.Context, caller yodauth.Principal, pw string) error {
	// RequireRecentSignIn also refuses assistants: their AuthenticatedAt is always zero.
	if err := yodauth.RequireRecentSignIn(caller, f.cfg.Now(), f.cfg.StepUp); err != nil {
		return err
	}
	sub, err := f.store.Identities.ByID(ctx, caller.Subject)
	if err != nil {
		return err
	}
	if sub == nil || sub.Disabled() {
		return yodauth.ErrUnauthenticated
	}
	n, err := f.Check(ctx, sub.Email, pw)
	if err != nil {
		return err
	}
	release, err := f.acquire(ctx)
	if err != nil {
		return err
	}
	phc, err := f.hash(n)
	release()
	if err != nil {
		return err
	}
	err = f.store.Tx.InTx(ctx, func(ctx context.Context) error {
		if err := f.store.Passwords.Set(ctx, sub.ID, phc); err != nil {
			return err
		}
		_, err := f.sessions.RevokeAllExcept(ctx, sub.ID, caller.SessionID)
		return err
	})
	if err != nil {
		return err
	}
	f.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventPasswordSet, At: f.cfg.Now(), Subject: sub.ID, SessionID: caller.SessionID})
	return nil
}
