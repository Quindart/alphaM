package main

import (
	"context"
	"log"

	"github.com/alpham/api/internal/config"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	n, err := service.SeedUsers(context.Background(), repository.New(pool), cfg.Env)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("seeded %d users", n)
}
