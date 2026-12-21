// Package token makes and recognises the library's bearer secrets: <prefix>_<base64url(32 bytes)>.
package token

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
)

// secretBytes gives 256 bits: enough that a fast hash is the right storage (a slow one would only
// hand attackers a denial-of-service lever).
const secretBytes = 32

var encodedLen = base64.RawURLEncoding.EncodedLen(secretBytes)

// ValidPrefix reports whether p can prefix a token: 2 to 16 lowercase letters or digits, so it
// never collides with the separator and stays greppable by secret scanners.
func ValidPrefix(p string) bool {
	if len(p) < 2 || len(p) > 16 {
		return false
	}
	for _, c := range p {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

// New draws a token with the given prefix and returns it with its storage hash.
func New(prefix string, random io.Reader) (string, []byte, error) {
	if !ValidPrefix(prefix) {
		return "", nil, fmt.Errorf("token: invalid prefix %q", prefix)
	}
	b := make([]byte, secretBytes)
	if _, err := io.ReadFull(random, b); err != nil {
		return "", nil, fmt.Errorf("token: reading randomness: %w", err)
	}
	t := prefix + "_" + base64.RawURLEncoding.EncodeToString(b)
	return t, Hash(t), nil
}

// Hash is what stores keep: SHA-256 of the whole token, prefix included, so a hash of one kind
// can never be presented as another.
func Hash(t string) []byte {
	h := sha256.Sum256([]byte(t))
	return h[:]
}

// ErrMalformed is returned by Parse for anything that is not a well-formed token.
var ErrMalformed = errors.New("token: malformed")

// Prefix returns the prefix of a well-formed token.
func Prefix(t string) (string, error) {
	p, body, ok := strings.Cut(t, "_")
	if !ok || !ValidPrefix(p) || len(body) != encodedLen {
		return "", ErrMalformed
	}
	b, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil || len(b) != secretBytes {
		return "", ErrMalformed
	}
	// Reject non-canonical encodings (trailing bits set) so one secret has exactly one spelling.
	if base64.RawURLEncoding.EncodeToString(b) != body {
		return "", ErrMalformed
	}
	return p, nil
}

// Has reports whether t is a well-formed token with the given prefix.
func Has(t, prefix string) bool {
	p, err := Prefix(t)
	return err == nil && p == prefix
}

// LogID is what logs may carry about a token: its prefix and the first 8 hex chars of its hash.
func LogID(t string) string {
	p, err := Prefix(t)
	if err != nil {
		p = "?"
	}
	return p + ":" + hex.EncodeToString(Hash(t))[:8]
}
