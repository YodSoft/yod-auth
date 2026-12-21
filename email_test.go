package yodauth

import (
	"errors"
	"testing"
	"time"
)

func TestNormalizeEmail(t *testing.T) {
	ok := map[string]string{
		"  Ana@Example.COM ":     "ana@example.com",
		"a.b+tag@example.com":    "a.b+tag@example.com",
		"jose\u0301@example.com": "jos\u00e9@example.com", // NFC folds the combining accent
		"ana@bücher.example":     "ana@xn--bcher-kva.example",
		"ana@BÜCHER.example":     "ana@xn--bcher-kva.example",
	}
	for in, want := range ok {
		got, err := NormalizeEmail(in)
		if err != nil || got != want {
			t.Errorf("NormalizeEmail(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{
		"", "ana", "@example.com", "ana@", "ana@localhost", "Ana <ana@example.com>",
		"ana@example.com (x)", "a na@example.com", "ana@exa mple.com", "\"a b\"@example.com",
		"ana@-bad-.example", "ana@example..com",
	} {
		if _, err := NormalizeEmail(in); !errors.Is(err, ErrInvalidEmail) {
			t.Errorf("NormalizeEmail(%q) accepted", in)
		}
	}
}

func FuzzNormalizeEmail(f *testing.F) {
	f.Add("ana@example.com")
	f.Add("\"a b\"@example.com")
	f.Add("ana@bücher.example")
	f.Fuzz(func(t *testing.T, s string) {
		n, err := NormalizeEmail(s)
		if err != nil {
			return
		}
		again, err := NormalizeEmail(n)
		if err != nil || again != n {
			t.Fatalf("not idempotent: %q -> %q -> %q, %v", s, n, again, err)
		}
	})
}

func TestMaskEmail(t *testing.T) {
	for in, want := range map[string]string{
		"ana@example.com": "a**@example.com",
		"a@example.com":   "a**@example.com",
		"jo@example.com":  "j**@example.com",
		"nope":            "***",
	} {
		if got := MaskEmail(in); got != want {
			t.Errorf("MaskEmail(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestErrorIsByReason(t *testing.T) {
	if !errors.Is(RateLimited(5), ErrRateLimited) {
		t.Fatal("RateLimited does not match ErrRateLimited")
	}
	if errors.Is(ErrLinkGone, ErrRateLimited) {
		t.Fatal("different reasons match")
	}
}

func TestRequireRecentSignIn(t *testing.T) {
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	p := Principal{Kind: KindSession, AuthenticatedAt: now.Add(-5 * time.Minute)}
	if err := RequireRecentSignIn(p, now, DefaultStepUp); err != nil {
		t.Fatal(err)
	}
	p.AuthenticatedAt = now.Add(-11 * time.Minute)
	if !errors.Is(RequireRecentSignIn(p, now, DefaultStepUp), ErrStaleSignIn) {
		t.Fatal("old sign-in passed")
	}
	// An assistant's token can never pass, whatever its fields say.
	a := Principal{Kind: KindOAuthAccess, AuthenticatedAt: now}
	if !errors.Is(RequireRecentSignIn(a, now, DefaultStepUp), ErrStaleSignIn) {
		t.Fatal("assistant passed step-up")
	}
}
