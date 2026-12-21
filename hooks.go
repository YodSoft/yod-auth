package yodauth

import (
	"context"
	"time"
)

// Purpose is what an e-mail link is for. It is fixed by the entry point that starts the link,
// never taken from an anonymous caller.
type Purpose string

// Purposes.
const (
	PurposeSignIn        Purpose = "sign_in"
	PurposeChangeEmail   Purpose = "change_email"
	PurposeResetPassword Purpose = "reset_password"
)

// AdmissionStage says when admission is asked. The library asks again at redemption because the
// answer may have changed since the start.
type AdmissionStage string

// Admission stages.
const (
	StageStart  AdmissionStage = "start"
	StageRedeem AdmissionStage = "redeem"
)

// AdmissionRequest describes a sign-in the product may refuse.
type AdmissionRequest struct {
	Method  Method
	Purpose Purpose
	Stage   AdmissionStage
	// Email is normalised. At StageRedeem the person has proven the mailbox.
	Email string
	// Issuer and HostedDomain are set for ID-token sign-in. There Email is the token's address,
	// and EmailVouched tells whether the provider vouches for it today (§10 of the design); when
	// it does not, nobody has proven the mailbox.
	Issuer       string
	HostedDomain string
	EmailVouched bool
	// Subject is the existing subject, or nil when signing in would create one.
	Subject *Subject
}

// Decision is the product's answer to an admission request.
type Decision bool

// Decisions.
const (
	Allow Decision = true
	Deny  Decision = false
)

// Admission decides who may sign in. Invite-only products refuse unknown e-mails here. Accounts,
// tenants, roles and invitations stay in the product; this hook is where it consults them.
type Admission interface {
	MaySignIn(ctx context.Context, req AdmissionRequest) (Decision, error)
}

// AdmissionFunc adapts a function to Admission.
type AdmissionFunc func(ctx context.Context, req AdmissionRequest) (Decision, error)

// MaySignIn calls f.
func (f AdmissionFunc) MaySignIn(ctx context.Context, req AdmissionRequest) (Decision, error) {
	return f(ctx, req)
}

// AdmitAll admits everyone: an open sign-up product.
var AdmitAll Admission = AdmissionFunc(func(context.Context, AdmissionRequest) (Decision, error) {
	return Allow, nil
})

// AdmitExisting admits only subjects that already exist: an invite-only product whose
// invitations create subjects ahead of time.
var AdmitExisting Admission = AdmissionFunc(func(_ context.Context, r AdmissionRequest) (Decision, error) {
	return Decision(r.Subject != nil), nil
})

// MailKind tells the product which e-mail to render.
type MailKind string

// Mail kinds.
const (
	// MailLink carries a link and a short code.
	MailLink MailKind = "link"
	// MailChangeNotice tells the old address that a change to another address was asked for.
	// It carries no link and no code.
	MailChangeNotice MailKind = "change_notice"
)

// LinkMail is an e-mail the product renders and queues. URL and ShortCode are secrets: the
// product must not log them.
type LinkMail struct {
	Kind      MailKind
	Purpose   Purpose
	To        string
	URL       string
	ShortCode string
	ExpiresAt time.Time
	// SubjectID is set when the mail concerns an existing subject.
	SubjectID string
	// NewEmailMasked is set on MailChangeNotice, e.g. "a***@example.com".
	NewEmailMasked string
	// Route is the product route the person lands on after redemption.
	Route string
}

// Mailer queues e-mails. Enqueue must only queue: sending inline is a contract violation, because
// the time it takes would tell a caller which addresses are admitted.
type Mailer interface {
	Enqueue(ctx context.Context, m LinkMail) error
}

// EventType names an audit event.
type EventType string

// Event types.
const (
	EventSignedIn           EventType = "signed_in"
	EventSubjectCreated     EventType = "subject_created"
	EventSubjectDisabled    EventType = "subject_disabled"
	EventSubjectDeleted     EventType = "subject_deleted"
	EventSessionRevoked     EventType = "session_revoked"
	EventSessionEvicted     EventType = "session_evicted"
	EventRevokedAll         EventType = "revoked_all"
	EventLinkQueued         EventType = "link_queued"
	EventLinkRefused        EventType = "link_refused"
	EventLinkMailFailed     EventType = "link_mail_failed"
	EventLinkRedeemed       EventType = "link_redeemed"
	EventShortCodeExhausted EventType = "short_code_exhausted"
	EventEmailChanged       EventType = "email_changed"
	EventEmailClaimed       EventType = "email_claimed" // first verification removed other ways in
	EventFallbackAccepted   EventType = "fallback_accepted"
	EventLegacyExchanged    EventType = "legacy_exchanged"
	EventAssistantRefused   EventType = "assistant_refused"
	EventGrantCreated       EventType = "grant_created"
	EventGrantRevoked       EventType = "grant_revoked"
	EventCodeReused         EventType = "code_reused"    // the grant the code produced is revoked
	EventRefreshReused      EventType = "refresh_reused" // outside the grace window: grant revoked
	EventExternalLinked     EventType = "external_linked"
	EventAppleTokenFailed   EventType = "apple_token_failed" // no refresh token kept: revocation will not be possible
	EventAppleRevoked       EventType = "apple_revoked"
	EventPasswordSet        EventType = "password_set"
	EventPasswordFailed     EventType = "password_failed" // a wrong password for a known subject
	EventPasswordRehashed   EventType = "password_rehashed"
	EventPasswordReset      EventType = "password_reset" // a reset link was redeemed: password removed, everything revoked
)

// Event is an audit record. It never carries a secret.
type Event struct {
	Type      EventType
	At        time.Time
	Subject   string
	SessionID string
	Method    Method
	Purpose   Purpose
	Email     string // normalised; present on link events
	IP        string
	GrantID   string
	ClientID  string
	Err       error
}

// Events receives the audit stream. Emit is called inline and must not block for long.
type Events interface {
	Emit(ctx context.Context, e Event)
}

// EventsFunc adapts a function to Events.
type EventsFunc func(ctx context.Context, e Event)

// Emit calls f.
func (f EventsFunc) Emit(ctx context.Context, e Event) { f(ctx, e) }

// NoEvents discards events.
var NoEvents Events = EventsFunc(func(context.Context, Event) {})

// SubjectCreated runs inside the transaction that creates a subject, so the product's own rows
// (a profile, a membership) commit or roll back with it.
type SubjectCreated func(ctx context.Context, s Subject) error
