package repository

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	"github.com/alpham/api/internal/repository/db"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	Q    *db.Queries
	Pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repo { return &Repo{Q: db.New(pool), Pool: pool} }

type UsersPage struct {
	Items      []db.User
	NextCursor string
}

type userCursor struct {
	CreatedAt time.Time `json:"c"`
	ID        string    `json:"i"`
}

var ErrBadCursor = errors.New("bad cursor")

func (r *Repo) ListUsersPage(ctx context.Context, cursor string, limit int32) (UsersPage, error) {
	after := userCursor{CreatedAt: time.Unix(0, 0), ID: "00000000-0000-0000-0000-000000000000"}
	if cursor != "" {
		b, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil || json.Unmarshal(b, &after) != nil {
			return UsersPage{}, ErrBadCursor
		}
	}
	var id pgtype.UUID
	if err := id.Scan(after.ID); err != nil {
		return UsersPage{}, ErrBadCursor
	}
	rows, err := r.Q.ListUsers(ctx, db.ListUsersParams{
		AfterCreatedAt: pgtype.Timestamptz{Time: after.CreatedAt, Valid: true},
		AfterID:        id,
		Lim:            limit + 1,
	})
	if err != nil {
		return UsersPage{}, err
	}
	page := UsersPage{Items: rows}
	if int32(len(rows)) > limit {
		page.Items = rows[:limit]
		last := page.Items[limit-1]
		b, _ := json.Marshal(userCursor{CreatedAt: last.CreatedAt.Time, ID: uuidString(last.ID)})
		page.NextCursor = base64.RawURLEncoding.EncodeToString(b)
	}
	return page, nil
}

func uuidString(u pgtype.UUID) string {
	v, _ := u.Value()
	s, _ := v.(string)
	return s
}
