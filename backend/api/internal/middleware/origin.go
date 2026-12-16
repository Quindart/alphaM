package middleware

import (
	"net/http"
	"strings"

	"github.com/alpham/api/internal/httpx"
	"github.com/gin-gonic/gin"
)

// safeMethods are exempt from the Origin check; every other method is denied by default.
var safeMethods = map[string]bool{
	http.MethodGet:     true,
	http.MethodHead:    true,
	http.MethodOptions: true,
}

func normalizeOrigin(s string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), "/")
}

// OriginCheck rejects state-changing requests whose Origin is not allowlisted.
// A missing Origin is rejected; there is deliberately no Referer fallback.
func OriginCheck(allowed []string) gin.HandlerFunc {
	ok := map[string]bool{}
	for _, o := range allowed {
		n := normalizeOrigin(o)
		if n == "" || n == "*" {
			continue
		}
		ok[n] = true
	}
	return func(c *gin.Context) {
		if !safeMethods[c.Request.Method] && !ok[normalizeOrigin(c.GetHeader("Origin"))] {
			httpx.WriteProblem(c, http.StatusForbidden, "bad_origin", "origin not allowed")
			return
		}
		c.Next()
	}
}
