package service

import (
	"context"
	"errors"
	"strings"

	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrUserDisabled  = errors.New("user disabled")
	ErrEmailConflict = errors.New("email already bound to another identity")
)

type Auth struct {
	Repo        *repository.Repo
	Sessions    *auth.Store
	AdminEmails map[string]bool
}

func UUIDString(u db.User) string {
	v, _ := u.ID.Value()
	s, _ := v.(string)
	return s
}

func (a *Auth) Login(ctx context.Context, id auth.Identity, ip, ua string) (auth.Session, db.User, error) {
	id.Email = strings.ToLower(strings.TrimSpace(id.Email))
	role := db.UserRoleUser
	if a.AdminEmails[id.Email] {
		role = db.UserRoleAdmin
	}
	u, err := a.Repo.Q.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{
		GoogleSub: id.Sub, Email: id.Email, Name: id.Name, AvatarUrl: id.Picture, Role: role,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
		// Email already owned by another google_sub: only a CLI-provisioned
		// row (cli:*) may be adopted; anything else is a conflict.
		u, err = a.Repo.Q.RekeyCliUserByEmail(ctx, db.RekeyCliUserByEmailParams{
			GoogleSub: id.Sub, Email: id.Email, Name: id.Name, AvatarUrl: id.Picture, Role: role,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.Session{}, db.User{}, ErrEmailConflict
		}
	}
	if err != nil {
		return auth.Session{}, db.User{}, err
	}
	if u.Status == db.UserStatusDisabled {
		return auth.Session{}, u, ErrUserDisabled
	}
	sess, err := a.Sessions.Create(ctx, UUIDString(u), string(u.Role), ip, ua)
	if err != nil {
		return auth.Session{}, u, err
	}
	_ = Audit(ctx, a.Repo, UUIDString(u), "login", UUIDString(u), ip, nil)
	return sess, u, nil
}
