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

// Methods.
const (
	MethodEmailLink Method = "email_link"
	// MethodIDToken is a sign-in with a Google or Apple ID token.
	MethodIDToken Method = "id_token"
	// MethodPassword is a sign-in with an e-mail and password.
	MethodPassword Method = "password"
	// MethodOAuth marks an assistant's access token from mcpoauth.
	MethodOAuth Method = "oauth"
	// MethodLegacy marks a session traded for a token of the identity provider the product is
	// leaving. Its AuthenticatedAt is zero: nobody proved anything to this library.
	MethodLegacy Method = "legacy"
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
	Subject string
	Kind    PrincipalKind
	Method  Method

	// Set only for KindSession.
	SessionID       string // public, non-secret id
	AuthenticatedAt time.Time

	// Set only for KindOAuthAccess. AuthenticatedAt stays zero for these, so no step-up check
	// can ever pass on an assistant's token.
	GrantID  string
	ClientID string
	Scopes   []string
	Resource string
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

// DefaultStepUp is how recent a sign-in must be before a sensitive action when the product does
// not say otherwise.
const DefaultStepUp = 10 * time.Minute

// RequireRecentSignIn returns ErrStaleSignIn unless p signed in within maxAge of now. Products
// call it before sensitive actions (change e-mail, delete account, connect an assistant).
func RequireRecentSignIn(p Principal, now time.Time, maxAge time.Duration) error {
	if p.Kind != KindSession || p.AuthenticatedAt.IsZero() || now.Sub(p.AuthenticatedAt) > maxAge {
		return ErrStaleSignIn
	}
	return nil
}

// RequirePrincipal returns the principal of the call, or ErrUnauthenticated.
func RequirePrincipal(ctx context.Context) (Principal, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return Principal{}, ErrUnauthenticated
	}
	return p, nil
}
