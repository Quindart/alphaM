.PHONY: test lint run gen migrate seed sqlc
SQLC ?= go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0
MIGRATE ?= go run -tags 'pgx5' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.0
MIGRATE_URL ?= $(shell grep ^DATABASE_URL_API ../../.env 2>/dev/null | cut -d= -f2- | sed 's|^postgres://|pgx5://|')
test: ; go test -race ./...
lint: ; golangci-lint run ./...
run: ; air -c .air.toml
sqlc: ; $(SQLC) generate
gen: ; $(SQLC) generate && $(MAKE) gen-openapi
migrate: ; $(MIGRATE) -path migrations -database "$(MIGRATE_URL)&x-migrations-table=core.schema_migrations" up
seed: ; go run ./seeds
