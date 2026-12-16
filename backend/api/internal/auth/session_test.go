package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

const day = 24 * time.Hour

func newStore(t *testing.T) (*Store, *miniredis.Miniredis, *time.Time) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	s := NewStore(rdb, 30*day, 90*day)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	return s, mr, &now
}

// create fails the test on error so setup errors are never silently ignored.
func create(t *testing.T, s *Store, userID string) Session {
	t.Helper()
	sess, err := s.Create(context.Background(), userID, "user", "", "")
	if err != nil {
		t.Fatalf("setup create: %v", err)
	}
	return sess
}

// isMember fails the test on error and reports set membership.
func isMember(t *testing.T, mr *miniredis.Miniredis, key, v string) bool {
	t.Helper()
	if !mr.Exists(key) {
		return false
	}
	ok, err := mr.IsMember(key, v)
	if err != nil {
		t.Fatalf("isMember: %v", err)
	}
	return ok
}

// advance moves both the store clock and miniredis' TTL clock forward.
func advance(mr *miniredis.Miniredis, now *time.Time, d time.Duration) {
	mr.FastForward(d)
	*now = now.Add(d)
}

func TestCreateGetSlidingTTL(t *testing.T) {
	s, mr, now := newStore(t)
	ctx := context.Background()
	sess := create(t, s, "u1")
	if len(sess.ID) < 40 {
		t.Fatalf("id too short: %q", sess.ID)
	}
	advance(mr, now, 29*day)
	if _, err := s.Get(ctx, sess.ID); err != nil {
		t.Fatalf("get within ttl: %v", err)
	}
	if ttl := mr.TTL("session:" + sess.ID); ttl != 30*day {
		t.Fatalf("ttl not refreshed: %v", ttl)
	}
}

func TestTTLClampedToAbsoluteCap(t *testing.T) {
	s, mr, now := newStore(t)
	ctx := context.Background()
	sess := create(t, s, "u1")
	advance(mr, now, 29*day)
	if _, err := s.Get(ctx, sess.ID); err != nil {
		t.Fatalf("day 29: %v", err)
	}
	advance(mr, now, 29*day)
	if _, err := s.Get(ctx, sess.ID); err != nil {
		t.Fatalf("day 58: %v", err)
	}
	advance(mr, now, 17*day) // day 75
	if _, err := s.Get(ctx, sess.ID); err != nil {
		t.Fatalf("day 75: %v", err)
	}
	if ttl := mr.TTL("session:" + sess.ID); ttl != 15*day {
		t.Fatalf("ttl at day 75 want 15d (clamped to cap), got %v", ttl)
	}
}

func TestExpiresAfterIdleTTL(t *testing.T) {
	s, mr, _ := newStore(t)
	ctx := context.Background()
	sess := create(t, s, "u1")
	mr.FastForward(31 * day)
	if _, err := s.Get(ctx, sess.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestAbsoluteMaxAge(t *testing.T) {
	s, _, now := newStore(t)
	ctx := context.Background()
	sess := create(t, s, "u1")
	*now = now.Add(89*day + 23*time.Hour)
	if _, err := s.Get(ctx, sess.ID); err != nil {
		t.Fatalf("before 90d: %v", err)
	}
	*now = now.Add(2 * time.Hour)
	if _, err := s.Get(ctx, sess.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("after 90d want not found, got %v", err)
	}
}

func TestOverCapGetRemovesSessionAndIndexEntry(t *testing.T) {
	s, mr, now := newStore(t)
	ctx := context.Background()
	sess := create(t, s, "u1")
	for i := 0; i < 3; i++ { // keep the key alive via sliding refreshes
		advance(mr, now, 29*day)
		if _, err := s.Get(ctx, sess.ID); err != nil {
			t.Fatalf("refresh %d: %v", i, err)
		}
	}
	advance(mr, now, 3*day) // age 90d, key still within its idle TTL
	if _, err := s.Get(ctx, sess.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
	if mr.Exists("session:" + sess.ID) {
		t.Fatal("session key not removed")
	}
	if isMember(t, mr, "user_sessions:u1", sess.ID) {
		t.Fatal("index entry not removed")
	}
}

func TestDeleteRemovesKeyAndIndexEntry(t *testing.T) {
	s, mr, _ := newStore(t)
	ctx := context.Background()
	a := create(t, s, "u1")
	b := create(t, s, "u1")
	if err := s.Delete(ctx, a.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if mr.Exists("session:" + a.ID) {
		t.Fatal("session key not removed")
	}
	if isMember(t, mr, "user_sessions:u1", a.ID) {
		t.Fatal("index entry not removed")
	}
	if !isMember(t, mr, "user_sessions:u1", b.ID) {
		t.Fatal("sibling index entry wrongly removed")
	}
}

func TestDeleteAllAndSetRole(t *testing.T) {
	s, mr, _ := newStore(t)
	ctx := context.Background()
	a := create(t, s, "u1")
	b := create(t, s, "u1")
	other := create(t, s, "u2")
	if err := s.SetRoleForUser(ctx, "u1", "admin"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(ctx, a.ID); got.Role != "admin" {
		t.Fatalf("role not updated: %+v", got)
	}
	if err := s.DeleteAllForUser(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{a.ID, b.ID} {
		if _, err := s.Get(ctx, id); !errors.Is(err, ErrSessionNotFound) {
			t.Fatalf("session %s still alive", id)
		}
	}
	if mr.Exists("user_sessions:u1") {
		t.Fatal("index set not removed")
	}
	if _, err := s.Get(ctx, other.ID); err != nil {
		t.Fatalf("other user's session deleted: %v", err)
	}
}

func TestSetRolePreservesTTL(t *testing.T) {
	s, mr, _ := newStore(t)
	ctx := context.Background()
	a := create(t, s, "u1")
	mr.FastForward(5 * day) // ttl now 25d
	before := mr.TTL("session:" + a.ID)
	if err := s.SetRoleForUser(ctx, "u1", "admin"); err != nil {
		t.Fatal(err)
	}
	if after := mr.TTL("session:" + a.ID); after != before {
		t.Fatalf("ttl changed: before %v after %v", before, after)
	}
}

func TestSetRoleDoesNotResurrectDeadSession(t *testing.T) {
	s, mr, _ := newStore(t)
	ctx := context.Background()
	a := create(t, s, "u1")
	b := create(t, s, "u1")
	mr.Del("session:" + a.ID) // simulate expiry of a while still indexed
	if err := s.SetRoleForUser(ctx, "u1", "admin"); err != nil {
		t.Fatalf("set role: %v", err)
	}
	if mr.Exists("session:" + a.ID) {
		t.Fatal("dead session re-created")
	}
	if isMember(t, mr, "user_sessions:u1", a.ID) {
		t.Fatal("dead id not pruned from index")
	}
	if !isMember(t, mr, "user_sessions:u1", b.ID) {
		t.Fatal("live id wrongly pruned")
	}
	if got, _ := s.Get(ctx, b.ID); got.Role != "admin" {
		t.Fatalf("live session role not updated: %+v", got)
	}
}

func TestCreatePrunesIdleExpiredIDs(t *testing.T) {
	s, mr, _ := newStore(t)
	dead := create(t, s, "u1")
	mr.Del("session:" + dead.ID) // simulate idle expiry while still indexed
	fresh := create(t, s, "u1")
	if isMember(t, mr, "user_sessions:u1", dead.ID) {
		t.Fatal("expired id not pruned on create")
	}
	if !isMember(t, mr, "user_sessions:u1", fresh.ID) {
		t.Fatal("new id not indexed")
	}
}
