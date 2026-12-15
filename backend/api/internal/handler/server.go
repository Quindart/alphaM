package handler

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/config"
	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/httpx"
	"github.com/alpham/api/internal/middleware"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/service"
	"github.com/gin-gonic/gin"
)

type Server struct {
	Cfg      *config.Config
	Repo     *repository.Repo
	Sessions *auth.Store
	Google   *auth.Google
	AuthSvc  *service.Auth
	Analysis alphamv1.AnalysisServiceClient
	Log      *slog.Logger
}

var _ gen.StrictServerInterface = (*Server)(nil)

func guard(c *gin.Context) {
	p := c.FullPath()
	switch {
	case strings.HasPrefix(p, "/api/v1/auth/google/"):
	case strings.HasPrefix(p, "/api/v1/admin/"), strings.HasPrefix(p, "/api/v1/system/"):
		middleware.RequireAuth()(c)
		if !c.IsAborted() {
			middleware.RequireRole("admin")(c)
		}
	default:
		middleware.RequireAuth()(c)
	}
}

func NewRouter(s *Server) *gin.Engine {
	r := gin.New()
	r.Use(middleware.RequestID(), middleware.Recover(s.Log), middleware.Logger(s.Log),
		middleware.OriginCheck(s.Cfg.AllowedOrigins), middleware.SessionLoader(s.Sessions, middleware.CookieName))
	r.GET("/healthz", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.GET("/readyz", func(c *gin.Context) {
		if err := s.Repo.Pool.Ping(c); err != nil {
			httpx.WriteProblem(c, http.StatusServiceUnavailable, "db_unavailable", err.Error())
			return
		}
		c.String(http.StatusOK, "ready")
	})
	gen.RegisterHandlersWithOptions(r, gen.NewStrictHandler(s, nil), gen.GinServerOptions{
		BaseURL:     "/api/v1",
		Middlewares: []gen.MiddlewareFunc{gen.MiddlewareFunc(guard)},
	})
	return r
}

func reqID(c *gin.Context) string { return c.GetString(httpx.RequestIDKey) }

func (s *Server) sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: middleware.CookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.Cfg.CookieSecure, SameSite: http.SameSiteLaxMode}
}

func (s *Server) audit(c *gin.Context, actor, action, target string, meta map[string]any) {
	if err := service.Audit(c, s.Repo, actor, action, target, c.ClientIP(), meta); err != nil {
		s.Log.Error("audit write failed", "action", action, "err", err)
	}
}
