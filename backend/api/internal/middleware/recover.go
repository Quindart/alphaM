package middleware

import (
	"log/slog"
	"net/http"

	"github.com/alpham/api/internal/httpx"
	"github.com/gin-gonic/gin"
)

func Recover(l *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				l.Error("panic", "err", r, "request_id", c.GetString(httpx.RequestIDKey))
				httpx.WriteProblem(c, http.StatusInternalServerError, "internal", "unexpected error")
			}
		}()
		c.Next()
	}
}
