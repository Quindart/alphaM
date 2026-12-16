package service

import (
	"context"
	"encoding/json"

	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
	"github.com/jackc/pgx/v5/pgtype"
)

func parseUUID(s string) pgtype.UUID {
	var u pgtype.UUID
	if s != "" {
		_ = u.Scan(s)
	}
	return u
}

func Audit(ctx context.Context, repo *repository.Repo, actorID, action, targetID, ip string, meta map[string]any) error {
	if meta == nil {
		meta = map[string]any{}
	}
	b, _ := json.Marshal(meta)
	return repo.Q.InsertAudit(ctx, db.InsertAuditParams{
		ActorID: parseUUID(actorID), Action: action, TargetID: parseUUID(targetID), Metadata: b, Ip: ip,
	})
}
