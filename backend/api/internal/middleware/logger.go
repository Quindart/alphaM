package middleware

import (
	"log/slog"
	"time"

	"github.com/alpham/api/internal/httpx"
	"github.com/gin-gonic/gin"
)

func Logger(l *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		l.Info("http",
			"method", c.Request.Method, "path", c.FullPath(), "status", c.Writer.Status(),
			"dur_ms", time.Since(start).Milliseconds(), "request_id", c.GetString(httpx.RequestIDKey))
	}
}
