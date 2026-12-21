// Package yodauth holds the vocabulary shared by every part of the library: subjects, principals,
// typed errors and the hooks a product implements. The methods (emaillink, session, …) and the
// transport (connectauth) live in their own packages and import this one.
//
// The design this code implements is docs/DESIGN.md.
package yodauth

import (
	"context"
	"time"
)

// Subject is a person known to the product. ID is opaque and stable forever; the library never
// parses it, so imported ids (from a previous identity provider) keep working.
type Subject struct {
	ID              string
	Email           string // normalised, see NormalizeEmail; may be empty for subjects without one
	EmailVerifiedAt time.Time
	CreatedAt       time.Time
	DisabledAt      time.Time
}

// EmailVerified reports whether the subject's current e-mail address has been proven.
func (s Subject) EmailVerified() bool { return !s.EmailVerifiedAt.IsZero() }

// Disabled reports whether the subject may no longer sign in.
func (s Subject) Disabled() bool { return !s.DisabledAt.IsZero() }

// NewSubject is what a store needs to create a subject.
type NewSubject struct {
	ID              string // set by the library: a fresh UUIDv7, or the imported id
	Email           string
	EmailVerifiedAt time.Time
	CreatedAt       time.Time
}

// Method names how a session was obtained.
type Method string

// Methods. Later phases add password, id_token and passkey.
const (
	MethodEmailLink Method = "email_link"
)

// PrincipalKind tells what kind of credential authenticated a call.
type PrincipalKind string

// Principal kinds.
const (
	KindSession     PrincipalKind = "session"
	KindOAuthAccess PrincipalKind = "oauth_access"
)

// Principal is who is calling. The connectauth interceptor puts it in the context of every
// authenticated call.
type Principal struct {
	Subject         string
	SessionID       string // public, non-secret id of the session or grant
	Method          Method
	AuthenticatedAt time.Time
	Kind            PrincipalKind

	// Set only for KindOAuthAccess.
	ClientID string
	Scopes   []string
	GrantID  string
}

type principalKey struct{}

// WithPrincipal returns a context carrying p.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFrom returns the principal of an authenticated call.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

// RequirePrincipal returns the principal of the call, or ErrUnauthenticated.
func RequirePrincipal(ctx context.Context) (Principal, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return Principal{}, ErrUnauthenticated
	}
	return p, nil
}
