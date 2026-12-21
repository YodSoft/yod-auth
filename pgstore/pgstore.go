// Package pgstore is a reference store.Store on PostgreSQL, with pgx and plain SQL migrations,
// for products without an ORM of their own. It is its own module, so products that bring their
// own Store never download pgx. It passes the authtest suite against a real PostgreSQL.
//
// Expiry is checked in every statement against the store's clock, never left to a sweeper; Sweep
// only reclaims space and the product schedules it.
package pgstore

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/store"
)

// DB is what the store needs from a connection pool; *pgxpool.Pool satisfies it.
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Option tunes the store.
type Option func(*pg)

// WithClock makes TTLs and rate windows follow now instead of the wall clock. authtest uses it.
func WithClock(now func() time.Time) Option { return func(p *pg) { p.now = now } }

// New returns a Store on db. Run Migrate (or apply Migrations with your own tool) first.
func New(db DB, opts ...Option) store.Store {
	p := &pg{db: db, now: time.Now}
	for _, o := range opts {
		o(p)
	}
	return store.Store{
		Tx:         (*txs)(p),
		Identities: (*identities)(p),
		Sessions:   (*sessions)(p),
		Passwords:  (*passwords)(p),
		Ephemeral:  (*ephemeral)(p),
		Limiter:    (*limiter)(p),

		OAuthGrants:    (*grants)(p),
		ExternalTokens: (*xtokens)(p),
	}
}

// Sweep deletes up to batch expired rows of each kind (ephemeral state, finished rate windows,
// expired OAuth tokens), and reports how many it deleted. Schedule it; correctness does not
// depend on it.
func Sweep(ctx context.Context, db DB, batch int) (int64, error) {
	now := time.Now()
	var total int64
	for _, sql := range []string{
		`DELETE FROM yodauth_ephemeral WHERE key IN (SELECT key FROM yodauth_ephemeral WHERE expires_at <= $1 LIMIT $2)`,
		`DELETE FROM yodauth_limits WHERE key IN (SELECT key FROM yodauth_limits WHERE window_end <= $1 LIMIT $2)`,
		`DELETE FROM yodauth_oauth_tokens WHERE hash IN (SELECT hash FROM yodauth_oauth_tokens WHERE expires_at <= $1 LIMIT $2)`,
	} {
		tag, err := db.Exec(ctx, sql, now, batch)
		if err != nil {
			return total, err
		}
		total += tag.RowsAffected()
	}
	return total, nil
}

type pg struct {
	db  DB
	now func() time.Time
}

type txKey struct{}

// q returns the transaction in ctx, if any, so every call made inside InTx joins it.
func (p *pg) q(ctx context.Context) querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return p.db
}

type txs pg

func (p *txs) InTx(ctx context.Context, fn func(context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}
	tx, err := p.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func pgCode(err error) string {
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		return pe.Code
	}
	return ""
}

func mapErr(err error) error {
	switch pgCode(err) {
	case "23505": // unique_violation
		return store.ErrExists
	case "23503": // foreign_key_violation
		return store.ErrNotFound
	}
	return err
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func nullTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func timeOf(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}

type identities pg

const subjectCols = `id, coalesce(email, ''), email_verified_at, created_at, disabled_at`

func scanSubject(row pgx.Row) (*yodauth.Subject, error) {
	var s yodauth.Subject
	var verified, disabled *time.Time
	if err := row.Scan(&s.ID, &s.Email, &verified, &s.CreatedAt, &disabled); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	s.EmailVerifiedAt, s.DisabledAt = timeOf(verified), timeOf(disabled)
	return &s, nil
}

func (p *identities) Create(ctx context.Context, n yodauth.NewSubject) (yodauth.Subject, error) {
	if n.ID == "" {
		return yodauth.Subject{}, store.ErrExists
	}
	s, err := scanSubject((*pg)(p).q(ctx).QueryRow(ctx,
		`INSERT INTO yodauth_subjects (id, email, email_verified_at, created_at) VALUES ($1, $2, $3, $4) RETURNING `+subjectCols,
		n.ID, nullable(n.Email), nullTime(n.EmailVerifiedAt), n.CreatedAt))
	if err != nil {
		return yodauth.Subject{}, mapErr(err)
	}
	return *s, nil
}

func (p *identities) ByID(ctx context.Context, id string) (*yodauth.Subject, error) {
	return scanSubject((*pg)(p).q(ctx).QueryRow(ctx, `SELECT `+subjectCols+` FROM yodauth_subjects WHERE id = $1`, id))
}

func (p *identities) ByEmail(ctx context.Context, email string) (*yodauth.Subject, error) {
	return scanSubject((*pg)(p).q(ctx).QueryRow(ctx, `SELECT `+subjectCols+` FROM yodauth_subjects WHERE email = $1`, email))
}

func (p *identities) ByExternal(ctx context.Context, issuer, sub string) (*yodauth.Subject, error) {
	return scanSubject((*pg)(p).q(ctx).QueryRow(ctx,
		`SELECT s.id, coalesce(s.email, ''), s.email_verified_at, s.created_at, s.disabled_at
		   FROM yodauth_external e JOIN yodauth_subjects s ON s.id = e.subject_id
		  WHERE e.issuer = $1 AND e.sub = $2`, issuer, sub))
}

func (p *identities) LinkExternal(ctx context.Context, subjectID, issuer, sub string) error {
	_, err := (*pg)(p).q(ctx).Exec(ctx, `INSERT INTO yodauth_external (issuer, sub, subject_id) VALUES ($1, $2, $3)`, issuer, sub, subjectID)
	return mapErr(err)
}

func (p *identities) UnlinkAllExternal(ctx context.Context, subjectID string) error {
	_, err := (*pg)(p).q(ctx).Exec(ctx, `DELETE FROM yodauth_external WHERE subject_id = $1`, subjectID)
	return err
}

func affected(tag pgconn.CommandTag, err error) error {
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return nil
}

func (p *identities) SetEmail(ctx context.Context, subjectID, email string, verifiedAt time.Time) error {
	return affected((*pg)(p).q(ctx).Exec(ctx, `UPDATE yodauth_subjects SET email = $2, email_verified_at = $3 WHERE id = $1`,
		subjectID, nullable(email), nullTime(verifiedAt)))
}

func (p *identities) SetEmailVerified(ctx context.Context, subjectID string, at time.Time) error {
	return affected((*pg)(p).q(ctx).Exec(ctx, `UPDATE yodauth_subjects SET email_verified_at = $2 WHERE id = $1`, subjectID, at))
}

func (p *identities) Disable(ctx context.Context, subjectID string, at time.Time) error {
	return affected((*pg)(p).q(ctx).Exec(ctx, `UPDATE yodauth_subjects SET disabled_at = $2 WHERE id = $1`, subjectID, at))
}

func (p *identities) Delete(ctx context.Context, subjectID string) error {
	return (*txs)(p).InTx(ctx, func(ctx context.Context) error {
		q := (*pg)(p).q(ctx)
		for _, sql := range []string{
			`DELETE FROM yodauth_sessions WHERE subject_id = $1`,
			`DELETE FROM yodauth_passwords WHERE subject_id = $1`,
			`DELETE FROM yodauth_subjects WHERE id = $1`, // external links cascade
		} {
			if _, err := q.Exec(ctx, sql, subjectID); err != nil {
				return err
			}
		}
		return nil
	})
}

type sessions pg

const sessionCols = `hash, id, subject_id, method, transport, created_at, authenticated_at, last_seen_at, user_agent`

func scanSession(row pgx.Row) (*store.SessionRow, error) {
	var r store.SessionRow
	var method, transport string
	var auth *time.Time
	if err := row.Scan(&r.Hash, &r.ID, &r.SubjectID, &method, &transport, &r.CreatedAt, &auth, &r.LastSeenAt, &r.UserAgent); err != nil {
		return nil, err
	}
	r.Method, r.Transport, r.AuthenticatedAt = yodauth.Method(method), store.Transport(transport), timeOf(auth)
	return &r, nil
}

func (p *sessions) Insert(ctx context.Context, r store.SessionRow) error {
	_, err := (*pg)(p).q(ctx).Exec(ctx,
		`INSERT INTO yodauth_sessions (`+sessionCols+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		r.Hash, r.ID, r.SubjectID, string(r.Method), string(r.Transport), r.CreatedAt, nullTime(r.AuthenticatedAt), r.LastSeenAt, r.UserAgent)
	return mapErr(err)
}

func (p *sessions) ByHash(ctx context.Context, hash []byte) (*store.SessionRow, error) {
	r, err := scanSession((*pg)(p).q(ctx).QueryRow(ctx, `SELECT `+sessionCols+` FROM yodauth_sessions WHERE hash = $1`, hash))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return r, err
}

func (p *sessions) Touch(ctx context.Context, hash []byte, at time.Time) error {
	_, err := (*pg)(p).q(ctx).Exec(ctx, `UPDATE yodauth_sessions SET last_seen_at = $2 WHERE hash = $1`, hash, at)
	return err
}

func (p *sessions) Delete(ctx context.Context, hash []byte) error {
	_, err := (*pg)(p).q(ctx).Exec(ctx, `DELETE FROM yodauth_sessions WHERE hash = $1`, hash)
	return err
}

func (p *sessions) DeleteFor(ctx context.Context, subjectID, sessionID string) (bool, error) {
	tag, err := (*pg)(p).q(ctx).Exec(ctx, `DELETE FROM yodauth_sessions WHERE subject_id = $1 AND id = $2`, subjectID, sessionID)
	return err == nil && tag.RowsAffected() > 0, err
}

func (p *sessions) DeleteAllFor(ctx context.Context, subjectID, except string) (int, error) {
	tag, err := (*pg)(p).q(ctx).Exec(ctx, `DELETE FROM yodauth_sessions WHERE subject_id = $1 AND ($2 = '' OR id <> $2)`, subjectID, except)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

func (p *sessions) ListFor(ctx context.Context, subjectID string) ([]store.SessionRow, error) {
	rows, err := (*pg)(p).q(ctx).Query(ctx, `SELECT `+sessionCols+` FROM yodauth_sessions WHERE subject_id = $1`, subjectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.SessionRow
	for rows.Next() {
		r, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

type passwords pg

func (p *passwords) Get(ctx context.Context, subjectID string) (string, error) {
	var phc string
	err := (*pg)(p).q(ctx).QueryRow(ctx, `SELECT phc FROM yodauth_passwords WHERE subject_id = $1`, subjectID).Scan(&phc)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return phc, err
}

func (p *passwords) Set(ctx context.Context, subjectID, phc string) error {
	_, err := (*pg)(p).q(ctx).Exec(ctx,
		`INSERT INTO yodauth_passwords (subject_id, phc) VALUES ($1, $2) ON CONFLICT (subject_id) DO UPDATE SET phc = EXCLUDED.phc`,
		subjectID, phc)
	return err
}

func (p *passwords) Replace(ctx context.Context, subjectID, oldPHC, newPHC string) (bool, error) {
	if oldPHC == "" {
		return false, nil
	}
	tag, err := (*pg)(p).q(ctx).Exec(ctx, `UPDATE yodauth_passwords SET phc = $3 WHERE subject_id = $1 AND phc = $2`, subjectID, oldPHC, newPHC)
	return err == nil && tag.RowsAffected() > 0, err
}

func (p *passwords) Delete(ctx context.Context, subjectID string) error {
	_, err := (*pg)(p).q(ctx).Exec(ctx, `DELETE FROM yodauth_passwords WHERE subject_id = $1`, subjectID)
	return err
}

type ephemeral pg

func (p *ephemeral) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	_, err := (*pg)(p).q(ctx).Exec(ctx,
		`INSERT INTO yodauth_ephemeral (key, value, counter, expires_at) VALUES ($1, $2, 0, $3)
		 ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, counter = 0, expires_at = EXCLUDED.expires_at`,
		key, value, p.now().Add(ttl))
	return err
}

func (p *ephemeral) SetNX(ctx context.Context, key string, value []byte, ttl time.Duration) (bool, error) {
	now := p.now()
	// Upsert only over an expired row: a live one wins and nothing is returned.
	var k string
	err := (*pg)(p).q(ctx).QueryRow(ctx,
		`INSERT INTO yodauth_ephemeral (key, value, counter, expires_at) VALUES ($1, $2, 0, $3)
		 ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, counter = 0, expires_at = EXCLUDED.expires_at
		 WHERE yodauth_ephemeral.expires_at <= $4
		 RETURNING key`, key, value, now.Add(ttl), now).Scan(&k)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (p *ephemeral) Get(ctx context.Context, key string) ([]byte, bool, error) {
	var v []byte
	err := (*pg)(p).q(ctx).QueryRow(ctx, `SELECT value FROM yodauth_ephemeral WHERE key = $1 AND expires_at > $2`, key, p.now()).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	return v, err == nil, err
}

func (p *ephemeral) Take(ctx context.Context, key string) ([]byte, bool, error) {
	var v []byte
	err := (*pg)(p).q(ctx).QueryRow(ctx, `DELETE FROM yodauth_ephemeral WHERE key = $1 AND expires_at > $2 RETURNING value`, key, p.now()).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	return v, err == nil, err
}

func (p *ephemeral) Incr(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	now := p.now()
	var n int64
	err := (*pg)(p).q(ctx).QueryRow(ctx,
		`INSERT INTO yodauth_ephemeral (key, counter, expires_at) VALUES ($1, 1, $2)
		 ON CONFLICT (key) DO UPDATE SET
		   counter    = CASE WHEN yodauth_ephemeral.expires_at <= $3 THEN 1 ELSE yodauth_ephemeral.counter + 1 END,
		   value      = CASE WHEN yodauth_ephemeral.expires_at <= $3 THEN ''::bytea ELSE yodauth_ephemeral.value END,
		   expires_at = CASE WHEN yodauth_ephemeral.expires_at <= $3 THEN EXCLUDED.expires_at ELSE yodauth_ephemeral.expires_at END
		 RETURNING counter`, key, now.Add(ttl), now).Scan(&n)
	return n, err
}

type limiter pg

// Allow is a fixed window, counted in one atomic upsert per event.
func (p *limiter) Allow(ctx context.Context, key string, r store.Rule) (bool, time.Duration, error) {
	now := p.now()
	var count int
	var end time.Time
	err := (*pg)(p).q(ctx).QueryRow(ctx,
		`INSERT INTO yodauth_limits (key, window_start, window_end, count) VALUES ($1, $2, $3, 1)
		 ON CONFLICT (key) DO UPDATE SET
		   window_start = CASE WHEN yodauth_limits.window_end <= $2 THEN $2 ELSE yodauth_limits.window_start END,
		   window_end   = CASE WHEN yodauth_limits.window_end <= $2 THEN $3 ELSE yodauth_limits.window_end END,
		   count        = CASE WHEN yodauth_limits.window_end <= $2 THEN 1 ELSE yodauth_limits.count + 1 END
		 RETURNING count, window_end`, key, now, now.Add(r.Window)).Scan(&count, &end)
	if err != nil {
		return false, 0, err
	}
	if count > r.Limit {
		return false, end.Sub(now), nil
	}
	return true, 0, nil
}

type grants pg

const grantCols = `g.id, g.subject_id, g.client_id, g.resource, g.scopes, g.created_at, g.last_used_at, g.revoked_at, g.revoked_reason`

func scanGrant(dest ...any) func(row pgx.Row) (store.GrantRow, error) {
	return func(row pgx.Row) (store.GrantRow, error) {
		var g store.GrantRow
		var revoked *time.Time
		err := row.Scan(append([]any{&g.ID, &g.SubjectID, &g.ClientID, &g.Resource, &g.Scopes, &g.CreatedAt, &g.LastUsedAt, &revoked, &g.RevokedReason}, dest...)...)
		g.RevokedAt = timeOf(revoked)
		return g, err
	}
}

func (p *grants) Create(ctx context.Context, g store.GrantRow, access, refresh store.TokenRow) error {
	return (*txs)(p).InTx(ctx, func(ctx context.Context) error {
		q := (*pg)(p).q(ctx)
		if _, err := q.Exec(ctx,
			`INSERT INTO yodauth_grants (id, subject_id, client_id, resource, scopes, created_at, last_used_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			g.ID, g.SubjectID, g.ClientID, g.Resource, g.Scopes, g.CreatedAt, g.LastUsedAt); err != nil {
			return mapErr(err)
		}
		return insertTokens(ctx, q, g.ID, access, refresh)
	})
}

func insertTokens(ctx context.Context, q querier, grantID string, access, refresh store.TokenRow) error {
	_, err := q.Exec(ctx,
		`INSERT INTO yodauth_oauth_tokens (hash, grant_id, refresh, expires_at) VALUES ($1, $3, false, $2), ($4, $3, true, $5)`,
		access.Hash, access.ExpiresAt, grantID, refresh.Hash, refresh.ExpiresAt)
	return mapErr(err)
}

func (p *grants) ByAccessHash(ctx context.Context, hash []byte) (*store.TokenRow, *store.GrantRow, error) {
	t := store.TokenRow{Hash: hash}
	g, err := scanGrant(&t.ExpiresAt)((*pg)(p).q(ctx).QueryRow(ctx,
		`SELECT `+grantCols+`, t.expires_at FROM yodauth_oauth_tokens t JOIN yodauth_grants g ON g.id = t.grant_id
		 WHERE t.hash = $1 AND NOT t.refresh AND t.expires_at > $2`, hash, p.now()))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	t.GrantID = g.ID
	return &t, &g, nil
}

func (p *grants) Rotate(ctx context.Context, old []byte, next store.RotationRow) (store.RotateResult, error) {
	var res store.RotateResult
	err := (*txs)(p).InTx(ctx, func(ctx context.Context) error {
		q := (*pg)(p).q(ctx)
		var usedAt *time.Time
		var sealed []byte
		// FOR UPDATE makes a concurrent Rotate wait for this one's commit and then see the row as
		// it left it: used, with the sealed answer. That is what the grace window depends on.
		g, err := scanGrant(&usedAt, &sealed)(q.QueryRow(ctx,
			`SELECT `+grantCols+`, t.used_at, t.sealed FROM yodauth_oauth_tokens t JOIN yodauth_grants g ON g.id = t.grant_id
			 WHERE t.hash = $1 AND t.refresh AND t.expires_at > $2 FOR UPDATE OF t`, old, p.now()))
		if errors.Is(err, pgx.ErrNoRows) {
			res = store.RotateResult{Outcome: store.RotateNotFound}
			return nil
		}
		if err != nil {
			return err
		}
		if g.Revoked() {
			res = store.RotateResult{Outcome: store.RotateNotFound}
			return nil
		}
		res = store.RotateResult{Grant: g}
		switch {
		case g.ClientID != next.ClientID || g.Resource != next.Resource:
			res.Outcome = store.RotateMismatch
			return nil
		case usedAt != nil:
			res.Outcome, res.UsedAt, res.Sealed = store.RotateReused, *usedAt, sealed
			return nil
		}
		if _, err := q.Exec(ctx, `UPDATE yodauth_oauth_tokens SET used_at = $2, sealed = $3 WHERE hash = $1`, old, next.At, next.Sealed); err != nil {
			return err
		}
		if err := insertTokens(ctx, q, g.ID, next.Access, next.Refresh); err != nil {
			return err
		}
		if _, err := q.Exec(ctx, `UPDATE yodauth_grants SET last_used_at = $2 WHERE id = $1`, g.ID, next.At); err != nil {
			return err
		}
		res.Outcome, res.Grant.LastUsedAt = store.RotateRotated, next.At
		return nil
	})
	if err != nil {
		return store.RotateResult{}, err
	}
	return res, nil
}

func (p *grants) Revoke(ctx context.Context, subjectID, grantID, reason string, at time.Time) (bool, error) {
	tag, err := (*pg)(p).q(ctx).Exec(ctx,
		`UPDATE yodauth_grants SET revoked_at = $3, revoked_reason = $4 WHERE id = $1 AND subject_id = $2 AND revoked_at IS NULL`,
		grantID, subjectID, at, reason)
	return err == nil && tag.RowsAffected() > 0, err
}

func (p *grants) RevokeAllFor(ctx context.Context, subjectID, reason string, at time.Time) (int, error) {
	tag, err := (*pg)(p).q(ctx).Exec(ctx,
		`UPDATE yodauth_grants SET revoked_at = $2, revoked_reason = $3 WHERE subject_id = $1 AND revoked_at IS NULL`,
		subjectID, at, reason)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

func (p *grants) ListFor(ctx context.Context, subjectID string) ([]store.GrantRow, error) {
	rows, err := (*pg)(p).q(ctx).Query(ctx,
		`SELECT `+grantCols+` FROM yodauth_grants g WHERE g.subject_id = $1 AND g.revoked_at IS NULL`, subjectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.GrantRow
	for rows.Next() {
		g, err := scanGrant()(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

type xtokens pg

func (p *xtokens) Put(ctx context.Context, subjectID, issuer string, sealed []byte) error {
	_, err := (*pg)(p).q(ctx).Exec(ctx,
		`INSERT INTO yodauth_external_tokens (subject_id, issuer, sealed) VALUES ($1, $2, $3)
		 ON CONFLICT (subject_id, issuer) DO UPDATE SET sealed = EXCLUDED.sealed`, subjectID, issuer, sealed)
	return mapErr(err)
}

func (p *xtokens) Get(ctx context.Context, subjectID, issuer string) ([]byte, error) {
	var b []byte
	err := (*pg)(p).q(ctx).QueryRow(ctx,
		`SELECT sealed FROM yodauth_external_tokens WHERE subject_id = $1 AND issuer = $2`, subjectID, issuer).Scan(&b)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return b, err
}

func (p *xtokens) Delete(ctx context.Context, subjectID, issuer string) error {
	_, err := (*pg)(p).q(ctx).Exec(ctx, `DELETE FROM yodauth_external_tokens WHERE subject_id = $1 AND issuer = $2`, subjectID, issuer)
	return err
}
