package middleware

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/alpham/api/internal/auth"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func setup(t *testing.T) (*gin.Engine, *auth.Store) {
	gin.SetMode(gin.TestMode)
	mr := miniredis.RunT(t)
	store := auth.NewStore(redis.NewClient(&redis.Options{Addr: mr.Addr()}), 30*24*time.Hour, 90*24*time.Hour)
	r := gin.New()
	l := slog.New(slog.NewTextHandler(io.Discard, nil))
	r.Use(RequestID(), Recover(l), Logger(l), OriginCheck([]string{"http://localhost"}), SessionLoader(store, CookieName))
	r.GET("/public", func(c *gin.Context) { c.String(200, c.GetString("request_id")) })
	r.POST("/write", RequireAuth(), func(c *gin.Context) { c.Status(204) })
	r.GET("/admin", RequireAuth(), RequireRole("admin"), func(c *gin.Context) { c.Status(200) })
	r.GET("/panic", func(c *gin.Context) { panic("boom") })
	return r, store
}

func do(r http.Handler, method, path, origin, sid string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if sid != "" {
		req.AddCookie(&http.Cookie{Name: CookieName, Value: sid})
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRequestIDAndRecover(t *testing.T) {
	r, _ := setup(t)
	w := do(r, "GET", "/public", "", "")
	if w.Body.String() == "" || w.Header().Get("X-Request-ID") != w.Body.String() {
		t.Fatalf("request id: %q %q", w.Body.String(), w.Header().Get("X-Request-ID"))
	}
	if w := do(r, "GET", "/panic", "", ""); w.Code != 500 || w.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("recover: %d", w.Code)
	}
}

func TestOriginAndAuth(t *testing.T) {
	r, store := setup(t)
	user, _ := store.Create(context.Background(), "u1", "user", "", "")
	admin, _ := store.Create(context.Background(), "u2", "admin", "", "")
	cases := []struct {
		name, method, path, origin, sid string
		want                            int
	}{
		{"write no origin", "POST", "/write", "", user.ID, 403},
		{"write evil origin", "POST", "/write", "https://evil.com", user.ID, 403},
		{"write no session", "POST", "/write", "http://localhost", "", 401},
		{"write ok", "POST", "/write", "http://localhost", user.ID, 204},
		{"admin as user", "GET", "/admin", "", user.ID, 403},
		{"admin ok", "GET", "/admin", "", admin.ID, 200},
		{"bad cookie", "GET", "/admin", "", "nope", 401},
	}
	for _, tc := range cases {
		if w := do(r, tc.method, tc.path, tc.origin, tc.sid); w.Code != tc.want {
			t.Errorf("%s: got %d want %d", tc.name, w.Code, tc.want)
		}
	}
}
