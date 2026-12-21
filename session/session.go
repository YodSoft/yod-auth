// Package session issues and resolves opaque server-side sessions. A session is a stored row; the
// token the client holds is only a pointer to it, so revoking is deleting the row.
package session

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/internal/token"
	"github.com/YodSoft/yod-auth/internal/uuid7"
	"github.com/YodSoft/yod-auth/store"
)

// Config tunes sessions. Zero values take the defaults.
type Config struct {
	// Prefix of session tokens, per product, e.g. "exs". Required.
	Prefix string
	// IdleTimeout ends a session unused for this long. Default 30 days.
	IdleTimeout time.Duration
	// AbsoluteTimeout ends a session this long after sign-in, used or not. Default 180 days.
	AbsoluteTimeout time.Duration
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
	if cfg.IdleTimeout == 0 {
		cfg.IdleTimeout = 30 * 24 * time.Hour
	}
	if cfg.AbsoluteTimeout == 0 {
		cfg.AbsoluteTimeout = 180 * 24 * time.Hour
	}
	if cfg.TouchEvery == 0 {
		cfg.TouchEvery = time.Hour
	}
	if cfg.MaxPerSubject == 0 {
		cfg.MaxPerSubject = 20
	}
	if cfg.IdleTimeout < 0 || cfg.AbsoluteTimeout < 0 || cfg.TouchEvery < 0 || cfg.MaxPerSubject < 1 {
		return nil, errors.New("session: negative limit")
	}
	if cfg.TouchEvery >= cfg.IdleTimeout {
		return nil, errors.New("session: TouchEvery must be shorter than IdleTimeout")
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

// AbsoluteTimeout is the longest a session can live; cookies carrying one need not outlive it.
func (m *Manager) AbsoluteTimeout() time.Duration { return m.cfg.AbsoluteTimeout }

// Owns reports whether tok looks like one of this manager's tokens, without a lookup.
func (m *Manager) Owns(tok string) bool { return token.Has(tok, m.cfg.Prefix) }

// Issued is a new session. Token is the secret: hand it to the client and forget it.
type Issued struct {
	Token string
	Row   store.SessionRow
}

// IssueRequest describes a sign-in that earns a session.
type IssueRequest struct {
	Subject   string
	Method    yodauth.Method
	UserAgent string
	IP        string // for events only
}

// Issue creates a session.
func (m *Manager) Issue(ctx context.Context, req IssueRequest) (Issued, error) {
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
		ID: id, Hash: hash, SubjectID: req.Subject, Method: req.Method,
		CreatedAt: now, AuthenticatedAt: now, LastSeenAt: now, UserAgent: truncate(req.UserAgent, 512),
	}
	if err := m.store.Insert(ctx, row); err != nil {
		return Issued{}, fmt.Errorf("session: insert: %w", err)
	}
	m.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSignedIn, At: now, Subject: req.Subject, SessionID: id, Method: req.Method, IP: req.IP})
	return Issued{Token: tok, Row: row}, nil
}

// evict makes room for one more session under the cap, oldest LastSeenAt first. Expired rows go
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
			if _, err := m.store.Delete(ctx, r.Hash); err != nil {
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
		if _, err := m.store.Delete(ctx, victim.Hash); err != nil {
			return fmt.Errorf("session: delete: %w", err)
		}
		m.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSessionEvicted, At: now, Subject: subject, SessionID: victim.ID})
	}
	return nil
}

func (m *Manager) expired(r store.SessionRow, now time.Time) bool {
	return !now.Before(r.LastSeenAt.Add(m.cfg.IdleTimeout)) || !now.Before(r.CreatedAt.Add(m.cfg.AbsoluteTimeout))
}

// Resolve returns the principal a token stands for, sliding the session forward. Any failure,
// malformed, unknown or expired, is ErrUnauthenticated, so a caller learns nothing about why.
func (m *Manager) Resolve(ctx context.Context, tok string) (yodauth.Principal, error) {
	if !m.Owns(tok) {
		return yodauth.Principal{}, yodauth.ErrUnauthenticated
	}
	hash := token.Hash(tok)
	row, err := m.store.ByHash(ctx, hash)
	if err != nil {
		return yodauth.Principal{}, fmt.Errorf("session: lookup: %w", err)
	}
	if row == nil {
		return yodauth.Principal{}, yodauth.ErrUnauthenticated
	}
	now := m.cfg.Now()
	if m.expired(*row, now) {
		if _, err := m.store.Delete(ctx, hash); err != nil {
			return yodauth.Principal{}, fmt.Errorf("session: delete: %w", err)
		}
		return yodauth.Principal{}, yodauth.ErrUnauthenticated
	}
	if now.Sub(row.LastSeenAt) >= m.cfg.TouchEvery {
		if err := m.store.Touch(ctx, hash, now); err != nil {
			return yodauth.Principal{}, fmt.Errorf("session: touch: %w", err)
		}
	}
	return principal(*row), nil
}

func principal(r store.SessionRow) yodauth.Principal {
	return yodauth.Principal{
		Subject: r.SubjectID, SessionID: r.ID, Method: r.Method,
		AuthenticatedAt: r.AuthenticatedAt, Kind: yodauth.KindSession,
	}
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
	if _, err := m.store.Delete(ctx, hash); err != nil {
		return err
	}
	m.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSessionRevoked, At: m.cfg.Now(), Subject: row.SubjectID, SessionID: row.ID})
	return nil
}

// Revoke ends one of the subject's sessions by its public id. ErrNotFound when the subject has no
// such session, which also covers another subject's session id.
func (m *Manager) Revoke(ctx context.Context, subject, sessionID string) error {
	rows, err := m.store.ListFor(ctx, subject)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if r.ID == sessionID {
			if _, err := m.store.Delete(ctx, r.Hash); err != nil {
				return err
			}
			m.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSessionRevoked, At: m.cfg.Now(), Subject: subject, SessionID: r.ID})
			return nil
		}
	}
	return yodauth.ErrNotFound
}

// RevokeAll ends every session of the subject except exceptID ("" for none): sign out
// everywhere, a password change, a disabled subject. An exceptID that is not the subject's keeps
// nothing, which is safer than guessing which session the caller meant.
func (m *Manager) RevokeAll(ctx context.Context, subject, exceptID string) (int, error) {
	var except []byte
	if exceptID != "" {
		rows, err := m.store.ListFor(ctx, subject)
		if err != nil {
			return 0, err
		}
		for _, r := range rows {
			if r.ID == exceptID {
				except = r.Hash
			}
		}
	}
	n, err := m.store.DeleteAllFor(ctx, subject, except)
	if err != nil {
		return 0, err
	}
	m.cfg.Events.Emit(ctx, yodauth.Event{Type: yodauth.EventSessionsRevoked, At: m.cfg.Now(), Subject: subject})
	return n, nil
}

// List returns the subject's live sessions, most recently used first.
func (m *Manager) List(ctx context.Context, subject string) ([]store.SessionRow, error) {
	rows, err := m.store.ListFor(ctx, subject)
	if err != nil {
		return nil, err
	}
	now := m.cfg.Now()
	live := rows[:0]
	for _, r := range rows {
		if !m.expired(r, now) {
			r.Hash = nil // callers have no use for it; keep it from leaking into responses
			live = append(live, r)
		}
	}
	slices.SortFunc(live, func(a, b store.SessionRow) int {
		if c := b.LastSeenAt.Compare(a.LastSeenAt); c != 0 {
			return c
		}
		return bytes.Compare([]byte(b.ID), []byte(a.ID))
	})
	return live, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
