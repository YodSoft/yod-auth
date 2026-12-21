// Package store defines the storage the library needs. The library ships no SQL: a product
// implements these interfaces on its own database, and the authtest package proves that an
// implementation keeps the invariants the library relies on.
package store

import (
	"context"
	"errors"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
)

// ErrExists is returned when a write would break a uniqueness rule (an e-mail, an external link).
var ErrExists = errors.New("store: exists")

// ErrNotFound is returned when a write targets a row that does not exist.
var ErrNotFound = errors.New("store: not found")

// Store groups everything the library needs. The parts may live on different backends: Ephemeral
// and Limiter fit Redis, the rest fit the product's database.
type Store struct {
	Identities Identities
	Sessions   Sessions
	Ephemeral  Ephemeral
	Limiter    Limiter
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
	// LinkExternal records that (issuer, sub) is subjectID. ErrExists when the pair is linked
	// to any subject already.
	LinkExternal(ctx context.Context, subjectID, issuer, sub string) error
	// SetEmail replaces the subject's e-mail and its verification time. ErrExists when another
	// subject has it; ErrNotFound when the subject does not exist.
	SetEmail(ctx context.Context, subjectID, normalizedEmail string, verifiedAt time.Time) error
	// SetEmailVerified marks the current e-mail verified. ErrNotFound when the subject does not exist.
	SetEmailVerified(ctx context.Context, subjectID string, at time.Time) error
	// Disable marks the subject disabled. ErrNotFound when the subject does not exist.
	Disable(ctx context.Context, subjectID string, at time.Time) error
}

// SessionRow is a stored session. Hash is SHA-256 of the token; no column holds a usable secret.
type SessionRow struct {
	ID              string // public id, safe to show and to pass to RevokeSession
	Hash            []byte
	SubjectID       string
	Method          yodauth.Method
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
	// Delete removes one row and reports whether it existed.
	Delete(ctx context.Context, hash []byte) (bool, error)
	// DeleteAllFor removes every row of the subject except the one whose hash is except (nil
	// for none), and returns how many it removed.
	DeleteAllFor(ctx context.Context, subjectID string, except []byte) (int, error)
	// ListFor returns the subject's rows, in any order.
	ListFor(ctx context.Context, subjectID string) ([]SessionRow, error)
}

// Ephemeral is short-lived state with a TTL: pending requests, link codes, nonces.
//
// Take MUST read and delete atomically (GETDEL, DELETE … RETURNING): every single-use guarantee
// in the library rests on two concurrent Takes of one key never both succeeding.
type Ephemeral interface {
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	// SetNX stores only if the key is absent or expired, and reports whether it stored.
	SetNX(ctx context.Context, key string, value []byte, ttl time.Duration) (bool, error)
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Take(ctx context.Context, key string) ([]byte, bool, error)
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
