package password

import (
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

// Params are Argon2id's cost parameters. Memory is in KiB.
type Params struct {
	Memory  uint32
	Time    uint32
	Threads uint8
}

// DefaultParams is OWASP's minimum for Argon2id: 19 MiB, 2 passes, 1 lane.
var DefaultParams = Params{Memory: 19456, Time: 2, Threads: 1}

// DefaultCaps bound what a stored hash may ask for. A hash planted in the database cannot make one
// verification cost more than this.
var DefaultCaps = Params{Memory: 65536, Time: 10, Threads: 4}

const (
	saltLen = 16
	keyLen  = 32
	// argon2Prefix is the PHC identifier of the only algorithm new hashes use.
	argon2Prefix = "$argon2id$"
)

// errMalformed marks a stored hash the library cannot read. Sign-in treats it as no password.
var errMalformed = errors.New("password: malformed hash")

var b64 = base64.RawStdEncoding

// argonHash is a parsed $argon2id$ PHC string.
type argonHash struct {
	p    Params
	salt []byte
	key  []byte
}

func formatArgon(p Params, salt, key []byte) string {
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, p.Memory, p.Time, p.Threads, b64.EncodeToString(salt), b64.EncodeToString(key))
}

// parseArgon reads a PHC string and refuses parameters above caps before anything is computed.
func parseArgon(phc string, caps Params) (argonHash, error) {
	parts := strings.Split(phc, "$")
	// "", "argon2id", "v=19", "m=..,t=..,p=..", salt, key
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != "v=19" {
		return argonHash{}, errMalformed
	}
	var h argonHash
	seen := 0
	for _, kv := range strings.Split(parts[3], ",") {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return argonHash{}, errMalformed
		}
		n, err := strconv.ParseUint(v, 10, 32)
		if err != nil || n == 0 || v != strconv.FormatUint(n, 10) {
			return argonHash{}, errMalformed
		}
		bit := map[string]int{"m": 1, "t": 2, "p": 4}[k]
		if bit == 0 || seen&bit != 0 {
			return argonHash{}, errMalformed
		}
		seen |= bit
		switch k {
		case "m":
			h.p.Memory = uint32(n)
		case "t":
			h.p.Time = uint32(n)
		case "p":
			if n > 255 {
				return argonHash{}, errMalformed
			}
			h.p.Threads = uint8(n)
		}
	}
	if seen != 7 {
		return argonHash{}, errMalformed
	}
	if h.p.Memory > caps.Memory || h.p.Time > caps.Time || h.p.Threads > caps.Threads || h.p.Memory < 8*uint32(h.p.Threads) {
		return argonHash{}, fmt.Errorf("%w: parameters above the caps", errMalformed)
	}
	var err error
	if h.salt, err = b64.DecodeString(parts[4]); err != nil || len(h.salt) < 8 || len(h.salt) > 64 {
		return argonHash{}, errMalformed
	}
	if h.key, err = b64.DecodeString(parts[5]); err != nil || len(h.key) < 16 || len(h.key) > 64 {
		return argonHash{}, errMalformed
	}
	return h, nil
}

func (h argonHash) verify(pw []byte) bool {
	got := argon2.IDKey(pw, h.salt, h.p.Time, h.p.Memory, h.p.Threads, uint32(len(h.key)))
	return subtle.ConstantTimeCompare(got, h.key) == 1
}

func newArgon(pw []byte, p Params, random io.Reader) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := io.ReadFull(random, salt); err != nil {
		return "", err
	}
	return formatArgon(p, salt, argon2.IDKey(pw, salt, p.Time, p.Memory, p.Threads, keyLen)), nil
}

// below reports whether h is weaker than the policy in any parameter.
func (h argonHash) below(p Params) bool {
	return h.p.Memory < p.Memory || h.p.Time < p.Time || h.p.Threads < p.Threads || len(h.key) < keyLen
}

// LegacyVerifier checks hashes imported from another system. Verify gets the password exactly as
// the person typed it, because that is what the old system hashed. A legacy hash is replaced by
// Argon2id at the first successful sign-in.
type LegacyVerifier interface {
	// Prefixes are the PHC prefixes it reads, e.g. "$2b$".
	Prefixes() []string
	// Verify reports whether raw matches. An error means the hash is unusable, not a mismatch.
	Verify(phc string, raw []byte) (bool, error)
}

// Bcrypt verifies bcrypt hashes, as Supabase and many others store them. MaxCost caps the cost a
// stored hash may ask for (default 13).
type Bcrypt struct{ MaxCost int }

// Prefixes are $2a$, $2b$ and $2y$. $2x$ marks hashes from a broken implementation and is not
// read.
func (Bcrypt) Prefixes() []string { return []string{"$2a$", "$2b$", "$2y$"} }

// Verify checks raw against a bcrypt hash.
func (b Bcrypt) Verify(phc string, raw []byte) (bool, error) {
	maxCost := b.MaxCost
	if maxCost == 0 {
		maxCost = 13
	}
	cost, err := bcrypt.Cost([]byte(phc))
	if err != nil {
		return false, errMalformed
	}
	if cost > maxCost {
		return false, fmt.Errorf("%w: bcrypt cost %d above the cap", errMalformed, cost)
	}
	// bcrypt reads only the first 72 bytes; a longer input would match on its prefix alone.
	if len(raw) > 72 {
		return false, nil
	}
	switch err := bcrypt.CompareHashAndPassword([]byte(phc), raw); {
	case err == nil:
		return true, nil
	case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword):
		return false, nil
	default:
		return false, errMalformed
	}
}
