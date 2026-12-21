package yodauth

import (
	"errors"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	ok := map[string]string{
		"  Ana@Example.COM ":     "Ana@example.com",
		"a.b+tag@example.com":    "a.b+tag@example.com",
		"jose\u0301@example.com": "jos\u00e9@example.com", // NFC folds the combining accent
	}
	for in, want := range ok {
		got, err := NormalizeEmail(in)
		if err != nil || got != want {
			t.Errorf("NormalizeEmail(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{
		"", "ana", "@example.com", "ana@", "ana@localhost", "Ana <ana@example.com>",
		"ana@example.com (x)", "a na@example.com", "ana@exa mple.com",
	} {
		if _, err := NormalizeEmail(in); !errors.Is(err, ErrInvalidEmail) {
			t.Errorf("NormalizeEmail(%q) accepted", in)
		}
	}
}

func FuzzNormalizeEmail(f *testing.F) {
	f.Add("ana@example.com")
	f.Add("\"a b\"@example.com")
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

func TestErrorIsByReason(t *testing.T) {
	if !errors.Is(RateLimited(5), ErrRateLimited) {
		t.Fatal("RateLimited does not match ErrRateLimited")
	}
	if errors.Is(ErrLinkGone, ErrRateLimited) {
		t.Fatal("different reasons match")
	}
}
