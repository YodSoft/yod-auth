package connectauth

import (
	"errors"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/durationpb"

	yodauth "github.com/YodSoft/yod-auth"
	yodauthv1 "github.com/YodSoft/yod-auth/proto/yodauth/v1"
)

var codes = map[yodauth.Reason]connect.Code{
	yodauth.ReasonUnauthenticated:     connect.CodeUnauthenticated,
	yodauth.ReasonAmbiguousCredential: connect.CodeUnauthenticated,
	yodauth.ReasonLinkGone:            connect.CodeNotFound,
	yodauth.ReasonNotAdmitted:         connect.CodePermissionDenied,
	yodauth.ReasonDisabled:            connect.CodePermissionDenied,
	yodauth.ReasonRateLimited:         connect.CodeResourceExhausted,
	yodauth.ReasonInvalidEmail:        connect.CodeInvalidArgument,
	yodauth.ReasonInvalidArgument:     connect.CodeInvalidArgument,
	yodauth.ReasonExists:              connect.CodeAlreadyExists,
	yodauth.ReasonNotFound:            connect.CodeNotFound,
	yodauth.ReasonStaleSignIn:         connect.CodeFailedPrecondition,
	yodauth.ReasonAssistantRefused:    connect.CodePermissionDenied,
	yodauth.ReasonUnavailable:         connect.CodeUnavailable,
	yodauth.ReasonRequestGone:         connect.CodeNotFound,
	yodauth.ReasonEmailProofRequired:  connect.CodeFailedPrecondition,
	yodauth.ReasonInvalidCredentials:  connect.CodeUnauthenticated,
	yodauth.ReasonPasswordTooShort:    connect.CodeInvalidArgument,
	yodauth.ReasonPasswordTooLong:     connect.CodeInvalidArgument,
	yodauth.ReasonPasswordBlocked:     connect.CodeInvalidArgument,
}

// toConnect turns an error into a Connect error with a Failure detail. Errors that are not typed
// become a bare internal error: their text may name internals and stays in the server's logs.
func toConnect(err error) error {
	if err == nil {
		return nil
	}
	var ce *connect.Error
	if errors.As(err, &ce) {
		return ce
	}
	var ye *yodauth.Error
	if !errors.As(err, &ye) {
		return connect.NewError(connect.CodeInternal, errors.New("internal error"))
	}
	code, ok := codes[ye.Reason]
	if !ok {
		code = connect.CodeUnknown
	}
	// The message is the reason name, never Detail: details are for logs.
	out := connect.NewError(code, errors.New(ye.Reason.String()))
	f := &yodauthv1.Failure{Reason: yodauthv1.Failure_Reason(ye.Reason)}
	if ye.RetryAfter > 0 {
		f.RetryAfter = durationpb.New(ye.RetryAfter)
	}
	if d, err := connect.NewErrorDetail(f); err == nil {
		out.AddDetail(d)
	}
	return out
}

// FailureOf extracts the Failure detail from an error returned by a client, if there is one.
func FailureOf(err error) (*yodauthv1.Failure, bool) {
	var ce *connect.Error
	if !errors.As(err, &ce) {
		return nil, false
	}
	for _, d := range ce.Details() {
		v, err := d.Value()
		if err != nil {
			continue
		}
		if f, ok := v.(*yodauthv1.Failure); ok {
			return f, true
		}
	}
	return nil, false
}
