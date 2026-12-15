package middleware

import (
	"net/http"

	"github.com/alpham/api/internal/httpx"
	"github.com/gin-gonic/gin"
)

func OriginCheck(allowed []string) gin.HandlerFunc {
	ok := map[string]bool{}
	for _, o := range allowed {
		ok[o] = true
	}
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			if !ok[c.GetHeader("Origin")] {
				httpx.WriteProblem(c, http.StatusForbidden, "bad_origin", "origin not allowed")
				return
			}
		}
		c.Next()
	}
}
