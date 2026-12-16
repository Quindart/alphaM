package middleware

import (
	"net/http"

	"github.com/alpham/api/internal/httpx"
	"github.com/gin-gonic/gin"
)

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := CurrentSession(c); !ok {
			httpx.WriteProblem(c, http.StatusUnauthorized, "unauthenticated", "login required")
			return
		}
		c.Next()
	}
}

func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		s, ok := CurrentSession(c)
		if !ok || s.Role != role {
			httpx.WriteProblem(c, http.StatusForbidden, "forbidden", role+" only")
			return
		}
		c.Next()
	}
}
