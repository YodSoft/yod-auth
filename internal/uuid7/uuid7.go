// Package uuid7 draws RFC 9562 version 7 UUIDs from an injected clock and randomness.
package uuid7

import (
	"encoding/hex"
	"io"
	"time"
)

// New returns a UUIDv7 string. Ids sort by creation time, which keeps database indexes compact.
func New(now time.Time, random io.Reader) (string, error) {
	var u [16]byte
	ms := uint64(now.UnixMilli())
	for i := 0; i < 6; i++ {
		u[i] = byte(ms >> (40 - 8*i))
	}
	if _, err := io.ReadFull(random, u[6:]); err != nil {
		return "", err
	}
	u[6] = 0x70 | u[6]&0x0f
	u[8] = 0x80 | u[8]&0x3f
	var b [36]byte
	hex.Encode(b[0:8], u[0:4])
	b[8] = '-'
	hex.Encode(b[9:13], u[4:6])
	b[13] = '-'
	hex.Encode(b[14:18], u[6:8])
	b[18] = '-'
	hex.Encode(b[19:23], u[8:10])
	b[23] = '-'
	hex.Encode(b[24:], u[10:])
	return string(b[:]), nil
}
