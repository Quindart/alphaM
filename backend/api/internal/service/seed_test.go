package service

import (
	"context"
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
