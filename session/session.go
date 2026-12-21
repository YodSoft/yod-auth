// Package session issues and resolves opaque server-side sessions. A session is a stored row; the
// token the client holds is only a pointer to it, so revoking is deleting the row.
package session

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/internal/token"
	"github.com/YodSoft/yod-auth/internal/uuid7"
	"github.com/YodSoft/yod-auth/store"
)

// Lifetime bounds a session: it ends after Idle without use, or Absolute after sign-in.
type Lifetime struct {
	Idle     time.Duration
	Absolute time.Duration
}

// Default lifetimes. A browser session is shorter: the device is more often shared and the token
// rides every request to the host. Products handling sensitive personal data should go lower.
var (
	DefaultCookieLifetime = Lifetime{Idle: 7 * 24 * time.Hour, Absolute: 30 * 24 * time.Hour}
	DefaultBearerLifetime = Lifetime{Idle: 30 * 24 * time.Hour, Absolute: 180 * 24 * time.Hour}
)

// Config tunes sessions. Zero values take the defaults.
type Config struct {
	// Prefix of session tokens, per product, e.g. "exs". Required.
	Prefix string
	// Cookie and Bearer are the lifetimes per transport.
	Cookie, Bearer Lifetime
	// TouchEvery bounds how often LastSeenAt is written, so a busy client does not write per
	// request. Default 1 hour.
	TouchEvery time.Duration
	// MaxPerSubject caps live sessions; issuing past it evicts the least recently used. Default 20.
	MaxPerSubject int

	Now    func() time.Time
	Random io.Reader
	Events yodauth.Events
}

// Manager issues, resolves and revokes sessions.
type Manager struct {
	cfg   Config
	store store.Sessions
}

// New returns a Manager over s.
func New(s store.Sessions, cfg Config) (*Manager, error) {
	if s == nil {
		return nil, errors.New("session: nil store")
	}
	if !token.ValidPrefix(cfg.Prefix) {
		return nil, fmt.Errorf("session: invalid prefix %q", cfg.Prefix)
	}
	if cfg.Cookie == (Lifetime{}) {
		cfg.Cookie = DefaultCookieLifetime
	}
	if cfg.Bearer == (Lifetime{}) {
		cfg.Bearer = DefaultBearerLifetime
	}
	if cfg.TouchEvery == 0 {
		cfg.TouchEvery = time.Hour
	}
	if cfg.MaxPerSubject == 0 {
		cfg.MaxPerSubject = 20
	}
	for _, l := range []Lifetime{cfg.Cookie, cfg.Bearer} {
		if l.Idle <= 0 || l.Absolute < l.Idle {
			return nil, errors.New("session: a lifetime needs 0 < Idle <= Absolute")
		}
		if cfg.TouchEvery >= l.Idle {
			return nil, errors.New("session: TouchEvery must be shorter than every Idle")
		}
	}
	if cfg.TouchEvery < 0 || cfg.MaxPerSubject < 1 {
		return nil, errors.New("session: negative limit")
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
	return &Manager{cfg: cfg, store: s}, nil
}

// Prefix is the token prefix this manager recognises.
func (m *Manager) Prefix() string { return m.cfg.Prefix }

// Owns reports whether tok looks like one of this manager's tokens, without a lookup.
func (m *Manager) Owns(tok string) bool { return token.Has(tok, m.cfg.Prefix) }

func (m *Manager) lifetime(t store.Transport) Lifetime {
	if t == store.TransportCookie {
		return m.cfg.Cookie
	}
	return m.cfg.Bearer
}

// ExpiresAt is when the row ends if it is not used again.
func (m *Manager) ExpiresAt(r store.SessionRow) time.Time {
	l := m.lifetime(r.Transport)
	idle, abs := r.LastSeenAt.Add(l.Idle), r.CreatedAt.Add(l.Absolute)
	if idle.Before(abs) {
		return idle
	}
	return abs
}

func (m *Manager) expired(r store.SessionRow, now time.Time) bool {
	return !now.Before(m.ExpiresAt(r))
}

// Issued is a new session. Token is the secret: hand it to the client and forget it.
type Issued struct {
	Token string
	Row   store.SessionRow
}

// IssueRequest describes a sign-in that earns a session.
type IssueRequest struct {
	Subject   string
	Method    yodauth.Method
	Transport store.Transport
	UserAgent string
	IP        string // for events only
	// Unproven leaves AuthenticatedAt zero, so no step-up check passes on this session until
	// the person signs in again. Used for sessions traded for a legacy provider's token.
	Unproven bool
}

// Issue creates a session.
func (m *Manager) Issue(ctx context.Context, req IssueRequest) (Issued, error) {
	if req.Transport != store.TransportCookie && req.Transport != store.TransportBearer {
		return Issued{}, fmt.Errorf("session: unknown transport %q", req.Transport)
	}
	now := m.cfg.Now()
	tok, hash, err := token.New(m.cfg.Prefix, m.cfg.Random)
	if err != nil {
		return Issued{}, err
	}
	id, err := uuid7.New(now, m.cfg.Random)
	if err != nil {
		return Issued{}, err
	}
	if err := m.evict(ctx, req.Subject); err != nil {
		return Issued{}, err
	}
	row := store.SessionRow{
		ID: id, Hash: hash, SubjectID: req.Subject, Method: req.Method, Transport: req.Transport,
		CreatedAt: now, AuthenticatedAt: now, LastSeenAt: now, UserAgent: truncate(req.UserAgent, 512),
	}
	if req.Unproven {
		row.AuthenticatedAt = time.Time{}
	}
	if err := m.store.Insert(ctx, row); err != nil {
		return Issued{}, fmt.Errorf("session: insert: %w", err)
	}
	m.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSignedIn, At: now, Subject: req.Subject, SessionID: id, Method: req.Method, IP: req.IP})
	return Issued{Token: tok, Row: row}, nil
}

// evict makes room for one more session under the cap, least recently used first. Expired rows go
// regardless of the cap, which keeps the list a subject sees honest.
func (m *Manager) evict(ctx context.Context, subject string) error {
	rows, err := m.store.ListFor(ctx, subject)
	if err != nil {
		return fmt.Errorf("session: list: %w", err)
	}
	now := m.cfg.Now()
	live := rows[:0]
	for _, r := range rows {
		if m.expired(r, now) {
			if err := m.store.Delete(ctx, r.Hash); err != nil {
				return fmt.Errorf("session: delete: %w", err)
			}
			continue
		}
		live = append(live, r)
	}
	slices.SortFunc(live, func(a, b store.SessionRow) int { return a.LastSeenAt.Compare(b.LastSeenAt) })
	for len(live) >= m.cfg.MaxPerSubject {
		victim := live[0]
		live = live[1:]
		if err := m.store.Delete(ctx, victim.Hash); err != nil {
			return fmt.Errorf("session: delete: %w", err)
		}
		m.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSessionEvicted, At: now, Subject: subject, SessionID: victim.ID})
	}
	return nil
}

// Resolved is a session a token stands for.
type Resolved struct {
	Principal yodauth.Principal
	Row       store.SessionRow
	// Touched is true when this call slid the session forward; a cookie should then be re-issued
	// so its Max-Age follows the new expiry.
	Touched bool
}

// Resolve returns the session a token stands for, sliding it forward. Any failure, malformed,
// unknown or expired, is ErrUnauthenticated, so a caller learns nothing about why.
func (m *Manager) Resolve(ctx context.Context, tok string) (Resolved, error) {
	if !m.Owns(tok) {
		return Resolved{}, yodauth.ErrUnauthenticated
	}
	hash := token.Hash(tok)
	row, err := m.store.ByHash(ctx, hash)
	if err != nil {
		return Resolved{}, fmt.Errorf("session: lookup: %w", err)
	}
	if row == nil {
		return Resolved{}, yodauth.ErrUnauthenticated
	}
	now := m.cfg.Now()
	if m.expired(*row, now) {
		if err := m.store.Delete(ctx, hash); err != nil {
			return Resolved{}, fmt.Errorf("session: delete: %w", err)
		}
		return Resolved{}, yodauth.ErrUnauthenticated
	}
	res := Resolved{Row: *row}
	if now.Sub(row.LastSeenAt) >= m.cfg.TouchEvery {
		if err := m.store.Touch(ctx, hash, now); err != nil {
			return Resolved{}, fmt.Errorf("session: touch: %w", err)
		}
		res.Row.LastSeenAt, res.Touched = now, true
	}
	res.Row.Hash = nil
	res.Principal = yodauth.Principal{
		Subject: row.SubjectID, Kind: yodauth.KindSession, Method: row.Method,
		SessionID: row.ID, AuthenticatedAt: row.AuthenticatedAt,
	}
	return res, nil
}

// RevokeToken ends the session tok points at (sign-out). Revoking an unknown token is not an error.
func (m *Manager) RevokeToken(ctx context.Context, tok string) error {
	if !m.Owns(tok) {
		return nil
	}
	hash := token.Hash(tok)
	row, err := m.store.ByHash(ctx, hash)
	if err != nil || row == nil {
		return err
	}
	if err := m.store.Delete(ctx, hash); err != nil {
		return err
	}
	m.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSessionRevoked, At: m.cfg.Now(), Subject: row.SubjectID, SessionID: row.ID})
	return nil
}

// Revoke ends one of the subject's sessions by its public id. ErrNotFound when the subject has no
// such session, which also covers another subject's session id.
func (m *Manager) Revoke(ctx context.Context, subject, sessionID string) error {
	ok, err := m.store.DeleteFor(ctx, subject, sessionID)
	if err != nil {
		return err
	}
	if !ok {
		return yodauth.ErrNotFound
	}
	m.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSessionRevoked, At: m.cfg.Now(), Subject: subject, SessionID: sessionID})
	return nil
}

// RevokeAllExcept ends every session of the subject but exceptID ("" for none). A password
// change keeps the current session this way; for every other remedy use the Server's RevokeAll,
// which also revokes assistant grants.
func (m *Manager) RevokeAllExcept(ctx context.Context, subject, exceptID string) (int, error) {
	return m.store.DeleteAllFor(ctx, subject, exceptID)
}

// List returns the subject's live sessions, most recently used first, without their hashes.
func (m *Manager) List(ctx context.Context, subject string) ([]store.SessionRow, error) {
	rows, err := m.store.ListFor(ctx, subject)
	if err != nil {
		return nil, err
	}
	now := m.cfg.Now()
	live := rows[:0]
	for _, r := range rows {
		if !m.expired(r, now) {
			r.Hash = nil
			live = append(live, r)
		}
	}
	slices.SortFunc(live, func(a, b store.SessionRow) int {
		if c := b.LastSeenAt.Compare(a.LastSeenAt); c != 0 {
			return c
		}
		return strings.Compare(b.ID, a.ID)
	})
	return live, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
