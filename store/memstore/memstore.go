// Package memstore is an in-memory store.Store for tests and examples. It is safe for concurrent
// use and passes authtest, but one mutex passes every race test, so it proves little about
// concurrency; and it holds nothing across restarts.
package memstore

import (
	"bytes"
	"context"
	"encoding/binary"
	"maps"
	"slices"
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
		passwords: map[string]string{},
		ephemeral: map[string]entry{},
		windows:   map[string]window{},
		grants:    map[string]store.GrantRow{},
		otokens:   map[string]otoken{},
		xtokens:   map[[2]string][]byte{},
	}
	return store.Store{
		Tx:         (*txs)(m),
		Identities: (*identities)(m),
		Sessions:   (*sessions)(m),
		Passwords:  (*passwords)(m),
		Ephemeral:  (*ephemeral)(m),
		Limiter:    (*limiter)(m),

		OAuthGrants:    (*grants)(m),
		ExternalTokens: (*xtokens)(m),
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
	txMu      sync.Mutex // one transaction at a time, as a serializable database would appear
	now       func() time.Time
	subjects  map[string]yodauth.Subject
	byEmail   map[string]string
	external  map[[2]string]string
	sessions  map[string]store.SessionRow // by string(hash)
	passwords map[string]string
	ephemeral map[string]entry
	windows   map[string]window
	grants    map[string]store.GrantRow
	otokens   map[string]otoken // by string(hash)
	xtokens   map[[2]string][]byte
}

// otoken is an OAuth token row: access or refresh.
type otoken struct {
	row     store.TokenRow
	refresh bool
	usedAt  time.Time
	sealed  []byte
}

// A transaction is an undo log: every write made with its ctx records how to reverse itself, and
// a failed transaction replays the log backwards. Ephemeral and Limiter stay outside
// transactions, as Redis would.
type txLog struct{ undo []func() }

type txKey struct{}

type txs mem

func (m *txs) InTx(ctx context.Context, fn func(context.Context) error) error {
	if _, nested := ctx.Value(txKey{}).(*txLog); nested {
		return fn(ctx)
	}
	m.txMu.Lock()
	defer m.txMu.Unlock()
	log := &txLog{}
	err := fn(context.WithValue(ctx, txKey{}, log))
	if err != nil {
		(*mem)(m).mu.Lock()
		for i := len(log.undo) - 1; i >= 0; i-- {
			log.undo[i]()
		}
		(*mem)(m).mu.Unlock()
	}
	return err
}

// snapshot records how to restore the identity tables to their state now. Called with mu held.
func (m *mem) snapshot(ctx context.Context) {
	log, ok := ctx.Value(txKey{}).(*txLog)
	if !ok {
		return
	}
	subjects, byEmail, external := maps.Clone(m.subjects), maps.Clone(m.byEmail), maps.Clone(m.external)
	sessions, passwords := maps.Clone(m.sessions), maps.Clone(m.passwords)
	grants, otokens, xtokens := maps.Clone(m.grants), maps.Clone(m.otokens), maps.Clone(m.xtokens)
	log.undo = append(log.undo, func() {
		m.subjects, m.byEmail, m.external, m.sessions, m.passwords = subjects, byEmail, external, sessions, passwords
		m.grants, m.otokens, m.xtokens = grants, otokens, xtokens
	})
}

type identities mem

func (m *identities) lock(ctx context.Context) func() {
	m.mu.Lock()
	(*mem)(m).snapshot(ctx)
	return m.mu.Unlock
}

func (m *identities) Create(ctx context.Context, n yodauth.NewSubject) (yodauth.Subject, error) {
	defer m.lock(ctx)()
	if _, ok := m.subjects[n.ID]; ok || n.ID == "" {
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
	return m.get(m.byEmail[email]), nil
}

func (m *identities) ByExternal(_ context.Context, issuer, sub string) (*yodauth.Subject, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.get(m.external[[2]string{issuer, sub}]), nil
}

func (m *identities) LinkExternal(ctx context.Context, subjectID, issuer, sub string) error {
	defer m.lock(ctx)()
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

func (m *identities) UnlinkAllExternal(ctx context.Context, subjectID string) error {
	defer m.lock(ctx)()
	for k, id := range m.external {
		if id == subjectID {
			delete(m.external, k)
		}
	}
	return nil
}

func (m *identities) SetEmail(ctx context.Context, subjectID, email string, verifiedAt time.Time) error {
	defer m.lock(ctx)()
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

func (m *identities) update(ctx context.Context, id string, f func(*yodauth.Subject)) error {
	defer m.lock(ctx)()
	s, ok := m.subjects[id]
	if !ok {
		return store.ErrNotFound
	}
	f(&s)
	m.subjects[id] = s
	return nil
}

func (m *identities) SetEmailVerified(ctx context.Context, id string, at time.Time) error {
	return m.update(ctx, id, func(s *yodauth.Subject) { s.EmailVerifiedAt = at })
}

func (m *identities) Disable(ctx context.Context, id string, at time.Time) error {
	return m.update(ctx, id, func(s *yodauth.Subject) { s.DisabledAt = at })
}

func (m *identities) Delete(ctx context.Context, id string) error {
	defer m.lock(ctx)()
	s, ok := m.subjects[id]
	if !ok {
		return nil
	}
	delete(m.subjects, id)
	if s.Email != "" {
		delete(m.byEmail, s.Email)
	}
	for k, owner := range m.external {
		if owner == id {
			delete(m.external, k)
		}
	}
	for k, r := range m.sessions {
		if r.SubjectID == id {
			delete(m.sessions, k)
		}
	}
	delete(m.passwords, id)
	for gid, g := range m.grants {
		if g.SubjectID == id {
			delete(m.grants, gid)
		}
	}
	for k, t := range m.otokens {
		if _, ok := m.grants[t.row.GrantID]; !ok {
			delete(m.otokens, k)
		}
	}
	for k := range m.xtokens {
		if k[0] == id {
			delete(m.xtokens, k)
		}
	}
	return nil
}

type sessions mem

func (m *sessions) lock(ctx context.Context) func() {
	m.mu.Lock()
	(*mem)(m).snapshot(ctx)
	return m.mu.Unlock
}

func (m *sessions) Insert(ctx context.Context, r store.SessionRow) error {
	defer m.lock(ctx)()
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

func (m *sessions) Touch(ctx context.Context, h []byte, at time.Time) error {
	defer m.lock(ctx)()
	if r, ok := m.sessions[string(h)]; ok {
		r.LastSeenAt = at
		m.sessions[string(h)] = r
	}
	return nil
}

func (m *sessions) Delete(ctx context.Context, h []byte) error {
	defer m.lock(ctx)()
	delete(m.sessions, string(h))
	return nil
}

func (m *sessions) DeleteFor(ctx context.Context, subjectID, sessionID string) (bool, error) {
	defer m.lock(ctx)()
	for k, r := range m.sessions {
		if r.ID == sessionID && r.SubjectID == subjectID {
			delete(m.sessions, k)
			return true, nil
		}
	}
	return false, nil
}

func (m *sessions) DeleteAllFor(ctx context.Context, subjectID, except string) (int, error) {
	defer m.lock(ctx)()
	n := 0
	for k, r := range m.sessions {
		if r.SubjectID == subjectID && (except == "" || r.ID != except) {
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

type passwords mem

func (m *passwords) lock(ctx context.Context) func() {
	m.mu.Lock()
	(*mem)(m).snapshot(ctx)
	return m.mu.Unlock
}

func (m *passwords) Get(_ context.Context, id string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.passwords[id], nil
}

func (m *passwords) Set(ctx context.Context, id, phc string) error {
	defer m.lock(ctx)()
	m.passwords[id] = phc
	return nil
}

func (m *passwords) Replace(ctx context.Context, id, old, phc string) (bool, error) {
	defer m.lock(ctx)()
	if m.passwords[id] != old || old == "" {
		return false, nil
	}
	m.passwords[id] = phc
	return true, nil
}

func (m *passwords) Delete(ctx context.Context, id string) error {
	defer m.lock(ctx)()
	delete(m.passwords, id)
	return nil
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

func (m *ephemeral) Incr(_ context.Context, key string, ttl time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.live(key)
	if !ok || len(e.value) != 8 {
		e = entry{make([]byte, 8), m.now().Add(ttl)}
	}
	n := int64(binary.BigEndian.Uint64(e.value)) + 1
	binary.BigEndian.PutUint64(e.value, uint64(n))
	m.ephemeral[key] = e
	return n, nil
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

type grants mem

func (m *grants) lock(ctx context.Context) func() {
	m.mu.Lock()
	(*mem)(m).snapshot(ctx)
	return m.mu.Unlock
}

func cloneGrant(g store.GrantRow) *store.GrantRow {
	g.Scopes = slices.Clone(g.Scopes)
	return &g
}

func cloneToken(t store.TokenRow) store.TokenRow {
	t.Hash = bytes.Clone(t.Hash)
	return t
}

func (m *grants) Create(ctx context.Context, g store.GrantRow, access, refresh store.TokenRow) error {
	defer m.lock(ctx)()
	if _, ok := m.subjects[g.SubjectID]; !ok {
		return store.ErrNotFound
	}
	_, a := m.otokens[string(access.Hash)]
	_, r := m.otokens[string(refresh.Hash)]
	if _, ok := m.grants[g.ID]; ok || g.ID == "" || a || r || bytes.Equal(access.Hash, refresh.Hash) {
		return store.ErrExists
	}
	m.grants[g.ID] = *cloneGrant(g)
	m.otokens[string(access.Hash)] = otoken{row: cloneToken(access)}
	m.otokens[string(refresh.Hash)] = otoken{row: cloneToken(refresh), refresh: true}
	return nil
}

func (m *grants) ByAccessHash(_ context.Context, h []byte) (*store.TokenRow, *store.GrantRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.otokens[string(h)]
	if !ok || t.refresh || !m.now().Before(t.row.ExpiresAt) {
		return nil, nil, nil
	}
	g, ok := m.grants[t.row.GrantID]
	if !ok {
		return nil, nil, nil
	}
	row := cloneToken(t.row)
	return &row, cloneGrant(g), nil
}

func (m *grants) Rotate(ctx context.Context, old []byte, next store.RotationRow) (store.RotateResult, error) {
	defer m.lock(ctx)()
	t, ok := m.otokens[string(old)]
	if !ok || !t.refresh || !m.now().Before(t.row.ExpiresAt) {
		return store.RotateResult{Outcome: store.RotateNotFound}, nil
	}
	g, ok := m.grants[t.row.GrantID]
	if !ok || g.Revoked() {
		return store.RotateResult{Outcome: store.RotateNotFound}, nil
	}
	res := store.RotateResult{Grant: *cloneGrant(g)}
	switch {
	case g.ClientID != next.ClientID || g.Resource != next.Resource:
		res.Outcome = store.RotateMismatch
	case !t.usedAt.IsZero():
		res.Outcome, res.UsedAt, res.Sealed = store.RotateReused, t.usedAt, bytes.Clone(t.sealed)
	default:
		if _, ok := m.otokens[string(next.Access.Hash)]; ok {
			return store.RotateResult{}, store.ErrExists
		}
		if _, ok := m.otokens[string(next.Refresh.Hash)]; ok {
			return store.RotateResult{}, store.ErrExists
		}
		next.Access.GrantID, next.Refresh.GrantID = g.ID, g.ID
		t.usedAt, t.sealed = next.At, bytes.Clone(next.Sealed)
		m.otokens[string(old)] = t
		m.otokens[string(next.Access.Hash)] = otoken{row: cloneToken(next.Access)}
		m.otokens[string(next.Refresh.Hash)] = otoken{row: cloneToken(next.Refresh), refresh: true}
		g.LastUsedAt = next.At
		m.grants[g.ID] = g
		res.Outcome, res.Grant.LastUsedAt = store.RotateRotated, next.At
	}
	return res, nil
}

func (m *grants) Revoke(ctx context.Context, subjectID, grantID, reason string, at time.Time) (bool, error) {
	defer m.lock(ctx)()
	g, ok := m.grants[grantID]
	if !ok || g.SubjectID != subjectID || g.Revoked() {
		return false, nil
	}
	g.RevokedAt, g.RevokedReason = at, reason
	m.grants[grantID] = g
	return true, nil
}

func (m *grants) RevokeAllFor(ctx context.Context, subjectID, reason string, at time.Time) (int, error) {
	defer m.lock(ctx)()
	n := 0
	for id, g := range m.grants {
		if g.SubjectID == subjectID && !g.Revoked() {
			g.RevokedAt, g.RevokedReason = at, reason
			m.grants[id] = g
			n++
		}
	}
	return n, nil
}

func (m *grants) ListFor(_ context.Context, subjectID string) ([]store.GrantRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []store.GrantRow
	for _, g := range m.grants {
		if g.SubjectID == subjectID && !g.Revoked() {
			out = append(out, *cloneGrant(g))
		}
	}
	return out, nil
}

type xtokens mem

func (m *xtokens) Put(ctx context.Context, subjectID, issuer string, sealed []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	(*mem)(m).snapshot(ctx)
	if _, ok := m.subjects[subjectID]; !ok {
		return store.ErrNotFound
	}
	m.xtokens[[2]string{subjectID, issuer}] = bytes.Clone(sealed)
	return nil
}

func (m *xtokens) Get(_ context.Context, subjectID, issuer string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return bytes.Clone(m.xtokens[[2]string{subjectID, issuer}]), nil
}

func (m *xtokens) Delete(ctx context.Context, subjectID, issuer string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	(*mem)(m).snapshot(ctx)
	delete(m.xtokens, [2]string{subjectID, issuer})
	return nil
}
