package yodauth

import (
	"fmt"
	"time"
)

// Reason is the machine-readable cause of a failure. Products branch on it and word it; the
// library never produces user-facing text. The values match yodauth.v1.Failure.Reason on the wire.
type Reason int

// Reasons. Never renumber: the values are part of the wire contract.
const (
	ReasonUnspecified         Reason = 0
	ReasonUnauthenticated     Reason = 1
	ReasonAmbiguousCredential Reason = 2
	ReasonLinkGone            Reason = 3
	ReasonNotAdmitted         Reason = 4
	ReasonDisabled            Reason = 5
	ReasonRateLimited         Reason = 6
	ReasonInvalidEmail        Reason = 7
	ReasonInvalidArgument     Reason = 8
	ReasonExists              Reason = 9
	ReasonNotFound            Reason = 10
	ReasonStaleSignIn         Reason = 11
	ReasonAssistantRefused    Reason = 12
	ReasonUnavailable         Reason = 13
	// ReasonRequestGone: an assistant's authorization request is unknown, decided, expired, or
	// was started in another browser.
	ReasonRequestGone Reason = 14
	// ReasonEmailProofRequired: an ID token names the address of an existing subject but its
	// provider does not vouch for that address today. The person signs in by e-mail link first
	// and then signs in with the provider again, which links it.
	ReasonEmailProofRequired Reason = 15
	// ReasonInvalidCredentials: the e-mail and password do not match. It does not say which.
	ReasonInvalidCredentials Reason = 16
	// ReasonPasswordTooShort, ReasonPasswordTooLong and ReasonPasswordBlocked: a new password
	// breaks the policy. Blocked means the product's blocklist holds it.
	ReasonPasswordTooShort Reason = 17
	ReasonPasswordTooLong  Reason = 18
	ReasonPasswordBlocked  Reason = 19
)

var reasonNames = map[Reason]string{
	ReasonUnspecified:         "unspecified",
	ReasonUnauthenticated:     "unauthenticated",
	ReasonAmbiguousCredential: "ambiguous_credentials",
	ReasonLinkGone:            "link_gone",
	ReasonNotAdmitted:         "not_admitted",
	ReasonDisabled:            "disabled",
	ReasonRateLimited:         "rate_limited",
	ReasonInvalidEmail:        "invalid_email",
	ReasonInvalidArgument:     "invalid_argument",
	ReasonExists:              "exists",
	ReasonNotFound:            "not_found",
	ReasonStaleSignIn:         "stale_sign_in",
	ReasonAssistantRefused:    "assistant_refused",
	ReasonUnavailable:         "unavailable",
	ReasonRequestGone:         "request_gone",
	ReasonEmailProofRequired:  "email_proof_required",
	ReasonInvalidCredentials:  "invalid_credentials",
	ReasonPasswordTooShort:    "password_too_short",
	ReasonPasswordTooLong:     "password_too_long",
	ReasonPasswordBlocked:     "password_blocked",
}

func (r Reason) String() string {
	if n, ok := reasonNames[r]; ok {
		return n
	}
	return fmt.Sprintf("reason(%d)", int(r))
}

// Error is a typed failure. Compare with errors.Is against the Err* values: two Errors match when
// their reasons match, so an Error carrying RetryAfter still matches ErrRateLimited.
type Error struct {
	Reason     Reason
	RetryAfter time.Duration // set with ReasonRateLimited
	Detail     string        // for logs only; never shown to people, never carries a secret
}

func (e *Error) Error() string {
	if e.Detail != "" {
		return "yodauth: " + e.Reason.String() + ": " + e.Detail
	}
	return "yodauth: " + e.Reason.String()
}

// Is makes errors.Is compare by reason.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.Reason == e.Reason
}

// Sentinel errors.
var (
	ErrUnauthenticated      = &Error{Reason: ReasonUnauthenticated}
	ErrAmbiguousCredentials = &Error{Reason: ReasonAmbiguousCredential}
	ErrLinkGone             = &Error{Reason: ReasonLinkGone}
	ErrNotAdmitted          = &Error{Reason: ReasonNotAdmitted}
	ErrDisabled             = &Error{Reason: ReasonDisabled}
	ErrRateLimited          = &Error{Reason: ReasonRateLimited}
	ErrInvalidEmail         = &Error{Reason: ReasonInvalidEmail}
	ErrInvalidArgument      = &Error{Reason: ReasonInvalidArgument}
	ErrExists               = &Error{Reason: ReasonExists}
	ErrNotFound             = &Error{Reason: ReasonNotFound}
	ErrStaleSignIn          = &Error{Reason: ReasonStaleSignIn}
	ErrAssistantRefused     = &Error{Reason: ReasonAssistantRefused}
	// ErrUnavailable means the library can answer nothing safe right now, e.g. its HTTP
	// middleware is not mounted, so the client address needed for rate limits is unknown.
	ErrUnavailable = &Error{Reason: ReasonUnavailable}
	// ErrRequestGone: see ReasonRequestGone. The consent screen asks the assistant to start over.
	ErrRequestGone = &Error{Reason: ReasonRequestGone}
	// ErrEmailProofRequired: see ReasonEmailProofRequired.
	ErrEmailProofRequired = &Error{Reason: ReasonEmailProofRequired}
	// ErrInvalidCredentials: see ReasonInvalidCredentials.
	ErrInvalidCredentials = &Error{Reason: ReasonInvalidCredentials}
	ErrPasswordTooShort   = &Error{Reason: ReasonPasswordTooShort}
	ErrPasswordTooLong    = &Error{Reason: ReasonPasswordTooLong}
	ErrPasswordBlocked    = &Error{Reason: ReasonPasswordBlocked}
)

// RateLimited returns an ErrRateLimited carrying when to retry.
func RateLimited(retryAfter time.Duration) error {
	return &Error{Reason: ReasonRateLimited, RetryAfter: retryAfter}
}

// Invalid returns an ErrInvalidArgument with a detail for logs.
func Invalid(detail string) error {
	return &Error{Reason: ReasonInvalidArgument, Detail: detail}
}
