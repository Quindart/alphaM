package service

import (
	"context"
	"errors"

	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
)

var ErrUserDisabled = errors.New("user disabled")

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
	role := db.UserRoleUser
	if a.AdminEmails[id.Email] {
		role = db.UserRoleAdmin
	}
	u, err := a.Repo.Q.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{
		GoogleSub: id.Sub, Email: id.Email, Name: id.Name, AvatarUrl: id.Picture, Role: role,
	})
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
