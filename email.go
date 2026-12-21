package yodauth

import (
	"net/mail"
	"strings"

	"golang.org/x/net/idna"
	"golang.org/x/text/unicode/norm"
)

// maxEmailLen is the longest address SMTP can carry (RFC 5321 path limit minus the brackets).
const maxEmailLen = 254

var domainProfile = idna.Lookup

// NormalizeEmail returns the canonical form of an address: trimmed, NFC, lowercased, domain in
// ASCII (IDNA). Lowercasing the local part departs from RFC 5321 but matches every mailbox
// provider in practice; two subjects for Ana@ and ana@ would be the worse failure. Products store
// this form too. Only a bare local@domain is accepted.
func NormalizeEmail(s string) (string, error) {
	s = strings.ToLower(norm.NFC.String(strings.TrimSpace(s)))
	if s == "" || len(s) > maxEmailLen*4 {
		return "", ErrInvalidEmail
	}
	at := strings.LastIndexByte(s, '@')
	if at <= 0 || at == len(s)-1 {
		return "", ErrInvalidEmail
	}
	local, domain := s[:at], s[at+1:]
	ascii, err := domainProfile.ToASCII(domain)
	if err != nil || !strings.Contains(ascii, ".") {
		return "", ErrInvalidEmail
	}
	s = local + "@" + ascii
	if len(s) > maxEmailLen || strings.ContainsAny(s, " \t\r\n<>()[]\\,;:\"") {
		return "", ErrInvalidEmail
	}
	// net/mail accepts display names, comments and quoted locals; insisting it round-trips to
	// the bare address keeps only plain addr-specs.
	a, err := mail.ParseAddress(s)
	if err != nil || a.Name != "" || a.Address != s {
		return "", ErrInvalidEmail
	}
	return s, nil
}

// MaskEmail shows enough of an address for its owner to recognise it and little for anyone
// else: "ana@example.com" becomes "a**@example.com".
func MaskEmail(email string) string {
	at := strings.LastIndexByte(email, '@')
	if at <= 0 {
		return "***"
	}
	r := []rune(email[:at])
	return string(r[0]) + strings.Repeat("*", max(len(r)-1, 2)) + email[at:]
}
