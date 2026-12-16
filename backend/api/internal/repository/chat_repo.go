package repository

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"time"

	"github.com/alpham/api/internal/repository/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type ConversationsPage struct {
	Items      []db.Conversation
	NextCursor string
}

type convCursor struct {
	UpdatedAt time.Time `json:"u"`
	ID        string    `json:"i"`
}

// ListConversationsPage pages newest-first by (updated_at, id).
func (r *Repo) ListConversationsPage(ctx context.Context, userID pgtype.UUID, archived bool, q, cursor string, limit int32) (ConversationsPage, error) {
	before := convCursor{UpdatedAt: time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC), ID: "ffffffff-ffff-ffff-ffff-ffffffffffff"}
	if cursor != "" {
		b, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil || json.Unmarshal(b, &before) != nil {
			return ConversationsPage{}, ErrBadCursor
		}
	}
	var id pgtype.UUID
	if err := id.Scan(before.ID); err != nil {
		return ConversationsPage{}, ErrBadCursor
	}
	rows, err := r.Q.ListConversations(ctx, db.ListConversationsParams{
		UserID: userID, Archived: archived, Q: q,
		BeforeUpdatedAt: pgtype.Timestamptz{Time: before.UpdatedAt, Valid: true}, BeforeID: id, Lim: limit + 1,
	})
	if err != nil {
		return ConversationsPage{}, err
	}
	page := ConversationsPage{Items: rows}
	if int32(len(rows)) > limit {
		page.Items = rows[:limit]
		last := page.Items[limit-1]
		b, _ := json.Marshal(convCursor{UpdatedAt: last.UpdatedAt.Time, ID: uuidString(last.ID)})
		page.NextCursor = base64.RawURLEncoding.EncodeToString(b)
	}
	return page, nil
}
