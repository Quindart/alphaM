package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
)

var (
	ErrInvalidState     = errors.New("invalid oauth state")
	ErrEmailNotVerified = errors.New("email not verified")
)

type Identity struct{ Sub, Email, Name, Picture string }

type Claims struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

type TokenExchanger interface {
	AuthCodeURL(state string, opts ...oauth2.AuthCodeOption) string
	Exchange(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error)
}

type IDVerifier interface {
	Verify(ctx context.Context, rawIDToken string) (Claims, error)
}

type oidcVerifier struct{ v *oidc.IDTokenVerifier }

func (o oidcVerifier) Verify(ctx context.Context, raw string) (Claims, error) {
	tok, err := o.v.Verify(ctx, raw)
	if err != nil {
		return Claims{}, err
	}
	var c Claims
	err = tok.Claims(&c)
	return c, err
}

func NewOIDCVerifier(ctx context.Context, clientID string) (IDVerifier, error) {
	p, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return nil, err
	}
	return oidcVerifier{v: p.Verifier(&oidc.Config{ClientID: clientID})}, nil
}

type Google struct {
	ex  TokenExchanger
	v   IDVerifier
	rdb redis.UniversalClient
}

func NewGoogle(ex TokenExchanger, v IDVerifier, rdb redis.UniversalClient) *Google {
	return &Google{ex: ex, v: v, rdb: rdb}
}

type pendingState struct {
	Verifier   string `json:"verifier"`
	RedirectTo string `json:"redirect_to"`
}

// safeRedirect only allows internal paths equal to /app or under /app/.
func safeRedirect(p string) string {
	const fallback = "/app"
	if p != "/app" && !strings.HasPrefix(p, "/app/") {
		return fallback
	}
	if strings.Contains(p, "\\") || strings.Contains(p, "//") {
		return fallback
	}
	for _, r := range p {
		if r < 0x20 || r == 0x7f {
			return fallback
		}
	}
	u, err := url.Parse(p)
	if err != nil || u.Scheme != "" || u.Host != "" || u.Opaque != "" {
		return fallback
	}
	for _, seg := range strings.Split(u.Path, "/") {
		if seg == "." || seg == ".." {
			return fallback
		}
	}
	return p
}

func (g *Google) Begin(ctx context.Context, redirectTo string) (string, error) {
	state, err := randomID()
	if err != nil {
		return "", err
	}
	verifier := oauth2.GenerateVerifier()
	b, _ := json.Marshal(pendingState{Verifier: verifier, RedirectTo: safeRedirect(redirectTo)})
	if err := g.rdb.Set(ctx, "oauth:state:"+state, b, 10*time.Minute).Err(); err != nil {
		return "", err
	}
	return g.ex.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)), nil
}

func (g *Google) Finish(ctx context.Context, code, state string) (Identity, string, error) {
	b, err := g.rdb.GetDel(ctx, "oauth:state:"+state).Bytes()
	if err != nil {
		return Identity{}, "", ErrInvalidState
	}
	var ps pendingState
	if err := json.Unmarshal(b, &ps); err != nil {
		return Identity{}, "", ErrInvalidState
	}
	tok, err := g.ex.Exchange(ctx, code, oauth2.VerifierOption(ps.Verifier))
	if err != nil {
		return Identity{}, "", err
	}
	raw, _ := tok.Extra("id_token").(string)
	c, err := g.v.Verify(ctx, raw)
	if err != nil {
		return Identity{}, "", err
	}
	if !c.EmailVerified {
		return Identity{}, "", ErrEmailNotVerified
	}
	return Identity{Sub: c.Sub, Email: strings.ToLower(c.Email), Name: c.Name, Picture: c.Picture}, ps.RedirectTo, nil
}
