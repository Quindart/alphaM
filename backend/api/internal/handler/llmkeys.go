package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/middleware"
	"github.com/alpham/api/internal/secrets"
	"github.com/alpham/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func toAPIKey(v service.KeyView) gen.LLMKey {
	k := v.Key
	out := gen.LLMKey{Id: uuid.UUID(k.ID.Bytes), Provider: gen.LLMKeyProvider(k.Provider), Label: k.Label, Last4: k.Last4,
		Priority: k.Priority, Enabled: k.Enabled, Status: gen.LLMKeyStatus(k.Status), LastError: k.LastError,
		RequestsToday: v.RequestsToday, TokensToday: v.TokensToday, CreatedAt: k.CreatedAt.Time}
	if k.CooldownUntil.Valid {
		t := k.CooldownUntil.Time
		out.CooldownUntil = &t
	}
	if k.LastUsedAt.Valid {
		t := k.LastUsedAt.Time
		out.LastUsedAt = &t
	}
	return out
}

// keysErr maps service errors to problems; ok=false means err was nil.
func (s *Server) keysErr(c *gin.Context, err error) (problemResp, bool) {
	switch {
	case err == nil:
		return problemResp{}, false
	case errors.Is(err, secrets.ErrNotConfigured):
		return newProblem(reqID(c), http.StatusServiceUnavailable, "secrets_not_configured", "INTEGRATIONS_MASTER_KEY chưa được cấu hình"), true
	case errors.Is(err, service.ErrInvalidKeyFormat):
		return newProblem(reqID(c), http.StatusBadRequest, "invalid_key_format", "khóa phải bắt đầu bằng sk-ant- và không chứa khoảng trắng"), true
	case errors.Is(err, service.ErrReorderMismatch):
		return newProblem(reqID(c), http.StatusBadRequest, "reorder_mismatch", "danh sách phải gồm đủ mọi khóa, mỗi khóa một lần"), true
	case errors.Is(err, service.ErrKeyNotFound):
		return newProblem(reqID(c), http.StatusNotFound, "not_found", "key not found"), true
	default:
		return s.internal(c, "llm_keys_failed", err), true
	}
}

func pgID(u uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: u, Valid: true} }

func (s *Server) AdminListLLMKeys(ctx context.Context, _ gen.AdminListLLMKeysRequestObject) (gen.AdminListLLMKeysResponseObject, error) {
	c := ctx.(*gin.Context)
	views, err := s.Keys.List(c)
	if p, bad := s.keysErr(c, err); bad {
		return p, nil
	}
	out := gen.LLMKeyList{Items: make([]gen.LLMKey, 0, len(views))}
	for _, v := range views {
		out.Items = append(out.Items, toAPIKey(v))
	}
	return gen.AdminListLLMKeys200JSONResponse(out), nil
}

func (s *Server) AdminCreateLLMKeys(ctx context.Context, req gen.AdminCreateLLMKeysRequestObject) (gen.AdminCreateLLMKeysResponseObject, error) {
	c := ctx.(*gin.Context)
	actor, _ := middleware.CurrentSession(c)
	items := make([]service.NewKey, 0, len(req.Body.Keys))
	for _, k := range req.Body.Keys {
		items = append(items, service.NewKey{Label: strOf(k.Label), Key: k.Key})
	}
	rows, err := s.Keys.Create(c, actor.UserID, items)
	if p, bad := s.keysErr(c, err); bad {
		return p, nil
	}
	out := gen.LLMKeyList{Items: make([]gen.LLMKey, 0, len(rows))}
	for _, r := range rows {
		out.Items = append(out.Items, toAPIKey(service.KeyView{Key: r}))
		s.audit(c, actor.UserID, "llm_key.create", uuid.UUID(r.ID.Bytes).String(), map[string]any{"label": r.Label, "last4": r.Last4})
	}
	return gen.AdminCreateLLMKeys201JSONResponse(out), nil
}

func (s *Server) AdminUpdateLLMKey(ctx context.Context, req gen.AdminUpdateLLMKeyRequestObject) (gen.AdminUpdateLLMKeyResponseObject, error) {
	c := ctx.(*gin.Context)
	actor, _ := middleware.CurrentSession(c)
	row, err := s.Keys.Update(c, pgID(req.Id), req.Body.Label, req.Body.Enabled)
	if p, bad := s.keysErr(c, err); bad {
		return p, nil
	}
	s.audit(c, actor.UserID, "llm_key.update", req.Id.String(), map[string]any{"label": row.Label, "enabled": row.Enabled})
	return gen.AdminUpdateLLMKey200JSONResponse(toAPIKey(service.KeyView{Key: row})), nil
}

func (s *Server) AdminDeleteLLMKey(ctx context.Context, req gen.AdminDeleteLLMKeyRequestObject) (gen.AdminDeleteLLMKeyResponseObject, error) {
	c := ctx.(*gin.Context)
	actor, _ := middleware.CurrentSession(c)
	if p, bad := s.keysErr(c, s.Keys.Delete(c, pgID(req.Id))); bad {
		return p, nil
	}
	s.audit(c, actor.UserID, "llm_key.delete", req.Id.String(), nil)
	return gen.AdminDeleteLLMKey204Response{}, nil
}

func (s *Server) AdminReorderLLMKeys(ctx context.Context, req gen.AdminReorderLLMKeysRequestObject) (gen.AdminReorderLLMKeysResponseObject, error) {
	c := ctx.(*gin.Context)
	actor, _ := middleware.CurrentSession(c)
	ids := make([]pgtype.UUID, 0, len(req.Body.Ids))
	for _, id := range req.Body.Ids {
		ids = append(ids, pgID(id))
	}
	if p, bad := s.keysErr(c, s.Keys.Reorder(c, ids)); bad {
		return p, nil
	}
	s.audit(c, actor.UserID, "llm_key.reorder", "", map[string]any{"count": len(ids)})
	return gen.AdminReorderLLMKeys204Response{}, nil
}

func (s *Server) AdminTestLLMKey(ctx context.Context, req gen.AdminTestLLMKeyRequestObject) (gen.AdminTestLLMKeyResponseObject, error) {
	c := ctx.(*gin.Context)
	actor, _ := middleware.CurrentSession(c)
	if s.Chat == nil {
		return s.unavailable(c, errAnalysisNotConfigured), nil
	}
	var key, target string
	switch {
	case req.Body.Id != nil:
		pt, err := s.Keys.Plaintext(c, pgID(*req.Body.Id))
		if p, bad := s.keysErr(c, err); bad {
			return p, nil
		}
		key, target = pt, req.Body.Id.String()
	case req.Body.Key != nil && service.ValidateKeyFormat(*req.Body.Key) == nil:
		key, target = *req.Body.Key, "draft"
	default:
		return newProblem(reqID(c), http.StatusBadRequest, "invalid_key_format", "cần id hoặc khóa hợp lệ"), nil
	}
	octx, cancel := s.outgoing(c, 20*time.Second)
	defer cancel()
	res, err := s.Chat.TestLLMKey(octx, &alphamv1.TestLLMKeyRequest{ApiKey: key})
	if err != nil {
		return s.unavailable(c, err), nil
	}
	if req.Body.Id != nil && (res.Status == "ok" || res.Status == "invalid") {
		if err := s.Keys.Report(c, service.KeyReport{ID: target, Status: res.Status, Error: res.Error}); err != nil {
			s.Log.Error("record key test failed", "request_id", reqID(c), "err", err)
		}
	}
	s.audit(c, actor.UserID, "llm_key.test", target, map[string]any{"ok": res.Ok, "status": res.Status})
	out := gen.TestLLMKeyResult{Ok: res.Ok, Status: gen.TestLLMKeyResultStatus(res.Status)}
	if res.Error != "" {
		out.Error = &res.Error
	}
	return gen.AdminTestLLMKey200JSONResponse(out), nil
}
