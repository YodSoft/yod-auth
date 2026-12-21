// Package authtest is the conformance suite for store.Store implementations. Every invariant the
// library relies on from storage has a test here; a product runs the suite against its own
// implementation:
//
//	func TestStore(t *testing.T) {
//		authtest.Run(t, func(t *testing.T, now func() time.Time) store.Store {
//			return mystore.New(testDB(t), now)
//		})
//	}
//
// The store must take time from now for TTLs and rate windows; that is how the suite tests expiry
// without sleeping. Each call must return an empty store.
package authtest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	yodauth "github.com/YodSoft/yod-auth"
	"github.com/YodSoft/yod-auth/store"
)

// Factory returns a fresh, empty store whose clock is now.
type Factory func(t *testing.T, now func() time.Time) store.Store

// Run runs the whole suite.
func Run(t *testing.T, f Factory) {
	t.Run("Identities", func(t *testing.T) { Identities(t, f) })
	t.Run("Sessions", func(t *testing.T) { Sessions(t, f) })
	t.Run("Ephemeral", func(t *testing.T) { Ephemeral(t, f) })
	t.Run("Limiter", func(t *testing.T) { Limiter(t, f) })
}

func setup(t *testing.T, f Factory) (store.Store, *Clock) {
	t.Helper()
	c := NewClock()
	return f(t, c.Now), c
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newSubject(t *testing.T, s store.Store, id, email string, at time.Time) yodauth.Subject {
	t.Helper()
	sub, err := s.Identities.Create(context.Background(), yodauth.NewSubject{ID: id, Email: email, CreatedAt: at})
	must(t, err)
	return sub
}

// Identities checks subject storage.
func Identities(t *testing.T, f Factory) {
	ctx := context.Background()

	t.Run("CreateAndLookup", func(t *testing.T) {
		s, c := setup(t, f)
		created := newSubject(t, s, "id-1", "ana@example.com", c.Now())
		if created.ID != "id-1" || created.Email != "ana@example.com" || created.EmailVerified() {
			t.Fatalf("Create returned %+v", created)
		}
		for name, get := range map[string]func() (*yodauth.Subject, error){
			"ByID":    func() (*yodauth.Subject, error) { return s.Identities.ByID(ctx, "id-1") },
			"ByEmail": func() (*yodauth.Subject, error) { return s.Identities.ByEmail(ctx, "ana@example.com") },
		} {
			got, err := get()
			must(t, err)
			if got == nil || got.ID != "id-1" || !got.CreatedAt.Equal(c.Now()) {
				t.Errorf("%s returned %+v", name, got)
			}
		}
	})

	t.Run("AbsentIsNilNil", func(t *testing.T) {
		s, _ := setup(t, f)
		for name, get := range map[string]func() (*yodauth.Subject, error){
			"ByID":       func() (*yodauth.Subject, error) { return s.Identities.ByID(ctx, "nobody") },
			"ByEmail":    func() (*yodauth.Subject, error) { return s.Identities.ByEmail(ctx, "nobody@example.com") },
			"ByExternal": func() (*yodauth.Subject, error) { return s.Identities.ByExternal(ctx, "https://idp.example.com", "x") },
		} {
			got, err := get()
			if got != nil || err != nil {
				t.Errorf("%s = %+v, %v; want nil, nil", name, got, err)
			}
		}
	})

	t.Run("DuplicateIDOrEmailIsErrExists", func(t *testing.T) {
		s, c := setup(t, f)
		newSubject(t, s, "id-1", "ana@example.com", c.Now())
		_, err := s.Identities.Create(ctx, yodauth.NewSubject{ID: "id-1", Email: "other@example.com"})
		if !errors.Is(err, store.ErrExists) {
			t.Errorf("duplicate id: %v", err)
		}
		_, err = s.Identities.Create(ctx, yodauth.NewSubject{ID: "id-2", Email: "ana@example.com"})
		if !errors.Is(err, store.ErrExists) {
			t.Errorf("duplicate e-mail: %v", err)
		}
	})

	t.Run("ManySubjectsWithoutEmail", func(t *testing.T) {
		s, c := setup(t, f)
		newSubject(t, s, "id-1", "", c.Now())
		newSubject(t, s, "id-2", "", c.Now())
	})

	t.Run("ConcurrentCreateOneEmail", func(t *testing.T) {
		s, c := setup(t, f)
		var wins atomic.Int32
		var wg sync.WaitGroup
		for i := range 16 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, err := s.Identities.Create(ctx, yodauth.NewSubject{ID: fmt.Sprint("id-", i), Email: "race@example.com", CreatedAt: c.Now()})
				if err == nil {
					wins.Add(1)
				} else if !errors.Is(err, store.ErrExists) {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
		if wins.Load() != 1 {
			t.Fatalf("%d creates of one e-mail succeeded", wins.Load())
		}
	})

	t.Run("External", func(t *testing.T) {
		s, c := setup(t, f)
		newSubject(t, s, "id-1", "", c.Now())
		newSubject(t, s, "id-2", "", c.Now())
		must(t, s.Identities.LinkExternal(ctx, "id-1", "https://idp.example.com", "123"))
		got, err := s.Identities.ByExternal(ctx, "https://idp.example.com", "123")
		must(t, err)
		if got == nil || got.ID != "id-1" {
			t.Fatalf("ByExternal = %+v", got)
		}
		if err := s.Identities.LinkExternal(ctx, "id-2", "https://idp.example.com", "123"); !errors.Is(err, store.ErrExists) {
			t.Errorf("relinking a pair: %v", err)
		}
		// The same sub at another issuer is another identity.
		must(t, s.Identities.LinkExternal(ctx, "id-2", "https://other.example.com", "123"))
	})

	t.Run("SetEmail", func(t *testing.T) {
		s, c := setup(t, f)
		newSubject(t, s, "id-1", "old@example.com", c.Now())
		newSubject(t, s, "id-2", "taken@example.com", c.Now())
		if err := s.Identities.SetEmail(ctx, "id-1", "taken@example.com", c.Now()); !errors.Is(err, store.ErrExists) {
			t.Errorf("taking another subject's e-mail: %v", err)
		}
		must(t, s.Identities.SetEmail(ctx, "id-1", "new@example.com", c.Now()))
		if got, _ := s.Identities.ByEmail(ctx, "old@example.com"); got != nil {
			t.Error("old e-mail still resolves")
		}
		got, _ := s.Identities.ByEmail(ctx, "new@example.com")
		if got == nil || got.ID != "id-1" || !got.EmailVerifiedAt.Equal(c.Now()) {
			t.Errorf("new e-mail resolves to %+v", got)
		}
		// The released address is free again.
		newSubject(t, s, "id-3", "old@example.com", c.Now())
		if err := s.Identities.SetEmail(ctx, "nobody", "x@example.com", c.Now()); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("SetEmail on a missing subject: %v", err)
		}
	})

	t.Run("VerifyAndDisable", func(t *testing.T) {
		s, c := setup(t, f)
		newSubject(t, s, "id-1", "ana@example.com", c.Now())
		c.Advance(time.Minute)
		must(t, s.Identities.SetEmailVerified(ctx, "id-1", c.Now()))
		c.Advance(time.Minute)
		must(t, s.Identities.Disable(ctx, "id-1", c.Now()))
		got, _ := s.Identities.ByID(ctx, "id-1")
		if got == nil || !got.EmailVerifiedAt.Equal(c.Now().Add(-time.Minute)) || !got.DisabledAt.Equal(c.Now()) {
			t.Fatalf("got %+v", got)
		}
		if got, _ := s.Identities.ByEmail(ctx, "ana@example.com"); got == nil || !got.Disabled() {
			t.Error("disabled subject must still be returned, with DisabledAt set")
		}
		if err := s.Identities.Disable(ctx, "nobody", c.Now()); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("Disable on a missing subject: %v", err)
		}
		if err := s.Identities.SetEmailVerified(ctx, "nobody", c.Now()); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("SetEmailVerified on a missing subject: %v", err)
		}
	})
}

func row(id, subject string, hash byte, at time.Time) store.SessionRow {
	return store.SessionRow{
		ID: id, Hash: bytes.Repeat([]byte{hash}, 32), SubjectID: subject, Method: yodauth.MethodEmailLink,
		CreatedAt: at, AuthenticatedAt: at, LastSeenAt: at, UserAgent: "test",
	}
}

// Sessions checks session storage.
func Sessions(t *testing.T, f Factory) {
	ctx := context.Background()

	t.Run("InsertAndLookup", func(t *testing.T) {
		s, c := setup(t, f)
		r := row("s1", "id-1", 1, c.Now())
		must(t, s.Sessions.Insert(ctx, r))
		got, err := s.Sessions.ByHash(ctx, r.Hash)
		must(t, err)
		if got == nil || got.ID != "s1" || got.SubjectID != "id-1" || got.Method != r.Method ||
			!got.CreatedAt.Equal(r.CreatedAt) || !got.AuthenticatedAt.Equal(r.AuthenticatedAt) ||
			!got.LastSeenAt.Equal(r.LastSeenAt) || got.UserAgent != "test" || !bytes.Equal(got.Hash, r.Hash) {
			t.Fatalf("ByHash = %+v", got)
		}
		if got, err := s.Sessions.ByHash(ctx, bytes.Repeat([]byte{9}, 32)); got != nil || err != nil {
			t.Errorf("absent hash = %+v, %v", got, err)
		}
	})

	t.Run("DuplicateIsErrExists", func(t *testing.T) {
		s, c := setup(t, f)
		must(t, s.Sessions.Insert(ctx, row("s1", "id-1", 1, c.Now())))
		if err := s.Sessions.Insert(ctx, row("s2", "id-1", 1, c.Now())); !errors.Is(err, store.ErrExists) {
			t.Errorf("duplicate hash: %v", err)
		}
		if err := s.Sessions.Insert(ctx, row("s1", "id-1", 2, c.Now())); !errors.Is(err, store.ErrExists) {
			t.Errorf("duplicate id: %v", err)
		}
	})

	t.Run("Touch", func(t *testing.T) {
		s, c := setup(t, f)
		r := row("s1", "id-1", 1, c.Now())
		must(t, s.Sessions.Insert(ctx, r))
		c.Advance(time.Hour)
		must(t, s.Sessions.Touch(ctx, r.Hash, c.Now()))
		got, _ := s.Sessions.ByHash(ctx, r.Hash)
		if got == nil || !got.LastSeenAt.Equal(c.Now()) || !got.CreatedAt.Equal(r.CreatedAt) {
			t.Fatalf("after Touch: %+v", got)
		}
		must(t, s.Sessions.Touch(ctx, bytes.Repeat([]byte{9}, 32), c.Now()))
		if got, _ := s.Sessions.ByHash(ctx, bytes.Repeat([]byte{9}, 32)); got != nil {
			t.Fatal("Touch created a row")
		}
	})

	t.Run("Delete", func(t *testing.T) {
		s, c := setup(t, f)
		r := row("s1", "id-1", 1, c.Now())
		must(t, s.Sessions.Insert(ctx, r))
		ok, err := s.Sessions.Delete(ctx, r.Hash)
		must(t, err)
		if !ok {
			t.Error("Delete of a present row reported false")
		}
		if got, _ := s.Sessions.ByHash(ctx, r.Hash); got != nil {
			t.Fatal("row survived Delete")
		}
		if ok, _ := s.Sessions.Delete(ctx, r.Hash); ok {
			t.Error("Delete of an absent row reported true")
		}
	})

	t.Run("DeleteAllForAndList", func(t *testing.T) {
		s, c := setup(t, f)
		for i, sub := range []string{"id-1", "id-1", "id-1", "id-2"} {
			must(t, s.Sessions.Insert(ctx, row(fmt.Sprint("s", i), sub, byte(i+1), c.Now())))
		}
		list, err := s.Sessions.ListFor(ctx, "id-1")
		must(t, err)
		ids := []string{}
		for _, r := range list {
			ids = append(ids, r.ID)
		}
		sort.Strings(ids)
		if fmt.Sprint(ids) != "[s0 s1 s2]" {
			t.Fatalf("ListFor = %v", ids)
		}
		n, err := s.Sessions.DeleteAllFor(ctx, "id-1", bytes.Repeat([]byte{2}, 32))
		must(t, err)
		if n != 2 {
			t.Errorf("DeleteAllFor removed %d, want 2", n)
		}
		if list, _ := s.Sessions.ListFor(ctx, "id-1"); len(list) != 1 || list[0].ID != "s1" {
			t.Errorf("after DeleteAllFor except s1: %+v", list)
		}
		if list, _ := s.Sessions.ListFor(ctx, "id-2"); len(list) != 1 {
			t.Error("DeleteAllFor touched another subject")
		}
		n, _ = s.Sessions.DeleteAllFor(ctx, "id-1", nil)
		if n != 1 {
			t.Errorf("DeleteAllFor(nil) removed %d, want 1", n)
		}
		if list, _ := s.Sessions.ListFor(ctx, "nobody"); len(list) != 0 {
			t.Error("ListFor of nobody is not empty")
		}
	})
}

// Ephemeral checks short-lived state, above all the atomicity of Take.
func Ephemeral(t *testing.T, f Factory) {
	ctx := context.Background()

	t.Run("SetGetTake", func(t *testing.T) {
		s, _ := setup(t, f)
		must(t, s.Ephemeral.Set(ctx, "k", []byte("v"), time.Minute))
		for range 2 {
			v, ok, err := s.Ephemeral.Get(ctx, "k")
			must(t, err)
			if !ok || string(v) != "v" {
				t.Fatalf("Get = %q, %v", v, ok)
			}
		}
		v, ok, err := s.Ephemeral.Take(ctx, "k")
		must(t, err)
		if !ok || string(v) != "v" {
			t.Fatalf("Take = %q, %v", v, ok)
		}
		if _, ok, _ := s.Ephemeral.Take(ctx, "k"); ok {
			t.Fatal("second Take succeeded")
		}
		if _, ok, _ := s.Ephemeral.Get(ctx, "k"); ok {
			t.Fatal("Get after Take succeeded")
		}
	})

	t.Run("Expiry", func(t *testing.T) {
		s, c := setup(t, f)
		must(t, s.Ephemeral.Set(ctx, "k", []byte("v"), time.Minute))
		c.Advance(time.Minute - time.Second)
		if _, ok, _ := s.Ephemeral.Get(ctx, "k"); !ok {
			t.Fatal("expired early")
		}
		c.Advance(time.Second)
		if _, ok, _ := s.Ephemeral.Get(ctx, "k"); ok {
			t.Error("Get after TTL succeeded")
		}
		if _, ok, _ := s.Ephemeral.Take(ctx, "k"); ok {
			t.Error("Take after TTL succeeded")
		}
	})

	t.Run("SetOverwrites", func(t *testing.T) {
		s, _ := setup(t, f)
		must(t, s.Ephemeral.Set(ctx, "k", []byte("a"), time.Minute))
		must(t, s.Ephemeral.Set(ctx, "k", []byte("b"), time.Minute))
		if v, _, _ := s.Ephemeral.Get(ctx, "k"); string(v) != "b" {
			t.Errorf("Get = %q", v)
		}
	})

	t.Run("SetNX", func(t *testing.T) {
		s, c := setup(t, f)
		ok, err := s.Ephemeral.SetNX(ctx, "k", []byte("a"), time.Minute)
		must(t, err)
		if !ok {
			t.Fatal("first SetNX refused")
		}
		if ok, _ := s.Ephemeral.SetNX(ctx, "k", []byte("b"), time.Minute); ok {
			t.Fatal("second SetNX stored")
		}
		if v, _, _ := s.Ephemeral.Get(ctx, "k"); string(v) != "a" {
			t.Fatalf("SetNX overwrote: %q", v)
		}
		c.Advance(time.Minute)
		if ok, _ := s.Ephemeral.SetNX(ctx, "k", []byte("c"), time.Minute); !ok {
			t.Fatal("SetNX over an expired key refused")
		}
	})

	t.Run("ValuesAreCopied", func(t *testing.T) {
		s, _ := setup(t, f)
		v := []byte("v")
		must(t, s.Ephemeral.Set(ctx, "k", v, time.Minute))
		v[0] = 'x'
		if got, _, _ := s.Ephemeral.Get(ctx, "k"); string(got) != "v" {
			t.Fatalf("store aliases the caller's slice: %q", got)
		}
	})

	t.Run("ConcurrentTakeSucceedsOnce", func(t *testing.T) {
		s, _ := setup(t, f)
		for round := range 50 {
			key := fmt.Sprint("k", round)
			must(t, s.Ephemeral.Set(ctx, key, []byte("v"), time.Minute))
			var wins atomic.Int32
			var wg sync.WaitGroup
			start := make(chan struct{})
			for range 8 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-start
					if _, ok, err := s.Ephemeral.Take(ctx, key); err != nil {
						t.Error(err)
					} else if ok {
						wins.Add(1)
					}
				}()
			}
			close(start)
			wg.Wait()
			if wins.Load() != 1 {
				t.Fatalf("round %d: %d concurrent Takes succeeded", round, wins.Load())
			}
		}
	})

	t.Run("ConcurrentSetNXSucceedsOnce", func(t *testing.T) {
		s, _ := setup(t, f)
		var wins atomic.Int32
		var wg sync.WaitGroup
		for range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if ok, err := s.Ephemeral.SetNX(ctx, "k", []byte("v"), time.Minute); err != nil {
					t.Error(err)
				} else if ok {
					wins.Add(1)
				}
			}()
		}
		wg.Wait()
		if wins.Load() != 1 {
			t.Fatalf("%d concurrent SetNX succeeded", wins.Load())
		}
	})
}

// Limiter checks rate limiting.
func Limiter(t *testing.T, f Factory) {
	ctx := context.Background()
	rule := store.Rule{Limit: 3, Window: time.Minute}

	t.Run("LimitAndReset", func(t *testing.T) {
		s, c := setup(t, f)
		for i := range 3 {
			ok, _, err := s.Limiter.Allow(ctx, "k", rule)
			must(t, err)
			if !ok {
				t.Fatalf("event %d refused", i)
			}
		}
		ok, retry, err := s.Limiter.Allow(ctx, "k", rule)
		must(t, err)
		if ok {
			t.Fatal("event past the limit allowed")
		}
		if retry <= 0 || retry > rule.Window {
			t.Errorf("retry after %v", retry)
		}
		if ok, _, _ := s.Limiter.Allow(ctx, "other", rule); !ok {
			t.Error("keys are not independent")
		}
		c.Advance(rule.Window)
		if ok, _, _ := s.Limiter.Allow(ctx, "k", rule); !ok {
			t.Error("still refused after a full window")
		}
	})

	t.Run("ConcurrentNeverOverAdmits", func(t *testing.T) {
		s, _ := setup(t, f)
		var allowed atomic.Int32
		var wg sync.WaitGroup
		for range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if ok, _, err := s.Limiter.Allow(ctx, "k", rule); err != nil {
					t.Error(err)
				} else if ok {
					allowed.Add(1)
				}
			}()
		}
		wg.Wait()
		if allowed.Load() != int32(rule.Limit) {
			t.Fatalf("%d of 20 allowed, want %d", allowed.Load(), rule.Limit)
		}
	})
}
