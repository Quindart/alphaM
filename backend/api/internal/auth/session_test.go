package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newStore(t *testing.T) (*Store, *miniredis.Miniredis, *time.Time) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	s := NewStore(rdb, 30*24*time.Hour, 90*24*time.Hour)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	return s, mr, &now
}

func TestCreateGetSlidingTTL(t *testing.T) {
	s, mr, now := newStore(t)
	ctx := context.Background()
	sess, err := s.Create(ctx, "u1", "user", "1.2.3.4", "ua")
	if err != nil || len(sess.ID) < 40 {
		t.Fatalf("create: %v id=%q", err, sess.ID)
	}
	mr.FastForward(29 * 24 * time.Hour)
	*now = now.Add(29 * 24 * time.Hour)
	if _, err := s.Get(ctx, sess.ID); err != nil {
		t.Fatalf("get within ttl: %v", err)
	}
	if ttl := mr.TTL("session:" + sess.ID); ttl != 30*24*time.Hour {
		t.Fatalf("ttl not refreshed: %v", ttl)
	}
}

func TestExpiresAfterIdleTTL(t *testing.T) {
	s, mr, _ := newStore(t)
	ctx := context.Background()
	sess, _ := s.Create(ctx, "u1", "user", "", "")
	mr.FastForward(31 * 24 * time.Hour)
	if _, err := s.Get(ctx, sess.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestAbsoluteMaxAge(t *testing.T) {
	s, _, now := newStore(t)
	ctx := context.Background()
	sess, _ := s.Create(ctx, "u1", "user", "", "")
	*now = now.Add(89*24*time.Hour + 23*time.Hour)
	if _, err := s.Get(ctx, sess.ID); err != nil {
		t.Fatalf("before 90d: %v", err)
	}
	*now = now.Add(2 * time.Hour)
	if _, err := s.Get(ctx, sess.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("after 90d want not found, got %v", err)
	}
}

func TestDeleteAllAndSetRole(t *testing.T) {
	s, _, _ := newStore(t)
	ctx := context.Background()
	a, _ := s.Create(ctx, "u1", "user", "", "")
	b, _ := s.Create(ctx, "u1", "user", "", "")
	other, _ := s.Create(ctx, "u2", "user", "", "")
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
	if _, err := s.Get(ctx, other.ID); err != nil {
		t.Fatalf("other user's session deleted: %v", err)
	}
}
