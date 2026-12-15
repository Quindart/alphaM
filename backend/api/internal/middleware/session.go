package middleware

import (
	"errors"

	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/httpx"
	"github.com/gin-gonic/gin"
)

const (
	SessionKey = "session"
	CookieName = "alpham_sid"
)

func SessionLoader(store *auth.Store, cookieName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if sid, err := c.Cookie(cookieName); err == nil {
			sess, err := store.Get(c.Request.Context(), sid)
			switch {
			case err == nil:
				c.Set(SessionKey, sess)
			case errors.Is(err, auth.ErrSessionNotFound):
				// Unknown or expired session: continue anonymously.
			default:
				httpx.WriteProblem(c, 503, "session_unavailable", "session store unavailable")
				return
			}
		}
		c.Next()
	}
}

func CurrentSession(c *gin.Context) (auth.Session, bool) {
	v, ok := c.Get(SessionKey)
	if !ok {
		return auth.Session{}, false
	}
	s, ok := v.(auth.Session)
	return s, ok
}
