package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/config"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
	"github.com/alpham/api/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: admincli mint-session|revoke-sessions --email E [--role admin|user]")
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	email := fs.String("email", "", "user email")
	role := fs.String("role", "user", "admin|user")
	_ = fs.Parse(os.Args[2:])
	if *email == "" {
		log.Fatal("--email is required")
	}
	if *role != "admin" && *role != "user" {
		log.Fatal("--role must be admin or user")
	}
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	ropt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		log.Fatal(err)
	}
	repo := repository.New(pool)
	store := auth.NewStore(redis.NewClient(ropt), cfg.SessionTTL, cfg.SessionMaxAge)
	switch os.Args[1] {
	case "mint-session":
		// A minted sid is a valid login credential: never outside dev/test.
		if cfg.Env != "dev" && cfg.Env != "test" {
			log.Fatalf("mint-session refused: APP_ENV=%q (only dev or test)", cfg.Env)
		}
		sid, err := service.MintSession(ctx, repo, store, *email, db.UserRole(*role))
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(sid)
	case "revoke-sessions":
		u, err := repo.Q.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{GoogleSub: "cli:" + *email, Email: *email, Name: *email, Role: db.UserRoleUser})
		if err != nil {
			log.Fatal(err)
		}
		if err := store.DeleteAllForUser(ctx, service.UUIDString(u)); err != nil {
			log.Fatal(err)
		}
		fmt.Println("revoked")
	default:
		log.Fatalf("unknown command %q", os.Args[1])
	}
}
