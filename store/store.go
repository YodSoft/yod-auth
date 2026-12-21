// Package store defines the storage the library needs. The main module ships no SQL: a product
// implements these interfaces on its own database, and the authtest package proves that an
// implementation keeps the invariants the library relies on.
package store

import (
	"context"
	"errors"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
)

// ErrExists is returned when a write would break a uniqueness rule (an id, an e-mail, a link).
var ErrExists = errors.New("store: exists")

// ErrNotFound is returned when a write targets a subject that does not exist.
var ErrNotFound = errors.New("store: not found")

// Store groups everything the library needs. It is a struct rather than one interface so the
// parts can live on different backends: Ephemeral and Limiter fit Redis, the rest the database.
type Store struct {
	Tx         Tx
	Identities Identities
	Sessions   Sessions
	Passwords  Passwords
	Ephemeral  Ephemeral
	Limiter    Limiter
}

// Tx runs fn in one database transaction; every Store call made with the ctx it passes joins it.
// fn's error rolls the transaction back and is returned as is.
type Tx interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Identities holds subjects.
type Identities interface {
	// Create inserts a subject. ErrExists when the id or a non-empty e-mail is taken.
	Create(ctx context.Context, s yodauth.NewSubject) (yodauth.Subject, error)
	// ByID, ByEmail and ByExternal return nil, nil when absent. Disabled subjects are returned
	// with DisabledAt set; the library refuses them.
	ByID(ctx context.Context, id string) (*yodauth.Subject, error)
	ByEmail(ctx context.Context, normalizedEmail string) (*yodauth.Subject, error)
	ByExternal(ctx context.Context, issuer, sub string) (*yodauth.Subject, error)
	// LinkExternal records that (issuer, sub) is subjectID. ErrExists when the pair is linked to
	// any subject already; ErrNotFound when the subject does not exist.
	LinkExternal(ctx context.Context, subjectID, issuer, sub string) error
	// UnlinkAllExternal removes every (issuer, sub) of the subject.
	UnlinkAllExternal(ctx context.Context, subjectID string) error
	// SetEmail replaces the e-mail and its verification time. ErrExists when another subject has
	// it; ErrNotFound when the subject does not exist.
	SetEmail(ctx context.Context, subjectID, normalizedEmail string, verifiedAt time.Time) error
	// SetEmailVerified marks the current e-mail verified. ErrNotFound when absent.
	SetEmailVerified(ctx context.Context, subjectID string, at time.Time) error
	// Disable marks the subject disabled. ErrNotFound when absent.
	Disable(ctx context.Context, subjectID string, at time.Time) error
	// Delete removes the subject and everything stored below it: external links, sessions,
	// password. Deleting an absent subject is not an error.
	Delete(ctx context.Context, subjectID string) error
}

// Transport is how a session's token travels; it sets the session's lifetime.
type Transport string

// Transports.
const (
	TransportCookie Transport = "cookie"
	TransportBearer Transport = "bearer"
)

// SessionRow is a stored session. Hash is SHA-256 of the token; no column holds a usable secret.
type SessionRow struct {
	ID              string // public id, safe to show and to pass to RevokeSession
	Hash            []byte
	SubjectID       string
	Method          yodauth.Method
	Transport       Transport
	CreatedAt       time.Time
	AuthenticatedAt time.Time
	LastSeenAt      time.Time
	UserAgent       string
}

// Sessions holds sessions.
type Sessions interface {
	// Insert stores a new row. ErrExists when the hash or id is taken.
	Insert(ctx context.Context, row SessionRow) error
	// ByHash returns nil, nil when absent.
	ByHash(ctx context.Context, hash []byte) (*SessionRow, error)
	// Touch sets LastSeenAt. A missing row is not an error: it was revoked concurrently.
	Touch(ctx context.Context, hash []byte, at time.Time) error
	// Delete removes one row; a missing row is not an error.
	Delete(ctx context.Context, hash []byte) error
	// DeleteFor removes the subject's session with that id and reports whether it existed. An id
	// alone never deletes: another subject's id deletes nothing.
	DeleteFor(ctx context.Context, subjectID, sessionID string) (bool, error)
	// DeleteAllFor removes every row of the subject except exceptSessionID ("" for none), and
	// returns how many it removed.
	DeleteAllFor(ctx context.Context, subjectID, exceptSessionID string) (int, error)
	// ListFor returns the subject's rows, in any order.
	ListFor(ctx context.Context, subjectID string) ([]SessionRow, error)
}

// Passwords holds password hashes as PHC strings.
type Passwords interface {
	// Get returns "" when the subject has none.
	Get(ctx context.Context, subjectID string) (string, error)
	// Set sets or resets, unconditionally.
	Set(ctx context.Context, subjectID, phc string) error
	// Replace writes newPHC only if the stored hash is still oldPHC, and reports whether it
	// wrote. Rehash-on-verify uses it so a reset that landed in between wins.
	Replace(ctx context.Context, subjectID, oldPHC, newPHC string) (bool, error)
	// Delete removes the hash; a missing one is not an error.
	Delete(ctx context.Context, subjectID string) error
}

// Ephemeral is short-lived state with a TTL: pending requests, link codes, nonces, attempt
// counters. An expired key is invisible to every method.
//
// Take MUST read and delete atomically (GETDEL, DELETE … RETURNING): every single-use guarantee
// in the library rests on two concurrent Takes of one key never both succeeding.
type Ephemeral interface {
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	// SetNX stores only if the key is absent or expired, and reports whether it stored.
	SetNX(ctx context.Context, key string, value []byte, ttl time.Duration) (bool, error)
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Take(ctx context.Context, key string) ([]byte, bool, error)
	// Incr adds one to a counter and returns the new value. A missing or expired counter starts
	// at 1 and expires ttl later; incrementing does not extend it.
	Incr(ctx context.Context, key string, ttl time.Duration) (int64, error)
}

// Rule is a rate limit: at most Limit events per Window for one key.
type Rule struct {
	Limit  int
	Window time.Duration
}

// Limiter counts events per key. Allow records one event and reports whether it is within the
// rule; when not, it also says how long until the next one would be.
type Limiter interface {
	Allow(ctx context.Context, key string, rule Rule) (bool, time.Duration, error)
}

// NoTx runs fn directly, for stores whose every call is already atomic on its own. memstore uses
// it; a store on a database must not.
type NoTx struct{}

// InTx calls fn.
func (NoTx) InTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
