package main

import (
	"context"
	"errors"
	"github.com/alpham/api/internal/chat"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/config"
	"github.com/alpham/api/internal/grpc/client"
	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	grpcserver "github.com/alpham/api/internal/grpc/server"
	"github.com/alpham/api/internal/handler"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/secrets"
	"github.com/alpham/api/internal/service"
	"github.com/alpham/api/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// healthcheck is the container probe (distroless has no curl): `/server healthcheck`.
func healthcheck() int {
	c := http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get("http://127.0.0.1:8080/healthz")
	if err != nil {
		return 1
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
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
	var box *secrets.Box
	if cfg.MasterKey != "" {
		if box, err = secrets.NewBox(cfg.MasterKey); err != nil {
			log.Fatal(err)
		}
	}
	keys := &service.LLMKeys{Repo: repo, Box: box, Redis: rdb}
	integ := &service.Integrations{Repo: repo, Box: box, Redis: rdb}
	conn, analysis, err := client.DialAnalysis(cfg.AnalysisGRPCAddr)
	if err != nil {
		log.Fatal(err)
	}
	srv := &handler.Server{
		Analysis: analysis, Cfg: cfg, Repo: repo, Sessions: store, Google: auth.NewGoogle(oc, verifier, rdb),
		AuthSvc: &service.Auth{Repo: repo, Sessions: store, AdminEmails: cfg.AdminEmails}, Log: lg,
		Keys: keys, Chat: alphamv1.NewChatServiceClient(conn), Streams: chat.NewRegistry(), Runs: chat.NewRegistry(),
		Integrations: integ, Pipelines: alphamv1.NewPipelineServiceClient(conn),
	}
	srv.PipelineSvc = &service.Pipelines{Repo: repo, Redis: rdb, Validate: srv.Validator()}
	httpSrv := &http.Server{Addr: cfg.HTTPAddr, Handler: handler.NewRouter(srv),
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 120 * time.Second}
	glis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		log.Fatal(err)
	}
	gsrv := grpcserver.New(grpcserver.Deps{Keys: keys, Integrations: integ, InternalToken: cfg.InternalGRPCToken})
	errCh := make(chan error, 2)
	go func() {
		lg.Info("grpc listening", "addr", cfg.GRPCAddr)
		errCh <- gsrv.Serve(glis)
	}()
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
	stopped := make(chan struct{})
	go func() { gsrv.GracefulStop(); close(stopped) }()
	select {
	case <-stopped:
	case <-shCtx.Done():
		gsrv.Stop()
	}
	_ = conn.Close()
	pool.Close()
	_ = rdb.Close()
	if runErr != nil && !errors.Is(runErr, http.ErrServerClosed) {
		log.Fatal(runErr)
	}
}
