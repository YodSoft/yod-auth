package password_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/authtest"
	"github.com/YodSoft/yod-auth/password"
	"github.com/YodSoft/yod-auth/session"
	"github.com/YodSoft/yod-auth/store"
	"github.com/YodSoft/yod-auth/store/memstore"
)

var ctx = context.Background()

const (
	ip   = "192.0.2.1"
	good = "correct horse battery staple"
)

// Hashes made outside Go. libsodium 1.0.18 (sodium_crypto_pwhash_str, opslimit 2, 19 MiB) and
// PHP's password_hash; the second libsodium one is of the NFC form of nfcInput.
const (
	sodiumHash    = "$argon2id$v=19$m=19456,t=2,p=1$RV8KwcmbiK7qVCh0erqUIQ$p50bxyH0wwqV7mT1/bgy4IDguj5yUMksNjStjVAreLU"
	phpArgonHash  = "$argon2id$v=19$m=19456,t=2,p=1$UGtPTEIwOWc2M3l4QjNnVA$SRCS3mTYnF+ecw5sdcO3eQ9FJno0ECxwbxgbGI3YyPs"
	sodiumNFCHash = "$argon2id$v=19$m=19456,t=2,p=1$ClJ2/L3vFCxzN4R1vh25AA$bYlLp4s2+VerkkYIB4yCIaM6tolV9R4/ryT6hRD7A0g"
	nfcInput      = "pa\u0301ssword ac\u0327a\u0303o segura" // decomposed: á, ç, ã as base + combining mark
	phpBcryptHash = "$2y$04$wIDOZGDVU5qGjx9snkF1xejdNNC8rPBMK1i6UACyYO8R.rccs35bS"
	phpBcryptPass = "ação senha"
)

// fast keeps tests quick; the vectors above still verify at their own cost.
var fast = password.Params{Memory: 64, Time: 1, Threads: 1}

type env struct {
	flow     *password.Flow
	store    store.Store
	sessions *session.Manager
	clock    *authtest.Clock
	admit    yodauth.Decision
	mu       sync.Mutex
	events   []yodauth.Event
}

func setup(t *testing.T, mods ...func(*password.Config)) *env {
	t.Helper()
	c := authtest.NewClock()
	s := memstore.New(c.Now)
	sm, err := session.New(s.Sessions, session.Config{Prefix: "exs", Now: c.Now})
	if err != nil {
		t.Fatal(err)
	}
	e := &env{store: s, sessions: sm, clock: c, admit: yodauth.Allow}
	cfg := password.Config{
		Params: fast,
		Admission: yodauth.AdmissionFunc(func(context.Context, yodauth.AdmissionRequest) (yodauth.Decision, error) {
			return e.admit, nil
		}),
		Events: yodauth.EventsFunc(func(_ context.Context, ev yodauth.Event) {
			e.mu.Lock()
			e.events = append(e.events, ev)
			e.mu.Unlock()
		}),
		Now: c.Now,
	}
	for _, m := range mods {
		m(&cfg)
	}
	if e.flow, err = password.New(s, sm, cfg); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e *env) subject(t *testing.T, email, phc string) string {
	t.Helper()
	id := "id-" + email
	if _, err := e.store.Identities.Create(ctx, yodauth.NewSubject{ID: id, Email: email, EmailVerifiedAt: e.clock.Now(), CreatedAt: e.clock.Now()}); err != nil {
		t.Fatal(err)
	}
	if phc != "" {
		if err := e.store.Passwords.Set(ctx, id, phc); err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func (e *env) signIn(email, pw string) (password.Result, error) {
	return e.flow.SignIn(ctx, password.SignInRequest{Email: email, Password: pw, IP: ip})
}

func (e *env) stored(t *testing.T, id string) string {
	t.Helper()
	phc, err := e.store.Passwords.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	return phc
}

func (e *env) has(typ yodauth.EventType) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return slices.ContainsFunc(e.events, func(ev yodauth.Event) bool { return ev.Type == typ && ev.Err == nil })
}

func TestForeignHashesVerify(t *testing.T) {
	for name, tc := range map[string]struct{ phc, pw string }{
		"libsodium":         {sodiumHash, good},
		"php password_hash": {phpArgonHash, good},
		"libsodium, NFC":    {sodiumNFCHash, nfcInput},
		"php bcrypt $2y$":   {phpBcryptHash, phpBcryptPass},
	} {
		t.Run(name, func(t *testing.T) {
			e := setup(t, func(c *password.Config) { c.Params = password.DefaultParams })
			id := e.subject(t, "ana@example.com", tc.phc)
			if _, err := e.signIn("ana@example.com", tc.pw+"x"); !errors.Is(err, yodauth.ErrInvalidCredentials) {
				t.Fatalf("wrong password: %v", err)
			}
			res, err := e.signIn("ana@example.com", tc.pw)
			if err != nil {
				t.Fatal(err)
			}
			if res.Subject.ID != id || res.Issued.Row.Method != yodauth.MethodPassword {
				t.Fatalf("result %+v", res)
			}
		})
	}
}

// New hashes are what libsodium writes, so a product can move them out again.
func TestNewHashFormat(t *testing.T) {
	e := setup(t, func(c *password.Config) { c.Params = password.DefaultParams })
	id := e.subject(t, "ana@example.com", "")
	if err := e.flow.Set(ctx, yodauth.Principal{Subject: id, Kind: yodauth.KindSession, AuthenticatedAt: e.clock.Now()}, good); err != nil {
		t.Fatal(err)
	}
	phc := e.stored(t, id)
	parts := strings.Split(phc, "$")
	// 16-byte salt and 32-byte key in unpadded standard base64: 22 and 43 characters.
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" || parts[3] != "m=19456,t=2,p=1" ||
		len(parts[4]) != 22 || len(parts[5]) != 43 {
		t.Fatalf("hash %q is not libsodium's format", phc)
	}
	if strings.ContainsAny(parts[4]+parts[5], "=-_") {
		t.Fatalf("hash %q is not unpadded standard base64", phc)
	}
}

func TestNormalisation(t *testing.T) {
	e := setup(t)
	id := e.subject(t, "ana@example.com", "")
	p := yodauth.Principal{Subject: id, Kind: yodauth.KindSession, AuthenticatedAt: e.clock.Now()}
	if err := e.flow.Set(ctx, p, nfcInput); err != nil {
		t.Fatal(err)
	}
	composed := "pássword ação segura"
	if composed == nfcInput {
		t.Fatal("test inputs must differ in bytes")
	}
	if _, err := e.signIn("ana@example.com", composed); err != nil {
		t.Fatalf("the composed form does not sign in: %v", err)
	}
}

func TestPolicy(t *testing.T) {
	blocked := blocklist{words: []string{good}}
	e := setup(t, func(c *password.Config) { c.Blocklist = &blocked; c.ContextWords = []string{"example"} })
	id := e.subject(t, "ana@example.com", "")
	p := yodauth.Principal{Subject: id, Kind: yodauth.KindSession, AuthenticatedAt: e.clock.Now()}
	for pw, want := range map[string]error{
		strings.Repeat("a", 14):           yodauth.ErrPasswordTooShort,
		strings.Repeat("é", 14):           yodauth.ErrPasswordTooShort, // 28 bytes, 14 characters
		strings.Repeat("a", 257):          yodauth.ErrPasswordTooLong,
		strings.Repeat("e\u0301", 128):    nil, // 384 bytes typed, 256 after NFC
		good:                              yodauth.ErrPasswordBlocked,
		"a-long-enough-password":          nil,
		string([]byte{0xff, 0xfe}) + good: yodauth.ErrInvalidArgument,
	} {
		if err := e.flow.Set(ctx, p, pw); !errors.Is(err, want) && !(want == nil && err == nil) {
			t.Errorf("Set(%q) = %v, want %v", pw, err, want)
		}
	}
	if !slices.Contains(blocked.seen, "ana@example.com") || !slices.Contains(blocked.seen, "ana") || !slices.Contains(blocked.seen, "example") {
		t.Errorf("blocklist context %v", blocked.seen)
	}
}

type blocklist struct {
	words []string
	seen  []string
}

func (b *blocklist) Contains(_ context.Context, pw string, words []string) (bool, error) {
	b.seen = words
	return slices.Contains(b.words, pw), nil
}

func TestMinLengthFloor(t *testing.T) {
	c := authtest.NewClock()
	s := memstore.New(c.Now)
	sm, _ := session.New(s.Sessions, session.Config{Prefix: "exs"})
	if _, err := password.New(s, sm, password.Config{Admission: yodauth.AdmitAll, MinLength: 7}); err == nil {
		t.Fatal("MinLength 7 accepted")
	}
}

// Unknown addresses and addresses without a password cost one Argon2id computation, like a wrong
// password does, so timing does not tell them apart.
func TestUnknownAddressCostsTheSame(t *testing.T) {
	e := setup(t)
	e.subject(t, "ana@example.com", "")
	e.subject(t, "bia@example.com", "")
	if err := e.flow.Set(ctx, yodauth.Principal{Subject: "id-bia@example.com", Kind: yodauth.KindSession, AuthenticatedAt: e.clock.Now()}, good); err != nil {
		t.Fatal(err)
	}
	for _, email := range []string{"nobody@example.com", "ana@example.com", "bia@example.com"} {
		before := password.Hashes(e.flow)
		if _, err := e.signIn(email, "wrong password, long enough"); !errors.Is(err, yodauth.ErrInvalidCredentials) {
			t.Fatalf("%s: %v", email, err)
		}
		if n := password.Hashes(e.flow) - before; n != 1 {
			t.Errorf("%s: %d Argon2id computations, want 1", email, n)
		}
	}
}

func TestBcryptImport(t *testing.T) {
	e := setup(t)
	raw := []byte(good)
	h2a, _ := bcrypt.GenerateFromPassword(raw, 4)
	id := e.subject(t, "ana@example.com", string(h2a))
	if _, err := e.signIn("ana@example.com", good); err != nil {
		t.Fatal(err)
	}
	phc := e.stored(t, id)
	if !strings.HasPrefix(phc, "$argon2id$") || !e.has(yodauth.EventPasswordRehashed) {
		t.Fatalf("legacy hash not replaced: %q", phc)
	}
	if _, err := e.signIn("ana@example.com", good); err != nil {
		t.Fatalf("after rehash: %v", err)
	}
}

func TestBcryptRefusals(t *testing.T) {
	long := strings.Repeat("x", 72)
	h, _ := bcrypt.GenerateFromPassword([]byte(long), 4)
	expensive, _ := bcrypt.GenerateFromPassword([]byte(good), 6) // above the cap of 5 set below
	h2x := "$2x$" + strings.TrimPrefix(string(h), "$2a$")
	for name, tc := range map[string]struct{ phc, pw string }{
		// bcrypt reads 72 bytes; the 73rd must not be ignored.
		"over 72 bytes":  {string(h), long + "y"},
		"$2x$":           {h2x, long},
		"cost above cap": {string(expensive), good},
	} {
		t.Run(name, func(t *testing.T) {
			e := setup(t, func(c *password.Config) { c.Legacy = []password.LegacyVerifier{password.Bcrypt{MaxCost: 5}} })
			e.subject(t, "ana@example.com", tc.phc)
			if _, err := e.signIn("ana@example.com", tc.pw); !errors.Is(err, yodauth.ErrInvalidCredentials) {
				t.Fatalf("signed in: %v", err)
			}
		})
	}
}

// A stored hash asking for more than the caps is refused before anything is computed, so a
// planted one cannot make a verification cost gigabytes.
func TestCapsRefusePlantedHash(t *testing.T) {
	e := setup(t, func(c *password.Config) { c.Caps = fast })
	planter := mustNew(t, e, password.Params{Memory: 128, Time: 1, Threads: 1})
	id := e.subject(t, "ana@example.com", "")
	if err := planter.Set(ctx, yodauth.Principal{Subject: id, Kind: yodauth.KindSession, AuthenticatedAt: e.clock.Now()}, good); err != nil {
		t.Fatal(err)
	}
	if _, err := e.signIn("ana@example.com", good); !errors.Is(err, yodauth.ErrInvalidCredentials) {
		t.Fatalf("a hash above the caps verified: %v", err)
	}
}

func TestRehashOnPolicyRaise(t *testing.T) {
	e := setup(t)
	id := e.subject(t, "ana@example.com", "")
	if err := e.flow.Set(ctx, yodauth.Principal{Subject: id, Kind: yodauth.KindSession, AuthenticatedAt: e.clock.Now()}, good); err != nil {
		t.Fatal(err)
	}
	stronger := mustNew(t, e, password.Params{Memory: 128, Time: 2, Threads: 1})
	if _, err := stronger.SignIn(ctx, password.SignInRequest{Email: "ana@example.com", Password: good, IP: ip}); err != nil {
		t.Fatal(err)
	}
	if phc := e.stored(t, id); !strings.Contains(phc, "m=128,t=2,p=1") {
		t.Fatalf("not rehashed: %q", phc)
	}
}

func mustNew(t *testing.T, e *env, p password.Params) *password.Flow {
	t.Helper()
	f, err := password.New(e.store, e.sessions, password.Config{Params: p, Admission: yodauth.AdmitAll, Now: e.clock.Now})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// racingPasswords sets a new password between the verification and the rehash, as a reset
// landing at that moment would.
type racingPasswords struct {
	store.Passwords
	once sync.Once
}

func (r *racingPasswords) Replace(ctx context.Context, id, old, phc string) (bool, error) {
	r.once.Do(func() { r.Passwords.Set(ctx, id, "$argon2id$reset") })
	return r.Passwords.Replace(ctx, id, old, phc)
}

func TestRehashNeverUndoesAReset(t *testing.T) {
	e := setup(t)
	h, _ := bcrypt.GenerateFromPassword([]byte(good), 4)
	id := e.subject(t, "ana@example.com", string(h))
	st := e.store
	st.Passwords = &racingPasswords{Passwords: e.store.Passwords}
	f, err := password.New(st, e.sessions, password.Config{Params: fast, Admission: yodauth.AdmitAll, Now: e.clock.Now})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.SignIn(ctx, password.SignInRequest{Email: "ana@example.com", Password: good, IP: ip}); err != nil {
		t.Fatal(err)
	}
	if phc := e.stored(t, id); phc != "$argon2id$reset" {
		t.Fatalf("rehash overwrote the reset: %q", phc)
	}
}

func TestBusy(t *testing.T) {
	e := setup(t, func(c *password.Config) { c.Concurrency = 1; c.Wait = time.Millisecond })
	e.subject(t, "ana@example.com", "")
	release := password.Hold(e.flow)
	_, err := e.signIn("ana@example.com", good)
	release()
	if !errors.Is(err, yodauth.ErrUnavailable) {
		t.Fatalf("with every slot taken: %v", err)
	}
	if _, err := e.signIn("ana@example.com", good); !errors.Is(err, yodauth.ErrInvalidCredentials) {
		t.Fatalf("after release: %v", err)
	}
}

func TestRateLimitIsTimeBased(t *testing.T) {
	e := setup(t, func(c *password.Config) { c.PerEmail = store.Rule{Limit: 3, Window: 15 * time.Minute} })
	id := e.subject(t, "ana@example.com", "")
	if err := e.flow.Set(ctx, yodauth.Principal{Subject: id, Kind: yodauth.KindSession, AuthenticatedAt: e.clock.Now()}, good); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		e.signIn("ana@example.com", "wrong")
	}
	if _, err := e.signIn("ana@example.com", good); !errors.Is(err, yodauth.ErrRateLimited) {
		t.Fatalf("fourth attempt: %v", err)
	}
	if _, err := e.signIn("ANA@example.com", good); !errors.Is(err, yodauth.ErrRateLimited) {
		t.Fatalf("the limit must key on the normalised address: %v", err)
	}
	e.clock.Advance(16 * time.Minute)
	if _, err := e.signIn("ana@example.com", good); err != nil {
		t.Fatalf("after the window: %v", err)
	}
}

func TestDisabledAndAdmission(t *testing.T) {
	e := setup(t)
	id := e.subject(t, "ana@example.com", "")
	if err := e.flow.Set(ctx, yodauth.Principal{Subject: id, Kind: yodauth.KindSession, AuthenticatedAt: e.clock.Now()}, good); err != nil {
		t.Fatal(err)
	}
	e.admit = yodauth.Deny
	if _, err := e.signIn("ana@example.com", good); !errors.Is(err, yodauth.ErrNotAdmitted) {
		t.Fatalf("denied: %v", err)
	}
	e.admit = yodauth.Allow
	if err := e.store.Identities.Disable(ctx, id, e.clock.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.signIn("ana@example.com", good); !errors.Is(err, yodauth.ErrDisabled) {
		t.Fatalf("disabled: %v", err)
	}
}

func TestSetNeedsRecentOwnSession(t *testing.T) {
	e := setup(t)
	id := e.subject(t, "ana@example.com", "")
	keep, _ := e.sessions.Issue(ctx, session.IssueRequest{Subject: id, Method: yodauth.MethodEmailLink, Transport: store.TransportBearer})
	other, _ := e.sessions.Issue(ctx, session.IssueRequest{Subject: id, Method: yodauth.MethodEmailLink, Transport: store.TransportBearer})
	p := yodauth.Principal{Subject: id, Kind: yodauth.KindSession, SessionID: keep.Row.ID, AuthenticatedAt: e.clock.Now()}

	assistant := yodauth.Principal{Subject: id, Kind: yodauth.KindOAuthAccess}
	if err := e.flow.Set(ctx, assistant, good); err == nil {
		t.Fatal("an assistant set a password")
	}
	e.clock.Advance(yodauth.DefaultStepUp + time.Second)
	if err := e.flow.Set(ctx, p, good); !errors.Is(err, yodauth.ErrStaleSignIn) {
		t.Fatalf("stale sign-in: %v", err)
	}
	p.AuthenticatedAt = e.clock.Now()
	if err := e.flow.Set(ctx, p, good); err != nil {
		t.Fatal(err)
	}
	if _, err := e.sessions.Resolve(ctx, other.Token); err == nil {
		t.Fatal("another session survived a password change")
	}
	if _, err := e.sessions.Resolve(ctx, keep.Token); err != nil {
		t.Fatalf("the caller's session ended: %v", err)
	}
}
