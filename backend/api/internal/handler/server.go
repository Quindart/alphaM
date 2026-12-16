package handler

import (
	"github.com/alpham/api/internal/chat"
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
	Cfg          *config.Config
	Repo         *repository.Repo
	Sessions     *auth.Store
	Google       *auth.Google
	AuthSvc      *service.Auth
	Analysis     alphamv1.AnalysisServiceClient
	Log          *slog.Logger
	Keys         *service.LLMKeys
	Chat         alphamv1.ChatServiceClient
	Streams      *chat.Registry
	Runs         *chat.Registry
	Integrations *service.Integrations
	Pipelines    alphamv1.PipelineServiceClient
	PipelineSvc  *service.Pipelines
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
	r.Use(middleware.RequestID(), middleware.Recover(s.Log), middleware.Logger(s.Log), s.handlerErrors(),
		middleware.OriginCheck(s.Cfg.AllowedOrigins), middleware.SessionLoader(s.Sessions, middleware.CookieName))
	r.GET("/healthz", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.GET("/readyz", func(c *gin.Context) {
		if err := s.Repo.Pool.Ping(c); err != nil {
			s.Log.Error("readyz: db ping failed", "request_id", reqID(c), "err", err)
			httpx.WriteProblem(c, http.StatusServiceUnavailable, "db_unavailable", "database unavailable")
			return
		}
		c.String(http.StatusOK, "ready")
	})
	gen.RegisterHandlersWithOptions(r, gen.NewStrictHandler(s, nil), gen.GinServerOptions{
		BaseURL: "/api/v1",
		ErrorHandler: func(c *gin.Context, _ error, _ int) {
			httpx.WriteProblem(c, http.StatusBadRequest, "bad_request", "invalid parameter")
		},
		Middlewares: []gen.MiddlewareFunc{gen.MiddlewareFunc(guard)},
	})
	r.HandleMethodNotAllowed = true
	r.NoRoute(func(c *gin.Context) { httpx.WriteProblem(c, http.StatusNotFound, "not_found", "route not found") })
	r.NoMethod(func(c *gin.Context) {
		httpx.WriteProblem(c, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	})
	return r
}

// handlerErrors turns errors the generated strict handlers attach to the
// context (bad JSON body, handler errors) into problem+json responses.
func (s *Server) handlerErrors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if c.Writer.Written() || len(c.Errors) == 0 {
			return
		}
		if c.Writer.Status() == http.StatusBadRequest {
			httpx.WriteProblem(c, http.StatusBadRequest, "bad_request", "invalid request body")
			return
		}
		s.Log.Error("handler error", "request_id", reqID(c), "err", c.Errors.Last().Err)
		httpx.WriteProblem(c, http.StatusInternalServerError, "internal", "internal error")
	}
}

func reqID(c *gin.Context) string { return c.GetString(httpx.RequestIDKey) }

func (s *Server) sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: middleware.CookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.Cfg.CookieSecure, SameSite: http.SameSiteLaxMode}
}

const (
	oauthCookieName   = "alpham_oauth"
	oauthCookieMaxAge = 600
)

// oauthCookie binds the OAuth state to the browser that started the login.
func (s *Server) oauthCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: oauthCookieName, Value: value, Path: "/api/v1/auth/google", MaxAge: maxAge,
		HttpOnly: true, Secure: s.Cfg.CookieSecure, SameSite: http.SameSiteLaxMode}
}

func (s *Server) audit(c *gin.Context, actor, action, target string, meta map[string]any) {
	if err := service.Audit(c, s.Repo, actor, action, target, c.ClientIP(), meta); err != nil {
		s.Log.Error("audit write failed", "action", action, "err", err)
	}
}

// internal logs err and returns a 500 problem with a fixed, non-leaking detail.
func (s *Server) internal(c *gin.Context, code string, err error) problemResp {
	s.Log.Error("request failed", "request_id", reqID(c), "code", code, "err", err)
	return newProblem(reqID(c), http.StatusInternalServerError, code, "internal error")
}
