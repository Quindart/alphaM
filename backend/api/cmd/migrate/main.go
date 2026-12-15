package main

import (
	"errors"
	"log"
	"os"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	url := os.Getenv("DATABASE_URL_API")
	if url == "" {
		log.Fatal("DATABASE_URL_API is required")
	}
	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	dsn := "pgx5" + strings.TrimPrefix(strings.TrimPrefix(url, "postgresql"), "postgres") + sep + "x-migrations-table=core.schema_migrations"
	dir := os.Getenv("MIGRATIONS_DIR")
	if dir == "" {
		dir = "/migrations"
	}
	m, err := migrate.New("file://"+dir, dsn)
	if err != nil {
		log.Fatal(err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatal(err)
	}
	v, dirty, _ := m.Version()
	log.Printf("core migrations at version %d dirty=%v", v, dirty)
}
