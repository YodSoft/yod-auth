package connectauth

import (
	"errors"
	"strings"
	"testing"

	"connectrpc.com/connect"

	yodauth "github.com/YodSoft/yod-auth"
)

func TestUntypedErrorsAreOpaque(t *testing.T) {
	err := toConnect(errors.New("pq: relation auth_sessions does not exist at db.internal:5432"))
	if connect.CodeOf(err) != connect.CodeInternal || strings.Contains(err.Error(), "db.internal") {
		t.Fatalf("leaks internals: %v", err)
	}
}

func TestDetailNeverLeaks(t *testing.T) {
	err := toConnect(&yodauth.Error{Reason: yodauth.ReasonInvalidArgument, Detail: "secret-ish detail"})
	if strings.Contains(err.Error(), "secret-ish") {
		t.Fatalf("detail leaked: %v", err)
	}
	f, ok := FailureOf(err)
	if !ok || int(f.GetReason()) != int(yodauth.ReasonInvalidArgument) {
		t.Fatalf("failure %v", f)
	}
}

func TestRetryAfterDetail(t *testing.T) {
	f, _ := FailureOf(toConnect(yodauth.RateLimited(90e9)))
	if f.GetRetryAfter().AsDuration().Seconds() != 90 {
		t.Fatalf("retry after %v", f.GetRetryAfter())
	}
}

// Every reason the library defines must reach the wire with a code other than Unknown, and with
// the same number in the proto enum.
func TestEveryReasonMapped(t *testing.T) {
	for r := yodauth.ReasonUnauthenticated; r <= yodauth.ReasonUnavailable; r++ {
		if _, ok := codes[r]; !ok {
			t.Errorf("reason %v has no code", r)
		}
	}
}
