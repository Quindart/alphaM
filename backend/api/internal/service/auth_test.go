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

func newAuth(t *testing.T) *Auth {
	mr := miniredis.RunT(t)
	return &Auth{
		Repo:        repository.New(testutil.NewPostgres(t)),
		Sessions:    auth.NewStore(redis.NewClient(&redis.Options{Addr: mr.Addr()}), 30*24*time.Hour, 90*24*time.Hour),
		AdminEmails: map[string]bool{"boss@x.com": true},
	}
}

func TestLoginAssignsAdminFromEnvAndAudits(t *testing.T) {
	a := newAuth(t)
	ctx := context.Background()
	sess, u, err := a.Login(ctx, auth.Identity{Sub: "s1", Email: "boss@x.com", Name: "B"}, "1.1.1.1", "ua")
	if err != nil || u.Role != db.UserRoleAdmin || sess.Role != "admin" {
		t.Fatalf("%v %+v %+v", err, u, sess)
	}
	logs, _ := a.Repo.Q.ListAudit(ctx, db.ListAuditParams{BeforeID: 1 << 62, Lim: 10})
	if len(logs) != 1 || logs[0].Action != "login" {
		t.Fatalf("audit: %+v", logs)
	}
	_, u2, _ := a.Login(ctx, auth.Identity{Sub: "s2", Email: "joe@x.com"}, "", "")
	if u2.Role != db.UserRoleUser {
		t.Fatal("non-admin email must be user")
	}
}

func TestLoginRejectsDisabled(t *testing.T) {
	a := newAuth(t)
	ctx := context.Background()
	_, u, _ := a.Login(ctx, auth.Identity{Sub: "s1", Email: "joe@x.com"}, "", "")
	if _, err := a.Repo.Q.UpdateUserRoleStatus(ctx, db.UpdateUserRoleStatusParams{ID: u.ID, Role: u.Role, Status: db.UserStatusDisabled}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.Login(ctx, auth.Identity{Sub: "s1", Email: "joe@x.com"}, "", ""); !errors.Is(err, ErrUserDisabled) {
		t.Fatalf("want ErrUserDisabled, got %v", err)
	}
}
