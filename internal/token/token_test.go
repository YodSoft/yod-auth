package token

import (
	"bytes"
	"crypto/rand"
	"strings"
	"testing"
)

func TestNewRoundTrip(t *testing.T) {
	tok, h, err := New("abs", rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(tok, "abs_") || !Has(tok, "abs") || Has(tok, "abr") {
		t.Fatalf("bad token %q", tok)
	}
	if !bytes.Equal(h, Hash(tok)) {
		t.Fatal("hash mismatch")
	}
	if strings.Contains(LogID(tok), tok[4:]) {
		t.Fatal("LogID leaks the secret")
	}
}

func TestNewIsRandom(t *testing.T) {
	a, _, _ := New("abs", rand.Reader)
	b, _, _ := New("abs", rand.Reader)
	if a == b {
		t.Fatal("two tokens are equal")
	}
}

func TestNewRejectsBadPrefix(t *testing.T) {
	for _, p := range []string{"", "a", "AB", "a_b", "abcdefghijklmnopq"} {
		if _, _, err := New(p, rand.Reader); err == nil {
			t.Errorf("prefix %q accepted", p)
		}
	}
}

func TestNewFailsOnShortRandomness(t *testing.T) {
	if _, _, err := New("abs", bytes.NewReader(make([]byte, 31))); err == nil {
		t.Fatal("short read accepted")
	}
}

func TestPrefixRejectsNonCanonical(t *testing.T) {
	tok, _, _ := New("abs", bytes.NewReader(make([]byte, 32)))
	// The last base64 character carries 4 padding bits; 'B' sets one of them.
	bad := tok[:len(tok)-1] + "B"
	if _, err := Prefix(bad); err == nil {
		t.Fatal("non-canonical encoding accepted")
	}
}

func FuzzPrefix(f *testing.F) {
	tok, _, _ := New("abs", rand.Reader)
	f.Add(tok)
	f.Add("abs_")
	f.Add("_x")
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		p, err := Prefix(s)
		if err != nil {
			return
		}
		if !ValidPrefix(p) || !Has(s, p) || len(s) != len(p)+1+encodedLen {
			t.Fatalf("accepted %q with prefix %q", s, p)
		}
	})
}
