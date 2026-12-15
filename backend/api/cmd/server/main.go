package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/config"
	"github.com/alpham/api/internal/handler"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/service"
	"github.com/alpham/api/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	lg := logger.New(cfg.Env)
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	ropt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		log.Fatal(err)
	}
	rdb := redis.NewClient(ropt)
	verifier, err := auth.NewOIDCVerifier(ctx, cfg.GoogleClientID)
	if err != nil {
		log.Fatal(err)
	}
	oc := &oauth2.Config{ClientID: cfg.GoogleClientID, ClientSecret: cfg.GoogleClientSecret,
		RedirectURL: cfg.GoogleRedirectURL, Endpoint: google.Endpoint, Scopes: []string{"openid", "email", "profile"}}
	repo := repository.New(pool)
	store := auth.NewStore(rdb, cfg.SessionTTL, cfg.SessionMaxAge)
	srv := &handler.Server{
		Cfg: cfg, Repo: repo, Sessions: store, Google: auth.NewGoogle(oc, verifier, rdb),
		AuthSvc: &service.Auth{Repo: repo, Sessions: store, AdminEmails: cfg.AdminEmails}, Log: lg,
	}
	r := handler.NewRouter(srv)
	go func() {
		lg.Info("http listening", "addr", cfg.HTTPAddr)
		if err := r.Run(cfg.HTTPAddr); err != nil {
			log.Fatal(err)
		}
	}()
	<-ctx.Done()
}
