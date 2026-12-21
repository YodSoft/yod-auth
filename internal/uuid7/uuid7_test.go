package uuid7

import (
	"bytes"
	"crypto/rand"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	at := time.UnixMilli(0x0123456789ab)
	id, err := New(at, bytes.NewReader(bytes.Repeat([]byte{0xff}, 10)))
	if err != nil {
		t.Fatal(err)
	}
	if want := "01234567-89ab-7fff-bfff-ffffffffffff"; id != want {
		t.Fatalf("got %s, want %s", id, want)
	}
}

func TestSortsByTime(t *testing.T) {
	a, _ := New(time.UnixMilli(1000), rand.Reader)
	b, _ := New(time.UnixMilli(1001), rand.Reader)
	if !(a < b) {
		t.Fatalf("%s !< %s", a, b)
	}
}
