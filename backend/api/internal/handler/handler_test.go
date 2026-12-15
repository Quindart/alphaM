package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/config"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/service"
	"github.com/alpham/api/internal/testutil"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
)

type fakeEx struct{ cfg *oauth2.Config }

func (f fakeEx) AuthCodeURL(s string, o ...oauth2.AuthCodeOption) string {
	return f.cfg.AuthCodeURL(s, o...)
}
func (f fakeEx) Exchange(_ context.Context, code string, _ ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	return (&oauth2.Token{AccessToken: "x"}).WithExtra(map[string]any{"id_token": code}), nil
}

type fakeV struct{}

func (fakeV) Verify(_ context.Context, raw string) (auth.Claims, error) {
	parts := strings.SplitN(raw, ":", 2) // "sub:email"
	if len(parts) != 2 {
		return auth.Claims{}, errors.New("bad")
	}
	return auth.Claims{Sub: parts[0], Email: parts[1], EmailVerified: true, Name: parts[0]}, nil
}

type env struct {
	r *gin.Engine
	s *Server
}

func newEnv(t *testing.T) env {
	gin.SetMode(gin.TestMode)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	cfg := &config.Config{Env: "dev", AllowedOrigins: []string{"http://localhost"}, AdminEmails: map[string]bool{"boss@x.com": true},
		SessionTTL: 30 * 24 * time.Hour, SessionMaxAge: 90 * 24 * time.Hour}
	repo := repository.New(testutil.NewPostgres(t))
	store := auth.NewStore(rdb, cfg.SessionTTL, cfg.SessionMaxAge)
	s := &Server{
		Cfg: cfg, Repo: repo, Sessions: store,
		Google:  auth.NewGoogle(fakeEx{cfg: &oauth2.Config{Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.google.com/auth"}}}, fakeV{}, rdb),
		AuthSvc: &service.Auth{Repo: repo, Sessions: store, AdminEmails: cfg.AdminEmails},
		Log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	return env{r: NewRouter(s), s: s}
}

// login thực hiện đủ luồng OAuth giả và trả cookie session.
func (e env) login(t *testing.T, sub, email string) *http.Cookie {
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/auth/google/login?redirect_to=/app/admin", nil))
	if w.Code != 302 {
		t.Fatalf("login status %d", w.Code)
	}
	loc, _ := url.Parse(w.Header().Get("Location"))
	state := loc.Query().Get("state")
	w = httptest.NewRecorder()
	e.r.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/auth/google/callback?code="+url.QueryEscape(sub+":"+email)+"&state="+state, nil))
	if w.Code != 302 || w.Header().Get("Location") != "/app/admin" {
		t.Fatalf("callback %d %q", w.Code, w.Header().Get("Location"))
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == "alpham_sid" {
			if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
				t.Fatalf("cookie attrs: %+v", c)
			}
			return c
		}
	}
	t.Fatal("no session cookie")
	return nil
}

func (e env) call(method, path string, c *http.Cookie, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Origin", "http://localhost")
	req.Header.Set("Content-Type", "application/json")
	if c != nil {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	return w
}

func TestMeAndLogout(t *testing.T) {
	e := newEnv(t)
	c := e.login(t, "s1", "joe@x.com")
	w := e.call("GET", "/api/v1/me", c, "")
	var me map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &me)
	if w.Code != 200 || me["email"] != "joe@x.com" || me["role"] != "user" {
		t.Fatalf("me: %d %s", w.Code, w.Body)
	}
	if w := e.call("POST", "/api/v1/auth/logout", c, ""); w.Code != 204 {
		t.Fatalf("logout %d", w.Code)
	}
	if w := e.call("GET", "/api/v1/me", c, ""); w.Code != 401 {
		t.Fatalf("after logout %d", w.Code)
	}
}

func TestAdminFlow(t *testing.T) {
	e := newEnv(t)
	admin := e.login(t, "a1", "boss@x.com")
	joe := e.login(t, "s1", "joe@x.com")
	if w := e.call("GET", "/api/v1/admin/users", joe, ""); w.Code != 403 {
		t.Fatalf("user on admin route: %d", w.Code)
	}
	w := e.call("GET", "/api/v1/admin/users?limit=10", admin, "")
	var page struct {
		Items []map[string]any `json:"items"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &page)
	if w.Code != 200 || len(page.Items) != 2 {
		t.Fatalf("list: %d %s", w.Code, w.Body)
	}
	var joeID string
	for _, u := range page.Items {
		if u["email"] == "joe@x.com" {
			joeID = u["id"].(string)
		}
	}
	w = e.call("PATCH", "/api/v1/admin/users/"+joeID, admin, `{"status":"disabled"}`)
	if w.Code != 200 {
		t.Fatalf("disable: %d %s", w.Code, w.Body)
	}
	if w := e.call("GET", "/api/v1/me", joe, ""); w.Code != 401 {
		t.Fatalf("disabled user's session must be revoked: %d", w.Code)
	}
	if w := e.call("PATCH", "/api/v1/admin/users/"+joeID, admin, `{"role":"root"}`); w.Code != 400 {
		t.Fatalf("invalid role must be 400: %d", w.Code)
	}
	w = e.call("GET", "/api/v1/admin/audit-logs", admin, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"user.update"`) {
		t.Fatalf("audit: %d %s", w.Code, w.Body)
	}
}

func TestHealth(t *testing.T) {
	e := newEnv(t)
	if w := e.call("GET", "/healthz", nil, ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
}
