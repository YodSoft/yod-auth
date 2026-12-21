package idtoken_test

import (
	"strings"
	"testing"

	"github.com/YodSoft/yod-auth/idtoken"
	"github.com/YodSoft/yod-auth/store"
)

// FuzzSignIn feeds arbitrary tokens to SignIn. None may panic or sign in: the seed is properly
// signed but carries a nonce that was never issued.
func FuzzSignIn(f *testing.F) {
	e := setup(f, func(c *idtoken.Config) { c.PerIP = store.Rule{Limit: 1 << 30, Window: 1} })
	valid := e.google("NONCE")
	f.Add(valid)
	f.Add(strings.Replace(valid, ".", "..", 1))
	f.Add("e30.e30.")
	f.Add("eyJhbGciOiJub25lIn0.eyJzdWIiOiJ4In0.")
	f.Fuzz(func(t *testing.T, raw string) {
		n := e.nonce(t)
		if res, err := e.signIn(idtoken.Google, raw, n); err == nil {
			t.Fatalf("signed in as %q", res.Subject.ID)
		}
	})
}
