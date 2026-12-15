package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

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
	httpSrv := &http.Server{Addr: cfg.HTTPAddr, Handler: handler.NewRouter(srv),
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 120 * time.Second}
	errCh := make(chan error, 1)
	go func() {
		lg.Info("http listening", "addr", cfg.HTTPAddr)
		errCh <- httpSrv.ListenAndServe()
	}()
	var runErr error
	select {
	case <-ctx.Done():
	case runErr = <-errCh:
	}
	shCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shCtx); err != nil {
		lg.Error("shutdown", "err", err)
	}
	pool.Close()
	_ = rdb.Close()
	if runErr != nil && !errors.Is(runErr, http.ErrServerClosed) {
		log.Fatal(runErr)
	}
}
