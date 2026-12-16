package handler

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/alpham/api/internal/chat"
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
	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/httpx"
	"github.com/alpham/api/internal/middleware"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/secrets"
	"github.com/alpham/api/internal/service"
	"github.com/alpham/api/internal/testutil"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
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
	mr *miniredis.Miniredis
	r  *gin.Engine
	s  *Server
}

func newEnv(t *testing.T) env {
	gin.SetMode(gin.TestMode)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	cfg := &config.Config{Env: "dev", AllowedOrigins: []string{"http://localhost"}, AdminEmails: map[string]bool{"boss@x.com": true},
		SessionTTL: 30 * 24 * time.Hour, SessionMaxAge: 90 * 24 * time.Hour}
	repo := repository.New(testutil.NewPostgres(t))
	box, err := secrets.NewBox(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{9}, 32)))
	if err != nil {
		t.Fatal(err)
	}
	cfg.UploadsDir = t.TempDir()
	store := auth.NewStore(rdb, cfg.SessionTTL, cfg.SessionMaxAge)
	s := &Server{
		Cfg: cfg, Repo: repo, Sessions: store,
		Google:       auth.NewGoogle(fakeEx{cfg: &oauth2.Config{Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.google.com/auth"}}}, fakeV{}, rdb),
		AuthSvc:      &service.Auth{Repo: repo, Sessions: store, AdminEmails: cfg.AdminEmails},
		Log:          slog.New(slog.NewTextHandler(io.Discard, nil)),
		Keys:         &service.LLMKeys{Repo: repo, Box: box, Redis: rdb},
		Integrations: &service.Integrations{Repo: repo, Box: box, Redis: rdb},
		Streams:      chat.NewRegistry(),
		Runs:         chat.NewRegistry(),
	}
	s.PipelineSvc = &service.Pipelines{Repo: repo, Redis: rdb, Validate: s.Validator()}
	return env{mr: mr, r: NewRouter(s), s: s}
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
	w = e.callback(sub, email, state, w.Result().Cookies())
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

func (e env) callback(sub, email, state string, cookies []*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", "/api/v1/auth/google/callback?code="+url.QueryEscape(sub+":"+email)+"&state="+state, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	return w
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

func isProblem(w *httptest.ResponseRecorder) bool {
	return strings.HasPrefix(w.Header().Get("Content-Type"), "application/problem+json")
}

func TestErrorPathsAreProblems(t *testing.T) {
	e := newEnv(t)
	admin := e.login(t, "a1", "boss@x.com")
	w := e.call("GET", "/api/v1/admin/users", admin, "")
	var page struct{ Items []map[string]any }
	_ = json.Unmarshal(w.Body.Bytes(), &page)
	id := page.Items[0]["id"].(string)
	for name, w := range map[string]*httptest.ResponseRecorder{
		"bad json":  e.call("PATCH", "/api/v1/admin/users/"+id, admin, "{"),
		"bad limit": e.call("GET", "/api/v1/admin/users?limit=abc", admin, ""),
		"bad uuid":  e.call("PATCH", "/api/v1/admin/users/nope", admin, "{}"),
	} {
		if w.Code != 400 || !isProblem(w) {
			t.Fatalf("%s: %d %s %s", name, w.Code, w.Header().Get("Content-Type"), w.Body)
		}
	}
	if w := e.call("GET", "/api/v1/nope", nil, ""); w.Code != 404 || !isProblem(w) {
		t.Fatalf("404: %d %s", w.Code, w.Body)
	}
	if w := e.call("DELETE", "/api/v1/me", admin, ""); w.Code != 405 || !isProblem(w) {
		t.Fatalf("405: %d %s", w.Code, w.Body)
	}
}

func TestRevocationFailureIs500(t *testing.T) {
	e := newEnv(t)
	admin := e.login(t, "a1", "boss@x.com")
	joe := e.login(t, "s1", "joe@x.com")
	// Via the router the session loader fails first: must not be a success.
	e.mr.SetError("boom")
	if w := e.call("POST", "/api/v1/auth/logout", admin, ""); w.Code < 500 {
		t.Fatalf("logout with redis down: %d", w.Code)
	}
	// Direct handler calls reach the revoke branch.
	mk := func() *gin.Context {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("POST", "/", nil)
		c.Set(httpx.RequestIDKey, "r1")
		return c
	}
	e.mr.SetError("")
	as, err := e.s.Sessions.Get(context.Background(), admin.Value)
	if err != nil {
		t.Fatal(err)
	}
	e.mr.SetError("boom")
	c := mk()
	c.Set(middleware.SessionKey, as)
	resp, _ := e.s.AuthLogout(c, gen.AuthLogoutRequestObject{})
	if p, ok := resp.(problemResp); !ok || p.p.Status != 500 || p.p.Code != "revoke_failed" || p.p.Detail != "internal error" {
		t.Fatalf("logout: %#v", resp)
	}
	resp2, _ := e.s.AuthLogoutAll(c, gen.AuthLogoutAllRequestObject{})
	if p, ok := resp2.(problemResp); !ok || p.p.Code != "revoke_failed" {
		t.Fatalf("logout all: %#v", resp2)
	}
	e.mr.SetError("")
	w := e.call("GET", "/api/v1/admin/users", admin, "")
	var page struct{ Items []map[string]any }
	_ = json.Unmarshal(w.Body.Bytes(), &page)
	var joeID string
	for _, u := range page.Items {
		if u["email"] == "joe@x.com" {
			joeID = u["id"].(string)
		}
	}
	_ = joe
	e.mr.SetError("boom")
	c = mk()
	c.Set(middleware.SessionKey, as)
	uid := uuid.MustParse(joeID)
	st := gen.AdminUpdateUserRequestStatus("disabled")
	r3, _ := e.s.AdminUpdateUser(c, gen.AdminUpdateUserRequestObject{Id: uid, Body: &gen.AdminUpdateUserJSONRequestBody{Status: &st}})
	if p, ok := r3.(problemResp); !ok || p.p.Status != 500 || p.p.Code != "revoke_failed" {
		t.Fatalf("patch: %#v", r3)
	}
}

func TestRoleChangeRevokeRetry(t *testing.T) {
	e := newEnv(t)
	admin := e.login(t, "a1", "boss@x.com")
	joe := e.login(t, "s1", "joe@x.com")
	as, err := e.s.Sessions.Get(context.Background(), admin.Value)
	if err != nil {
		t.Fatal(err)
	}
	w := e.call("GET", "/api/v1/admin/users", admin, "")
	var page struct{ Items []map[string]any }
	_ = json.Unmarshal(w.Body.Bytes(), &page)
	var joeID string
	for _, u := range page.Items {
		if u["email"] == "joe@x.com" {
			joeID = u["id"].(string)
		}
	}
	role := gen.AdminUpdateUserRequestRole("admin")
	req := gen.AdminUpdateUserRequestObject{Id: uuid.MustParse(joeID), Body: &gen.AdminUpdateUserJSONRequestBody{Role: &role}}
	mk := func() *gin.Context {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("PATCH", "/", nil)
		c.Set(httpx.RequestIDKey, "r1")
		c.Set(middleware.SessionKey, as)
		return c
	}
	e.mr.SetError("boom")
	r1, _ := e.s.AdminUpdateUser(mk(), req)
	if p, ok := r1.(problemResp); !ok || p.p.Code != "revoke_failed" || p.p.Status != 500 {
		t.Fatalf("first: %#v", r1)
	}
	e.mr.SetError("")
	if s, _ := e.s.Sessions.Get(context.Background(), joe.Value); s.Role != "user" {
		t.Fatalf("role should still be stale: %q", s.Role)
	}
	r2, _ := e.s.AdminUpdateUser(mk(), req)
	if _, ok := r2.(gen.AdminUpdateUser200JSONResponse); !ok {
		t.Fatalf("retry: %#v", r2)
	}
	if s, _ := e.s.Sessions.Get(context.Background(), joe.Value); s.Role != "admin" {
		t.Fatalf("retry must update live session role, got %q", s.Role)
	}
	al := e.call("GET", "/api/v1/admin/audit-logs", admin, "")
	if !strings.Contains(al.Body.String(), `"revoke_failed":true`) {
		t.Fatalf("audit lacks revoke_failed: %s", al.Body)
	}
}

func startLogin(t *testing.T, e env) (state string, cookies []*http.Cookie) {
	t.Helper()
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/auth/google/login", nil))
	loc, _ := url.Parse(w.Header().Get("Location"))
	return loc.Query().Get("state"), w.Result().Cookies()
}

func TestLoginSetsOAuthStateCookie(t *testing.T) {
	e := newEnv(t)
	state, cookies := startLogin(t, e)
	var got *http.Cookie
	for _, c := range cookies {
		if c.Name == "alpham_oauth" {
			got = c
		}
	}
	if got == nil || got.Value != state || !got.HttpOnly || got.SameSite != http.SameSiteLaxMode ||
		got.Path != "/api/v1/auth/google" || got.MaxAge != 600 {
		t.Fatalf("oauth cookie: %+v (state %q)", got, state)
	}
}

func TestCallbackRequiresMatchingStateCookie(t *testing.T) {
	e := newEnv(t)
	state, _ := startLogin(t, e)
	// no cookie
	w := e.callback("s1", "joe@x.com", state, nil)
	if w.Code != 400 || !strings.Contains(w.Body.String(), "invalid_state") {
		t.Fatalf("no cookie: %d %s", w.Code, w.Body)
	}
	cleared := false
	for _, c := range w.Result().Cookies() {
		cleared = cleared || (c.Name == "alpham_oauth" && c.MaxAge < 0)
	}
	if !cleared {
		t.Fatal("callback must clear the oauth cookie")
	}
	// mismatched cookie (state is still valid in Redis, so only the binding blocks it)
	state, _ = startLogin(t, e)
	w = e.callback("s1", "joe@x.com", state, []*http.Cookie{{Name: "alpham_oauth", Value: "other"}})
	if w.Code != 400 || !strings.Contains(w.Body.String(), "invalid_state") {
		t.Fatalf("mismatch: %d %s", w.Code, w.Body)
	}
	// matching cookie
	state, cookies := startLogin(t, e)
	w = e.callback("s1", "joe@x.com", state, cookies)
	if w.Code != 302 {
		t.Fatalf("match: %d %s", w.Code, w.Body)
	}
}

func TestCallbackEmailConflict(t *testing.T) {
	e := newEnv(t)
	e.login(t, "s1", "joe@x.com")
	state, cookies := startLogin(t, e)
	w := e.callback("other-sub", "joe@x.com", state, cookies)
	if w.Code != 409 || !strings.Contains(w.Body.String(), "email_conflict") {
		t.Fatalf("conflict: %d %s", w.Code, w.Body)
	}
}

// cookies remembered by name so helpers can call as a user.
var sessionsByName = map[*Server]map[string]*http.Cookie{}

func (e env) remember(name string, c *http.Cookie) {
	if sessionsByName[e.s] == nil {
		sessionsByName[e.s] = map[string]*http.Cookie{}
	}
	sessionsByName[e.s][name] = c
}

func (e env) cookieFor(name string) *http.Cookie { return sessionsByName[e.s][name] }

func uuidOf(id pgtype.UUID) string { return uuid.UUID(id.Bytes).String() }
