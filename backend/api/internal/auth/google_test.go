package auth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
)

type fakeEx struct {
	gotVerifier string
	cfg         *oauth2.Config
}

// tokenServer records the code_verifier actually sent to the token endpoint.
func (f *fakeEx) tokenServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		f.gotVerifier = r.PostForm.Get("code_verifier")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"at","token_type":"Bearer","id_token":"raw-` + r.PostForm.Get("code") + `"}`))
	}))
	t.Cleanup(srv.Close)
	f.cfg.Endpoint.TokenURL = srv.URL
}

func (f *fakeEx) AuthCodeURL(state string, opts ...oauth2.AuthCodeOption) string {
	return f.cfg.AuthCodeURL(state, opts...)
}
func (f *fakeEx) Exchange(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	return f.cfg.Exchange(ctx, code, opts...)
}

type fakeVerifier struct{ claims Claims }

func (v fakeVerifier) Verify(_ context.Context, raw string) (Claims, error) {
	if raw != "raw-good" {
		return Claims{}, errors.New("bad token")
	}
	return v.claims, nil
}

func newGoogle(t *testing.T, c Claims) (*Google, *fakeEx) {
	g, ex, _ := newGoogleMR(t, c)
	return g, ex
}

func newGoogleMR(t *testing.T, c Claims) (*Google, *fakeEx, *miniredis.Miniredis) {
	mr := miniredis.RunT(t)
	ex := &fakeEx{cfg: &oauth2.Config{ClientID: "cid", Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.google.com/o/oauth2/v2/auth"}, Scopes: []string{"openid", "email", "profile"}}}
	ex.tokenServer(t)
	return NewGoogle(ex, fakeVerifier{claims: c}, redis.NewClient(&redis.Options{Addr: mr.Addr()})), ex, mr
}

func TestBeginFinishHappyPath(t *testing.T) {
	g, ex := newGoogle(t, Claims{Sub: "s1", Email: "A@x.com", EmailVerified: true, Name: "A"})
	ctx := context.Background()
	u, err := g.Begin(ctx, "/app/admin")
	if err != nil {
		t.Fatal(err)
	}
	q, _ := url.Parse(u)
	state := q.Query().Get("state")
	if state == "" || q.Query().Get("code_challenge_method") != "S256" || q.Query().Get("code_challenge") == "" {
		t.Fatalf("missing state/PKCE in %s", u)
	}
	id, redirect, err := g.Finish(ctx, "good", state)
	if err != nil || id.Sub != "s1" || id.Email != "a@x.com" || redirect != "/app/admin" || ex.gotVerifier == "" {
		t.Fatalf("finish: %v %+v %q", err, id, redirect)
	}
	if _, _, err := g.Finish(ctx, "good", state); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("state must be single-use, got %v", err)
	}
}

func TestRejectsUnverifiedEmailAndOpenRedirect(t *testing.T) {
	g, _ := newGoogle(t, Claims{Sub: "s1", Email: "a@x.com", EmailVerified: false})
	ctx := context.Background()
	u, _ := g.Begin(ctx, "https://evil.com")
	q, _ := url.Parse(u)
	_, _, err := g.Finish(ctx, "good", q.Query().Get("state"))
	if !errors.Is(err, ErrEmailNotVerified) {
		t.Fatalf("want ErrEmailNotVerified, got %v", err)
	}
	g2, _ := newGoogle(t, Claims{Sub: "s1", Email: "a@x.com", EmailVerified: true})
	u2, _ := g2.Begin(ctx, "https://evil.com")
	q2, _ := url.Parse(u2)
	_, redirect, _ := g2.Finish(ctx, "good", q2.Query().Get("state"))
	if redirect != "/app" {
		t.Fatalf("open redirect not blocked: %q", redirect)
	}
}

func TestPKCEVerifierMatchesChallenge(t *testing.T) {
	g, ex := newGoogle(t, Claims{Sub: "s1", Email: "a@x.com", EmailVerified: true})
	ctx := context.Background()
	u, _ := g.Begin(ctx, "/app")
	q, _ := url.Parse(u)
	if _, _, err := g.Finish(ctx, "good", q.Query().Get("state")); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(ex.gotVerifier))
	if ex.gotVerifier == "" || base64.RawURLEncoding.EncodeToString(sum[:]) != q.Query().Get("code_challenge") {
		t.Fatalf("verifier %q does not match challenge %q", ex.gotVerifier, q.Query().Get("code_challenge"))
	}
}

func TestStateExpiredAndUnknown(t *testing.T) {
	g, _, mr := newGoogleMR(t, Claims{Sub: "s1", Email: "a@x.com", EmailVerified: true})
	ctx := context.Background()
	u, _ := g.Begin(ctx, "/app")
	q, _ := url.Parse(u)
	mr.FastForward(11 * time.Minute)
	if _, _, err := g.Finish(ctx, "good", q.Query().Get("state")); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("expired: got %v", err)
	}
	if _, _, err := g.Finish(ctx, "good", "unknown"); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("unknown: got %v", err)
	}
}

func TestFinishVerifyFailure(t *testing.T) {
	g, _ := newGoogle(t, Claims{Sub: "s1", Email: "a@x.com", EmailVerified: true})
	ctx := context.Background()
	u, _ := g.Begin(ctx, "/app")
	q, _ := url.Parse(u)
	id, _, err := g.Finish(ctx, "bad", q.Query().Get("state"))
	if err == nil || id != (Identity{}) {
		t.Fatalf("want error and empty identity, got %v %+v", err, id)
	}
}

func TestSafeRedirect(t *testing.T) {
	keep := []string{"/app", "/app/admin", "/app/admin?x=1"}
	for _, p := range keep {
		if got := safeRedirect(p); got != p {
			t.Errorf("%q should be kept, got %q", p, got)
		}
	}
	bad := []string{"", "https://evil.com", "//evil.com", "/appevil", "/app\\evil", "/app/../x", "/app/./x", "/app//x", "/app%2f..", "javascript:alert(1)", "/app/\r\nX: y", "/app/\x7f"}
	for _, p := range bad {
		if got := safeRedirect(p); got != "/app" {
			t.Errorf("%q should fall back, got %q", p, got)
		}
	}
}
