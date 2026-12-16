package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/alpham/api/internal/httpx"
	"github.com/gin-gonic/gin"
)

func Recover(l *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				l.Error("panic", "err", r, "stack", string(debug.Stack()), "request_id", c.GetString(httpx.RequestIDKey))
				// Headers/body already sent: appending a problem document would corrupt the response.
				if c.Writer.Written() {
					c.Abort()
					return
				}
				httpx.WriteProblem(c, http.StatusInternalServerError, "internal", "unexpected error")
			}
		}()
		c.Next()
	}
}
