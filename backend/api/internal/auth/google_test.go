package auth

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
)

type fakeEx struct {
	gotVerifier string
	cfg         *oauth2.Config
}

func (f *fakeEx) AuthCodeURL(state string, opts ...oauth2.AuthCodeOption) string {
	return f.cfg.AuthCodeURL(state, opts...)
}
func (f *fakeEx) Exchange(_ context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	// oauth2.VerifierOption đặt code_verifier; dùng cfg giả để đọc lại qua URL không khả thi,
	// nên fake chỉ ghi nhận số option và trả token có id_token.
	if len(opts) == 0 {
		return nil, errors.New("missing PKCE verifier")
	}
	f.gotVerifier = "set"
	return (&oauth2.Token{AccessToken: "at"}).WithExtra(map[string]any{"id_token": "raw-" + code}), nil
}

type fakeVerifier struct{ claims Claims }

func (v fakeVerifier) Verify(_ context.Context, raw string) (Claims, error) {
	if raw != "raw-good" {
		return Claims{}, errors.New("bad token")
	}
	return v.claims, nil
}

func newGoogle(t *testing.T, c Claims) (*Google, *fakeEx) {
	mr := miniredis.RunT(t)
	ex := &fakeEx{cfg: &oauth2.Config{ClientID: "cid", Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.google.com/o/oauth2/v2/auth"}, Scopes: []string{"openid", "email", "profile"}}}
	return NewGoogle(ex, fakeVerifier{claims: c}, redis.NewClient(&redis.Options{Addr: mr.Addr()})), ex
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
