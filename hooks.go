package yodauth

import (
	"context"
	"time"
)

// Purpose is what an e-mail link is for.
type Purpose string

// Purposes.
const (
	PurposeSignIn      Purpose = "sign_in"
	PurposeVerifyEmail Purpose = "verify_email"
	PurposeChangeEmail Purpose = "change_email"
	PurposeInvite      Purpose = "invite"
)

// AdmissionRequest describes a sign-in the product may refuse.
type AdmissionRequest struct {
	Method  Method
	Purpose Purpose
	// Email is normalised. It is verified when Stage is StageRedeem (the person proved the mailbox).
	Email string
	// Subject is the existing subject for this e-mail, or nil when signing in would create one.
	Subject *Subject
	Stage   AdmissionStage
}

// AdmissionStage says when admission is asked. A product may answer differently at each stage,
// and the library asks again at redemption because the answer may have changed since the start.
type AdmissionStage string

// Admission stages.
const (
	StageStart  AdmissionStage = "start"
	StageRedeem AdmissionStage = "redeem"
)

// Decision is the product's answer to an admission request.
type Decision bool

// Decisions.
const (
	Allow Decision = true
	Deny  Decision = false
)

// Admission decides who may sign in. Invite-only products refuse unknown e-mails here. Accounts,
// tenants and roles stay in the product; this hook is where the product consults them.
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

// LinkMail is an e-mail the product renders and sends. URL carries a secret: the product must not
// log it.
type LinkMail struct {
	To        string
	URL       string
	Purpose   Purpose
	ExpiresAt time.Time
	// SubjectID is set when the link is for an existing subject.
	SubjectID string
}

// Mailer sends e-mail links. The answer to the caller does not wait on the mail being delivered
// in any observable way, so a Mailer should enqueue rather than talk SMTP inline: a slow send
// would let a caller tell admitted addresses from refused ones by timing.
type Mailer interface {
	SendLink(ctx context.Context, m LinkMail) error
}

// EventType names an audit event.
type EventType string

// Event types.
const (
	EventSignedIn         EventType = "signed_in"
	EventSubjectCreated   EventType = "subject_created"
	EventSessionRevoked   EventType = "session_revoked"
	EventSessionEvicted   EventType = "session_evicted"
	EventSessionsRevoked  EventType = "sessions_revoked"
	EventLinkSent         EventType = "link_sent"
	EventLinkRefused      EventType = "link_refused"
	EventLinkMailFailed   EventType = "link_mail_failed"
	EventLinkRedeemed     EventType = "link_redeemed"
	EventEmailVerified    EventType = "email_verified"
	EventEmailChanged     EventType = "email_changed"
	EventSubjectDisabled  EventType = "subject_disabled"
	EventFallbackAccepted EventType = "fallback_accepted"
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
	Err       error
}

// Events receives the audit stream. Emit must not block for long; it is called inline.
type Events interface {
	Emit(ctx context.Context, e Event)
}

// EventsFunc adapts a function to Events.
type EventsFunc func(ctx context.Context, e Event)

// Emit calls f.
func (f EventsFunc) Emit(ctx context.Context, e Event) { f(ctx, e) }

// NoEvents discards events.
var NoEvents Events = EventsFunc(func(context.Context, Event) {})
