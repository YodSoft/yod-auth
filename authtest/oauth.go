package authtest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/YodSoft/yod-auth/store"
)

func hashOf(n int) []byte {
	h := make([]byte, 32)
	h[0], h[1], h[31] = byte(n>>8), byte(n), 0xA0
	return h
}

func grant(id, subject string, at time.Time) store.GrantRow {
	return store.GrantRow{
		ID: id, SubjectID: subject, ClientID: "https://client.example.net/meta.json",
		Resource: "https://api.example.com/mcp", Scopes: []string{"read", "operate"},
		CreatedAt: at, LastUsedAt: at,
	}
}

func tok(n int, grantID string, exp time.Time) store.TokenRow {
	return store.TokenRow{Hash: hashOf(n), GrantID: grantID, ExpiresAt: exp}
}

func rotation(g store.GrantRow, access, refresh int, at time.Time) store.RotationRow {
	return store.RotationRow{
		ClientID: g.ClientID, Resource: g.Resource,
		Access:  tok(access, g.ID, at.Add(time.Hour)),
		Refresh: tok(refresh, g.ID, at.Add(30*24*time.Hour)),
		Sealed:  fmt.Appendf(nil, "sealed-%d", refresh), At: at,
	}
}

// OAuthGrants checks assistants' grants and the refresh rotation that mcpoauth relies on. Run
// skips it for a store without OAuthGrants.
func OAuthGrants(t *testing.T, f Factory) {
	ctx := context.Background()

	start := func(t *testing.T) (store.Store, *Clock, store.GrantRow) {
		t.Helper()
		s, c := setup(t, f)
		if s.OAuthGrants == nil {
			t.Skip("store has no OAuthGrants")
		}
		newSubject(t, s, "id-1", "ana@example.com", c.Now())
		g := grant("g1", "id-1", c.Now())
		must(t, s.OAuthGrants.Create(ctx, g, tok(1, "g1", c.Now().Add(time.Hour)), tok(2, "g1", c.Now().Add(30*24*time.Hour))))
		return s, c, g
	}

	t.Run("CreateAndLookup", func(t *testing.T) {
		s, c, g := start(t)
		a, got, err := s.OAuthGrants.ByAccessHash(ctx, hashOf(1))
		must(t, err)
		if a == nil || got == nil || a.GrantID != "g1" || !a.ExpiresAt.Equal(c.Now().Add(time.Hour)) {
			t.Fatalf("got %+v %+v", a, got)
		}
		if got.SubjectID != g.SubjectID || got.ClientID != g.ClientID || got.Resource != g.Resource ||
			!slices.Equal(got.Scopes, g.Scopes) || !got.CreatedAt.Equal(g.CreatedAt) || got.Revoked() {
			t.Fatalf("grant %+v, want %+v", got, g)
		}
		if a, g, _ := s.OAuthGrants.ByAccessHash(ctx, hashOf(2)); a != nil || g != nil {
			t.Error("a refresh token resolves as an access token")
		}
		if a, g, _ := s.OAuthGrants.ByAccessHash(ctx, hashOf(99)); a != nil || g != nil {
			t.Error("unknown hash resolves")
		}
		list, err := s.OAuthGrants.ListFor(ctx, "id-1")
		must(t, err)
		if len(list) != 1 || list[0].ID != "g1" {
			t.Fatalf("ListFor = %+v", list)
		}
	})

	t.Run("CreateChecks", func(t *testing.T) {
		s, c, _ := start(t)
		exp := c.Now().Add(time.Hour)
		if err := s.OAuthGrants.Create(ctx, grant("g1", "id-1", c.Now()), tok(10, "g1", exp), tok(11, "g1", exp)); !errors.Is(err, store.ErrExists) {
			t.Errorf("duplicate grant id: %v", err)
		}
		if err := s.OAuthGrants.Create(ctx, grant("g2", "id-1", c.Now()), tok(1, "g2", exp), tok(12, "g2", exp)); !errors.Is(err, store.ErrExists) {
			t.Errorf("duplicate token hash: %v", err)
		}
		if err := s.OAuthGrants.Create(ctx, grant("g3", "nobody", c.Now()), tok(13, "g3", exp), tok(14, "g3", exp)); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("grant for an absent subject: %v", err)
		}
	})

	t.Run("AccessExpires", func(t *testing.T) {
		s, c, _ := start(t)
		c.Advance(time.Hour)
		if a, g, _ := s.OAuthGrants.ByAccessHash(ctx, hashOf(1)); a != nil || g != nil {
			t.Error("expired access token resolves")
		}
	})

	t.Run("RotateOnce", func(t *testing.T) {
		s, c, g := start(t)
		c.Advance(time.Minute)
		r, err := s.OAuthGrants.Rotate(ctx, hashOf(2), rotation(g, 3, 4, c.Now()))
		must(t, err)
		if r.Outcome != store.RotateRotated || r.Grant.ID != "g1" || !r.Grant.LastUsedAt.Equal(c.Now()) {
			t.Fatalf("first rotate: %+v", r)
		}
		if a, _, _ := s.OAuthGrants.ByAccessHash(ctx, hashOf(3)); a == nil {
			t.Error("new access token missing")
		}
		list, _ := s.OAuthGrants.ListFor(ctx, "id-1")
		if len(list) != 1 || !list[0].LastUsedAt.Equal(c.Now()) {
			t.Errorf("LastUsedAt not stored: %+v", list)
		}
		used := c.Now()
		c.Advance(10 * time.Second)
		r, err = s.OAuthGrants.Rotate(ctx, hashOf(2), rotation(g, 5, 6, c.Now()))
		must(t, err)
		if r.Outcome != store.RotateReused || !r.UsedAt.Equal(used) || string(r.Sealed) != "sealed-4" {
			t.Fatalf("second rotate: %+v", r)
		}
		if a, _, _ := s.OAuthGrants.ByAccessHash(ctx, hashOf(5)); a != nil {
			t.Error("a reused refresh stored a new pair")
		}
		r, err = s.OAuthGrants.Rotate(ctx, hashOf(4), rotation(g, 7, 8, c.Now()))
		must(t, err)
		if r.Outcome != store.RotateRotated {
			t.Fatalf("the new refresh token: %+v", r)
		}
	})

	t.Run("RotateMismatchWritesNothing", func(t *testing.T) {
		s, c, g := start(t)
		next := rotation(g, 3, 4, c.Now())
		next.ClientID = "https://other.example.net/meta.json"
		r, err := s.OAuthGrants.Rotate(ctx, hashOf(2), next)
		must(t, err)
		if r.Outcome != store.RotateMismatch || r.Grant.ClientID != g.ClientID {
			t.Fatalf("client mismatch: %+v", r)
		}
		next = rotation(g, 3, 4, c.Now())
		next.Resource = "https://api.example.com/other"
		if r, _ := s.OAuthGrants.Rotate(ctx, hashOf(2), next); r.Outcome != store.RotateMismatch {
			t.Fatalf("resource mismatch: %+v", r)
		}
		if a, _, _ := s.OAuthGrants.ByAccessHash(ctx, hashOf(3)); a != nil {
			t.Error("a mismatch stored a new pair")
		}
		if r, _ := s.OAuthGrants.Rotate(ctx, hashOf(2), rotation(g, 3, 4, c.Now())); r.Outcome != store.RotateRotated {
			t.Fatalf("a mismatch spent the token: %+v", r)
		}
	})

	t.Run("RotateNotFound", func(t *testing.T) {
		s, c, g := start(t)
		for name, h := range map[string][]byte{"unknown": hashOf(99), "access token": hashOf(1)} {
			if r, _ := s.OAuthGrants.Rotate(ctx, h, rotation(g, 3, 4, c.Now())); r.Outcome != store.RotateNotFound {
				t.Errorf("%s: %+v", name, r)
			}
		}
		c.Advance(30 * 24 * time.Hour)
		if r, _ := s.OAuthGrants.Rotate(ctx, hashOf(2), rotation(g, 3, 4, c.Now())); r.Outcome != store.RotateNotFound {
			t.Errorf("expired refresh token: %+v", r)
		}
	})

	t.Run("ConcurrentRotateRotatesOnce", func(t *testing.T) {
		s, c, g := start(t)
		for round := range 20 {
			old := 2
			if round > 0 {
				old = 1000 + round
				exp := c.Now().Add(time.Hour)
				id := fmt.Sprint("g-r", round)
				must(t, s.OAuthGrants.Create(ctx, grant(id, "id-1", c.Now()), tok(2000+round, id, exp), tok(old, id, exp)))
				g = grant(id, "id-1", c.Now())
			}
			results := make([]store.RotateResult, 8)
			var wg sync.WaitGroup
			begin := make(chan struct{})
			for i := range results {
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-begin
					n := 10000 + round*100 + i*2
					r, err := s.OAuthGrants.Rotate(ctx, hashOf(old), rotation(g, n, n+1, c.Now()))
					if err != nil {
						t.Error(err)
					}
					results[i] = r
				}()
			}
			close(begin)
			wg.Wait()
			var won []byte
			rotated := 0
			for _, r := range results {
				if r.Outcome == store.RotateRotated {
					rotated++
				}
			}
			if rotated != 1 {
				t.Fatalf("round %d: %d concurrent Rotates rotated", round, rotated)
			}
			for i, r := range results {
				if r.Outcome == store.RotateRotated {
					won = []byte(fmt.Sprintf("sealed-%d", 10000+round*100+i*2+1))
				}
			}
			for _, r := range results {
				if r.Outcome == store.RotateReused && !bytes.Equal(r.Sealed, won) {
					t.Fatalf("round %d: a loser saw %q, the winner sealed %q", round, r.Sealed, won)
				}
			}
		}
	})

	t.Run("RevokeIsScopedAndFinal", func(t *testing.T) {
		s, c, g := start(t)
		newSubject(t, s, "id-2", "bob@example.com", c.Now())
		if ok, err := s.OAuthGrants.Revoke(ctx, "id-2", "g1", "user", c.Now()); err != nil || ok {
			t.Fatalf("another subject revoked the grant: %v %v", ok, err)
		}
		if ok, err := s.OAuthGrants.Revoke(ctx, "id-1", "g1", "user", c.Now()); err != nil || !ok {
			t.Fatalf("Revoke = %v %v", ok, err)
		}
		if ok, _ := s.OAuthGrants.Revoke(ctx, "id-1", "g1", "user", c.Now()); ok {
			t.Error("revoked twice")
		}
		_, got, _ := s.OAuthGrants.ByAccessHash(ctx, hashOf(1))
		if got == nil || !got.Revoked() || got.RevokedReason != "user" {
			t.Errorf("access token's grant after revoke: %+v", got)
		}
		if r, _ := s.OAuthGrants.Rotate(ctx, hashOf(2), rotation(g, 3, 4, c.Now())); r.Outcome != store.RotateNotFound {
			t.Errorf("refresh on a revoked grant: %+v", r)
		}
		if list, _ := s.OAuthGrants.ListFor(ctx, "id-1"); len(list) != 0 {
			t.Errorf("revoked grant listed: %+v", list)
		}
	})

	t.Run("RevokeAllFor", func(t *testing.T) {
		s, c, _ := start(t)
		exp := c.Now().Add(time.Hour)
		must(t, s.OAuthGrants.Create(ctx, grant("g2", "id-1", c.Now()), tok(3, "g2", exp), tok(4, "g2", exp)))
		newSubject(t, s, "id-2", "bob@example.com", c.Now())
		must(t, s.OAuthGrants.Create(ctx, grant("g3", "id-2", c.Now()), tok(5, "g3", exp), tok(6, "g3", exp)))
		n, err := s.OAuthGrants.RevokeAllFor(ctx, "id-1", "revoke_all", c.Now())
		must(t, err)
		if n != 2 {
			t.Errorf("RevokeAllFor = %d", n)
		}
		if n, _ := s.OAuthGrants.RevokeAllFor(ctx, "id-1", "revoke_all", c.Now()); n != 0 {
			t.Errorf("second RevokeAllFor = %d", n)
		}
		if list, _ := s.OAuthGrants.ListFor(ctx, "id-2"); len(list) != 1 {
			t.Error("another subject's grant revoked")
		}
	})

	t.Run("DeleteSubjectRemovesGrants", func(t *testing.T) {
		s, c, g := start(t)
		must(t, s.Identities.Delete(ctx, "id-1"))
		if a, gr, _ := s.OAuthGrants.ByAccessHash(ctx, hashOf(1)); a != nil || gr != nil {
			t.Error("access token survived its subject")
		}
		if r, _ := s.OAuthGrants.Rotate(ctx, hashOf(2), rotation(g, 3, 4, c.Now())); r.Outcome != store.RotateNotFound {
			t.Errorf("refresh token survived its subject: %+v", r)
		}
	})

	t.Run("RotateRollsBackWithTx", func(t *testing.T) {
		s, c, g := start(t)
		boom := errors.New("boom")
		err := s.Tx.InTx(ctx, func(ctx context.Context) error {
			if r, err := s.OAuthGrants.Rotate(ctx, hashOf(2), rotation(g, 3, 4, c.Now())); err != nil || r.Outcome != store.RotateRotated {
				t.Fatalf("rotate in tx: %+v %v", r, err)
			}
			if _, err := s.OAuthGrants.RevokeAllFor(ctx, "id-1", "x", c.Now()); err != nil {
				t.Fatal(err)
			}
			return boom
		})
		if !errors.Is(err, boom) {
			t.Fatal(err)
		}
		if r, _ := s.OAuthGrants.Rotate(ctx, hashOf(2), rotation(g, 3, 4, c.Now())); r.Outcome != store.RotateRotated {
			t.Errorf("rotation survived the rollback: %+v", r)
		}
	})
}

// ExternalTokens checks the store of providers' tokens. Run skips it for a store without
// ExternalTokens.
func ExternalTokens(t *testing.T, f Factory) {
	ctx := context.Background()
	const apple = "https://appleid.apple.com"
	t.Run("PutGetDelete", func(t *testing.T) {
		s, c := setup(t, f)
		if s.ExternalTokens == nil {
			t.Skip("store has no ExternalTokens")
		}
		newSubject(t, s, "id-1", "ana@example.com", c.Now())
		newSubject(t, s, "id-2", "bob@example.com", c.Now())
		if got, err := s.ExternalTokens.Get(ctx, "id-1", apple); err != nil || got != nil {
			t.Fatalf("absent: %q %v", got, err)
		}
		must(t, s.ExternalTokens.Put(ctx, "id-1", apple, []byte("one")))
		must(t, s.ExternalTokens.Put(ctx, "id-1", apple, []byte("two")))
		must(t, s.ExternalTokens.Put(ctx, "id-2", apple, []byte("bob")))
		if got, _ := s.ExternalTokens.Get(ctx, "id-1", apple); string(got) != "two" {
			t.Errorf("Put does not replace: %q", got)
		}
		if got, _ := s.ExternalTokens.Get(ctx, "id-1", "https://other.example"); got != nil {
			t.Error("issuer ignored")
		}
		if err := s.ExternalTokens.Put(ctx, "nobody", apple, []byte("x")); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("token for an absent subject: %v", err)
		}
		must(t, s.ExternalTokens.Delete(ctx, "id-1", apple))
		must(t, s.ExternalTokens.Delete(ctx, "id-1", apple))
		if got, _ := s.ExternalTokens.Get(ctx, "id-1", apple); got != nil {
			t.Error("deleted token remains")
		}
		must(t, s.Identities.Delete(ctx, "id-2"))
		if got, _ := s.ExternalTokens.Get(ctx, "id-2", apple); got != nil {
			t.Error("token survived its subject")
		}
	})
}
