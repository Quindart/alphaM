package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/alpham/api/internal/repository"
	"net/http"
	"strconv"

	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/middleware"
	"github.com/alpham/api/internal/repository/db"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func limitOf(p *int) int32 {
	if p == nil || *p < 1 || *p > 100 {
		return 50
	}
	return int32(*p)
}

func strOf(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func (s *Server) AdminListUsers(ctx context.Context, req gen.AdminListUsersRequestObject) (gen.AdminListUsersResponseObject, error) {
	c := ctx.(*gin.Context)
	page, err := s.Repo.ListUsersPage(c, strOf(req.Params.Cursor), limitOf(req.Params.Limit))
	if errors.Is(err, repository.ErrBadCursor) {
		return newProblem(reqID(c), http.StatusBadRequest, "bad_cursor", "invalid cursor"), nil
	}
	if err != nil {
		return s.internal(c, "query_failed", err), nil
	}
	out := gen.UserPage{Items: make([]gen.User, 0, len(page.Items))}
	for _, u := range page.Items {
		out.Items = append(out.Items, toAPIUser(u))
	}
	if page.NextCursor != "" {
		out.NextCursor = &page.NextCursor
	}
	return gen.AdminListUsers200JSONResponse(out), nil
}

func (s *Server) AdminUpdateUser(ctx context.Context, req gen.AdminUpdateUserRequestObject) (gen.AdminUpdateUserResponseObject, error) {
	c := ctx.(*gin.Context)
	actor, _ := middleware.CurrentSession(c)
	target := req.Id.String()
	if target == actor.UserID {
		return newProblem(reqID(c), http.StatusBadRequest, "self_modify", "không thể tự đổi quyền/khóa chính mình"), nil
	}
	id, _ := pgUUID(target)
	u, err := s.Repo.Q.GetUser(c, id)
	if err != nil {
		return newProblem(reqID(c), http.StatusNotFound, "not_found", "user not found"), nil
	}
	role, status := u.Role, u.Status
	if req.Body.Role != nil {
		role = db.UserRole(*req.Body.Role)
	}
	if req.Body.Status != nil {
		status = db.UserStatus(*req.Body.Status)
	}
	if !role.Valid() || !status.Valid() {
		return newProblem(reqID(c), http.StatusBadRequest, "invalid_value", "role/status không hợp lệ"), nil
	}
	updated, err := s.Repo.Q.UpdateUserRoleStatus(c, db.UpdateUserRoleStatusParams{ID: id, Role: role, Status: status})
	if err != nil {
		return s.internal(c, "update_failed", err), nil
	}
	var revokeErr error
	if status == db.UserStatusDisabled {
		revokeErr = s.Sessions.DeleteAllForUser(c, target)
	} else {
		// Always (idempotent) so a retry after a Redis failure still repairs live sessions.
		revokeErr = s.Sessions.SetRoleForUser(c, target, string(role))
	}
	meta := map[string]any{"role": role, "status": status, "prev_role": u.Role, "prev_status": u.Status}
	if revokeErr != nil {
		meta["revoke_failed"] = true
	}
	s.audit(c, actor.UserID, "user.update", target, meta)
	if revokeErr != nil {
		return s.internal(c, "revoke_failed", revokeErr), nil
	}
	return gen.AdminUpdateUser200JSONResponse(toAPIUser(updated)), nil
}

func (s *Server) AdminListAuditLogs(ctx context.Context, req gen.AdminListAuditLogsRequestObject) (gen.AdminListAuditLogsResponseObject, error) {
	c := ctx.(*gin.Context)
	before := int64(1) << 62
	if cur := strOf(req.Params.Cursor); cur != "" {
		b, err := base64.RawURLEncoding.DecodeString(cur)
		n, err2 := strconv.ParseInt(string(b), 10, 64)
		if err != nil || err2 != nil {
			return newProblem(reqID(c), http.StatusBadRequest, "bad_cursor", "invalid cursor"), nil
		}
		before = n
	}
	lim := limitOf(req.Params.Limit)
	rows, err := s.Repo.Q.ListAudit(c, db.ListAuditParams{BeforeID: before, Lim: lim + 1})
	if err != nil {
		return s.internal(c, "query_failed", err), nil
	}
	out := gen.AuditLogPage{Items: []gen.AuditLog{}}
	for i, r := range rows {
		if int32(i) == lim {
			next := base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(rows[i-1].ID, 10)))
			out.NextCursor = &next
			break
		}
		var meta map[string]interface{}
		_ = json.Unmarshal(r.Metadata, &meta)
		item := gen.AuditLog{Id: r.ID, Action: r.Action, Metadata: meta, Ip: r.Ip, CreatedAt: r.CreatedAt.Time}
		if r.ActorID.Valid {
			a := uuid.UUID(r.ActorID.Bytes)
			item.ActorId = &a
		}
		if r.TargetID.Valid {
			t := uuid.UUID(r.TargetID.Bytes)
			item.TargetId = &t
		}
		out.Items = append(out.Items, item)
	}
	return gen.AdminListAuditLogs200JSONResponse(out), nil
}
