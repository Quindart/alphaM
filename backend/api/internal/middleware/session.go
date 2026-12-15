package middleware

import (
	"github.com/alpham/api/internal/auth"
	"github.com/gin-gonic/gin"
)

const (
	SessionKey = "session"
	CookieName = "alpham_sid"
)

func SessionLoader(store *auth.Store, cookieName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if sid, err := c.Cookie(cookieName); err == nil {
			if sess, err := store.Get(c.Request.Context(), sid); err == nil {
				c.Set(SessionKey, sess)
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
