// Package memstore is an in-memory store.Store for tests and examples. It is safe for concurrent
// use and keeps every invariant authtest checks, but it holds nothing across restarts.
package memstore

import (
	"bytes"
	"context"
	"sync"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/store"
)

// New returns a Store whose TTLs and rate windows follow now. Pass nil for the wall clock.
func New(now func() time.Time) store.Store {
	if now == nil {
		now = time.Now
	}
	m := &mem{
		now:       now,
		subjects:  map[string]yodauth.Subject{},
		byEmail:   map[string]string{},
		external:  map[[2]string]string{},
		sessions:  map[string]store.SessionRow{},
		ephemeral: map[string]entry{},
		windows:   map[string]window{},
	}
	return store.Store{
		Identities: (*identities)(m),
		Sessions:   (*sessions)(m),
		Ephemeral:  (*ephemeral)(m),
		Limiter:    (*limiter)(m),
	}
}

type entry struct {
	value   []byte
	expires time.Time
}

type window struct {
	start time.Time
	count int
}

type mem struct {
	mu        sync.Mutex
	now       func() time.Time
	subjects  map[string]yodauth.Subject
	byEmail   map[string]string
	external  map[[2]string]string
	sessions  map[string]store.SessionRow // by string(hash)
	ephemeral map[string]entry
	windows   map[string]window
}

type identities mem

func (m *identities) Create(_ context.Context, n yodauth.NewSubject) (yodauth.Subject, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.subjects[n.ID]; ok {
		return yodauth.Subject{}, store.ErrExists
	}
	if n.Email != "" {
		if _, ok := m.byEmail[n.Email]; ok {
			return yodauth.Subject{}, store.ErrExists
		}
		m.byEmail[n.Email] = n.ID
	}
	s := yodauth.Subject{ID: n.ID, Email: n.Email, EmailVerifiedAt: n.EmailVerifiedAt, CreatedAt: n.CreatedAt}
	m.subjects[n.ID] = s
	return s, nil
}

func (m *identities) get(id string) *yodauth.Subject {
	s, ok := m.subjects[id]
	if !ok {
		return nil
	}
	return &s
}

func (m *identities) ByID(_ context.Context, id string) (*yodauth.Subject, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.get(id), nil
}

func (m *identities) ByEmail(_ context.Context, email string) (*yodauth.Subject, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.byEmail[email]
	if !ok {
		return nil, nil
	}
	return m.get(id), nil
}

func (m *identities) ByExternal(_ context.Context, issuer, sub string) (*yodauth.Subject, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.external[[2]string{issuer, sub}]
	if !ok {
		return nil, nil
	}
	return m.get(id), nil
}

func (m *identities) LinkExternal(_ context.Context, subjectID, issuer, sub string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.subjects[subjectID]; !ok {
		return store.ErrNotFound
	}
	k := [2]string{issuer, sub}
	if _, ok := m.external[k]; ok {
		return store.ErrExists
	}
	m.external[k] = subjectID
	return nil
}

func (m *identities) SetEmail(_ context.Context, subjectID, email string, verifiedAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.subjects[subjectID]
	if !ok {
		return store.ErrNotFound
	}
	if owner, ok := m.byEmail[email]; ok && owner != subjectID {
		return store.ErrExists
	}
	if s.Email != "" {
		delete(m.byEmail, s.Email)
	}
	if email != "" {
		m.byEmail[email] = subjectID
	}
	s.Email, s.EmailVerifiedAt = email, verifiedAt
	m.subjects[subjectID] = s
	return nil
}

func (m *identities) update(id string, f func(*yodauth.Subject)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.subjects[id]
	if !ok {
		return store.ErrNotFound
	}
	f(&s)
	m.subjects[id] = s
	return nil
}

func (m *identities) SetEmailVerified(_ context.Context, id string, at time.Time) error {
	return m.update(id, func(s *yodauth.Subject) { s.EmailVerifiedAt = at })
}

func (m *identities) Disable(_ context.Context, id string, at time.Time) error {
	return m.update(id, func(s *yodauth.Subject) { s.DisabledAt = at })
}

type sessions mem

func (m *sessions) Insert(_ context.Context, r store.SessionRow) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sessions[string(r.Hash)]; ok {
		return store.ErrExists
	}
	for _, o := range m.sessions {
		if o.ID == r.ID {
			return store.ErrExists
		}
	}
	r.Hash = bytes.Clone(r.Hash)
	m.sessions[string(r.Hash)] = r
	return nil
}

func (m *sessions) ByHash(_ context.Context, h []byte) (*store.SessionRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.sessions[string(h)]
	if !ok {
		return nil, nil
	}
	r.Hash = bytes.Clone(r.Hash)
	return &r, nil
}

func (m *sessions) Touch(_ context.Context, h []byte, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.sessions[string(h)]; ok {
		r.LastSeenAt = at
		m.sessions[string(h)] = r
	}
	return nil
}

func (m *sessions) Delete(_ context.Context, h []byte) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.sessions[string(h)]
	delete(m.sessions, string(h))
	return ok, nil
}

func (m *sessions) DeleteAllFor(_ context.Context, subjectID string, except []byte) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for k, r := range m.sessions {
		if r.SubjectID == subjectID && (except == nil || !bytes.Equal(r.Hash, except)) {
			delete(m.sessions, k)
			n++
		}
	}
	return n, nil
}

func (m *sessions) ListFor(_ context.Context, subjectID string) ([]store.SessionRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []store.SessionRow
	for _, r := range m.sessions {
		if r.SubjectID == subjectID {
			r.Hash = bytes.Clone(r.Hash)
			out = append(out, r)
		}
	}
	return out, nil
}

type ephemeral mem

// live returns the entry for key if it has not expired, dropping it if it has.
func (m *ephemeral) live(key string) (entry, bool) {
	e, ok := m.ephemeral[key]
	if ok && !m.now().Before(e.expires) {
		delete(m.ephemeral, key)
		return entry{}, false
	}
	return e, ok
}

func (m *ephemeral) Set(_ context.Context, key string, v []byte, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ephemeral[key] = entry{bytes.Clone(v), m.now().Add(ttl)}
	return nil
}

func (m *ephemeral) SetNX(_ context.Context, key string, v []byte, ttl time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.live(key); ok {
		return false, nil
	}
	m.ephemeral[key] = entry{bytes.Clone(v), m.now().Add(ttl)}
	return true, nil
}

func (m *ephemeral) Get(_ context.Context, key string) ([]byte, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.live(key)
	return bytes.Clone(e.value), ok, nil
}

func (m *ephemeral) Take(_ context.Context, key string) ([]byte, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.live(key)
	delete(m.ephemeral, key)
	return e.value, ok, nil
}

type limiter mem

// Allow is a fixed window. Coarser than a sliding log, but a burst at a window edge costs at most
// twice the limit, which is acceptable for the endpoints it guards.
func (m *limiter) Allow(_ context.Context, key string, r store.Rule) (bool, time.Duration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	w := m.windows[key]
	if w.start.IsZero() || !now.Before(w.start.Add(r.Window)) {
		w = window{start: now}
	}
	if w.count >= r.Limit {
		m.windows[key] = w
		return false, w.start.Add(r.Window).Sub(now), nil
	}
	w.count++
	m.windows[key] = w
	return true, 0, nil
}
