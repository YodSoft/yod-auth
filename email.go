package yodauth

import (
	"net/mail"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// maxEmailLen is the longest address SMTP can carry (RFC 5321 path limit minus the brackets).
const maxEmailLen = 254

// NormalizeEmail returns the canonical form of an address: trimmed, NFC, domain lowercased. The
// local part keeps its case, because RFC 5321 lets a server treat it as case-sensitive; two
// addresses that differ only there are two subjects.
func NormalizeEmail(s string) (string, error) {
	s = norm.NFC.String(strings.TrimSpace(s))
	if s == "" || len(s) > maxEmailLen {
		return "", ErrInvalidEmail
	}
	at := strings.LastIndexByte(s, '@')
	if at <= 0 || at == len(s)-1 {
		return "", ErrInvalidEmail
	}
	local, domain := s[:at], strings.ToLower(s[at+1:])
	s = local + "@" + domain
	// net/mail accepts display names and comments; insisting it round-trips to the bare address
	// keeps only plain addr-specs.
	a, err := mail.ParseAddress(s)
	if err != nil || a.Name != "" || a.Address != s {
		return "", ErrInvalidEmail
	}
	if !strings.Contains(domain, ".") || strings.ContainsAny(s, " \t\r\n<>") {
		return "", ErrInvalidEmail
	}
	return s, nil
}
