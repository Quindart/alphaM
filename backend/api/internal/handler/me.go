package handler

import (
	"context"
	"net/http"

	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/middleware"
	"github.com/alpham/api/internal/repository/db"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func toAPIUser(u db.User) gen.User {
	return gen.User{
		Id: uuid.UUID(u.ID.Bytes), Email: openapi_types.Email(u.Email), Name: u.Name, AvatarUrl: u.AvatarUrl,
		Role: gen.UserRole(u.Role), Status: gen.UserStatus(u.Status),
		CreatedAt: u.CreatedAt.Time, LastLoginAt: u.LastLoginAt.Time,
	}
}

func pgUUID(s string) (pgtype.UUID, bool) {
	var id pgtype.UUID
	return id, id.Scan(s) == nil
}

func (s *Server) GetMe(ctx context.Context, _ gen.GetMeRequestObject) (gen.GetMeResponseObject, error) {
	c := ctx.(*gin.Context)
	sess, _ := middleware.CurrentSession(c)
	id, _ := pgUUID(sess.UserID)
	u, err := s.Repo.Q.GetUser(c, id)
	if err != nil {
		return newProblem(reqID(c), http.StatusUnauthorized, "unauthenticated", "user not found"), nil
	}
	return gen.GetMe200JSONResponse(toAPIUser(u)), nil
}
