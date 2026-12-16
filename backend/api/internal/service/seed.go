package service

import (
	"context"
	"errors"
	"strings"

	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
	"github.com/jackc/pgx/v5"
)

// SeedUsers uses the same "cli:<email>" google_sub as MintSession so seeded and
// minted users are one row per email (users.email is unique).
func SeedUsers(ctx context.Context, repo *repository.Repo, env string) (int, error) {
	if env == "prod" {
		return 0, errors.New("refusing to seed in prod")
	}
	users := []struct {
		email, name string
		role        db.UserRole
	}{
		{"dev-admin@alpham.local", "Dev Admin", db.UserRoleAdmin},
		{"dev-user@alpham.local", "Dev User", db.UserRoleUser},
	}
	for _, u := range users {
		if _, err := repo.Q.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{
			GoogleSub: "cli:" + u.email, Email: u.email, Name: u.name, Role: u.role,
		}); err != nil {
			return 0, err
		}
	}
	return len(users), nil
}

func MintSession(ctx context.Context, repo *repository.Repo, store *auth.Store, email string, role db.UserRole) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	u, err := repo.Q.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{
		GoogleSub: "cli:" + email, Email: email, Name: email, Role: role,
	})
	if err != nil {
		return "", err
	}
	if u.Status == db.UserStatusDisabled {
		return "", ErrUserDisabled
	}
	sess, err := store.Create(ctx, UUIDString(u), string(u.Role), "cli", "admincli")
	if err != nil {
		return "", err
	}
	_ = Audit(ctx, repo, UUIDString(u), "session.mint", UUIDString(u), "cli", nil)
	return sess.ID, nil
}

var ErrUserNotFound = errors.New("user not found")

// RevokeSessionsByEmail deletes all sessions of an existing user. Read-only on
// the users table: an unknown email returns ErrUserNotFound and inserts nothing.
func RevokeSessionsByEmail(ctx context.Context, repo *repository.Repo, store *auth.Store, email string) error {
	u, err := repo.Q.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUserNotFound
	}
	if err != nil {
		return err
	}
	return store.DeleteAllForUser(ctx, UUIDString(u))
}

// SeedPipelines creates the built-in pipelines that are missing (by slug).
func SeedPipelines(ctx context.Context, p *Pipelines) (int, error) {
	n := 0
	for _, name := range []string{"market_overview", "symbol_analysis"} {
		in, err := Template(name)
		if err != nil {
			return n, err
		}
		if _, err := p.Repo.Q.GetPipelineBySlug(ctx, in.Slug); err == nil {
			continue
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return n, err
		}
		if _, err := p.Create(ctx, "", in); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
