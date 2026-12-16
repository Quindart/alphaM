package middleware

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/httpx"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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

func quietLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestSessionStoreUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mr := miniredis.RunT(t)
	store := auth.NewStore(redis.NewClient(&redis.Options{Addr: mr.Addr()}), 30*24*time.Hour, 90*24*time.Hour)
	r := gin.New()
	r.Use(RequestID(), Recover(quietLogger()), SessionLoader(store, CookieName))
	r.GET("/me", RequireAuth(), func(c *gin.Context) { c.Status(200) })
	mr.Close()
	w := do(r, "GET", "/me", "", "some-sid")
	if w.Code != 503 || w.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("got %d ct=%s", w.Code, w.Header().Get("Content-Type"))
	}
	var p httpx.Problem
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil || p.Code != "session_unavailable" {
		t.Fatalf("problem: %v %+v", err, p)
	}
}

func TestRecoverBeforeAndAfterWrite(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID(), Recover(quietLogger()))
	r.GET("/early", func(c *gin.Context) { panic("early") })
	r.GET("/late", func(c *gin.Context) {
		c.String(200, "partial")
		panic("late")
	})
	w := do(r, "GET", "/early", "", "")
	if w.Code != 500 || w.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("early: %d ct=%s", w.Code, w.Header().Get("Content-Type"))
	}
	w = do(r, "GET", "/late", "", "")
	if w.Body.String() != "partial" {
		t.Fatalf("late body: %q", w.Body.String())
	}
}

func TestRequestIDValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID())
	r.GET("/x", func(c *gin.Context) { c.Status(200) })
	req := func(id string) string {
		w := httptest.NewRecorder()
		rq := httptest.NewRequest("GET", "/x", nil)
		rq.Header.Set("X-Request-ID", id)
		r.ServeHTTP(w, rq)
		return w.Header().Get("X-Request-ID")
	}
	if got := req("client-ID_1.2"); got != "client-ID_1.2" {
		t.Fatalf("valid id not echoed: %q", got)
	}
	for _, bad := range []string{strings.Repeat("a", 65), "has space", "tab\tid"} {
		got := req(bad)
		if got == bad {
			t.Fatalf("invalid id %q echoed", bad)
		}
		if _, err := uuid.Parse(got); err != nil {
			t.Fatalf("invalid id %q replaced by non-uuid %q", bad, got)
		}
	}
}

func TestOriginDenyByDefault(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID(), OriginCheck([]string{"http://localhost/", " HTTPS://App.Example.com ", "", "*"}))
	ok := func(c *gin.Context) { c.Status(200) }
	for _, m := range []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"} {
		r.Handle(m, "/o", ok)
	}
	cases := []struct {
		name, method, origin string
		want                 int
	}{
		{"PUT no origin", "PUT", "", 403},
		{"PATCH no origin", "PATCH", "", 403},
		{"DELETE no origin", "DELETE", "", 403},
		{"OPTIONS passes", "OPTIONS", "", 200},
		{"HEAD passes", "HEAD", "", 200},
		{"null origin", "POST", "null", 403},
		{"normalized allowlist", "POST", "http://localhost", 200},
		{"case-insensitive origin", "POST", "https://app.example.com", 200},
		{"wildcard ignored", "POST", "*", 403},
	}
	for _, tc := range cases {
		if w := do(r, tc.method, "/o", tc.origin, ""); w.Code != tc.want {
			t.Errorf("%s: got %d want %d", tc.name, w.Code, tc.want)
		}
	}
	w := do(r, "POST", "/o", "null", "")
	var p httpx.Problem
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil || p.Code != "bad_origin" || p.RequestID == "" {
		t.Fatalf("403 body: %v %+v", err, p)
	}
}
