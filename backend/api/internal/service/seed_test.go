package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
	"github.com/alpham/api/internal/testutil"
	"github.com/redis/go-redis/v9"
)

func TestSeedUsersIdempotentAndBlockedInProd(t *testing.T) {
	repo := repository.New(testutil.NewPostgres(t))
	ctx := context.Background()
	if _, err := SeedUsers(ctx, repo, "prod"); err == nil {
		t.Fatal("seed must refuse prod")
	}
	for i := 0; i < 2; i++ {
		n, err := SeedUsers(ctx, repo, "dev")
		if err != nil || n != 2 {
			t.Fatalf("seed run %d: n=%d err=%v", i, n, err)
		}
	}
	page, _ := repo.ListUsersPage(ctx, "", 10)
	if len(page.Items) != 2 {
		t.Fatalf("want 2 users, got %d", len(page.Items))
	}
}

func TestMintSession(t *testing.T) {
	repo := repository.New(testutil.NewPostgres(t))
	mr := miniredis.RunT(t)
	store := auth.NewStore(redis.NewClient(&redis.Options{Addr: mr.Addr()}), 30*24*time.Hour, 90*24*time.Hour)
	ctx := context.Background()
	sid, err := MintSession(ctx, repo, store, "smoke@alpham.local", db.UserRoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := store.Get(ctx, sid)
	if err != nil || sess.Role != "admin" {
		t.Fatalf("%v %+v", err, sess)
	}
}

func TestSeedThenMintKeepsTwoUsers(t *testing.T) {
	repo := repository.New(testutil.NewPostgres(t))
	mr := miniredis.RunT(t)
	store := auth.NewStore(redis.NewClient(&redis.Options{Addr: mr.Addr()}), time.Hour, 2*time.Hour)
	ctx := context.Background()
	if _, err := SeedUsers(ctx, repo, "dev"); err != nil {
		t.Fatal(err)
	}
	if _, err := MintSession(ctx, repo, store, "dev-admin@alpham.local", db.UserRoleAdmin); err != nil {
		t.Fatal(err)
	}
	page, _ := repo.ListUsersPage(ctx, "", 10)
	if len(page.Items) != 2 {
		t.Fatalf("want 2 users, got %d", len(page.Items))
	}
}

func TestRevokeSessionsByEmail(t *testing.T) {
	repo := repository.New(testutil.NewPostgres(t))
	mr := miniredis.RunT(t)
	store := auth.NewStore(redis.NewClient(&redis.Options{Addr: mr.Addr()}), time.Hour, 2*time.Hour)
	ctx := context.Background()
	sid, err := MintSession(ctx, repo, store, "a@alpham.local", db.UserRoleUser)
	if err != nil {
		t.Fatal(err)
	}
	if err := RevokeSessionsByEmail(ctx, repo, store, "a@alpham.local"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, sid); err == nil {
		t.Fatal("session should be revoked")
	}
	if err := RevokeSessionsByEmail(ctx, repo, store, "ghost@alpham.local"); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("want ErrUserNotFound, got %v", err)
	}
	page, _ := repo.ListUsersPage(ctx, "", 10)
	if len(page.Items) != 1 {
		t.Fatalf("not-found must not insert; got %d users", len(page.Items))
	}
}

func TestRevokeSessionsByEmailIsCaseInsensitive(t *testing.T) {
	repo := repository.New(testutil.NewPostgres(t))
	mr := miniredis.RunT(t)
	store := auth.NewStore(redis.NewClient(&redis.Options{Addr: mr.Addr()}), time.Hour, 2*time.Hour)
	ctx := context.Background()
	sid, err := MintSession(ctx, repo, store, "a@alpham.local", db.UserRoleUser)
	if err != nil {
		t.Fatal(err)
	}
	if err := RevokeSessionsByEmail(ctx, repo, store, "A@AlphaM.Local"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, sid); err == nil {
		t.Fatal("session should be revoked")
	}
}

func TestSeedPipelinesIsIdempotent(t *testing.T) {
	p := newPipelines(t, func(context.Context, []byte) ([]GraphErr, error) { return nil, nil })
	ctx := context.Background()
	n, err := SeedPipelines(ctx, p)
	if err != nil || n != 2 {
		t.Fatalf("first: %d %v", n, err)
	}
	n, err = SeedPipelines(ctx, p)
	if err != nil || n != 0 {
		t.Fatalf("second: %d %v", n, err)
	}
}
