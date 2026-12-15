.PHONY: test lint run gen migrate seed sqlc gen-openapi
SQLC ?= go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0
MIGRATE ?= go run -tags 'pgx5' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.0
MIGRATE_URL ?= $(shell grep ^DATABASE_URL_API ../../.env 2>/dev/null | cut -d= -f2- | sed 's|^postgres://|pgx5://|')
test: ; go test -race ./...
lint: ; golangci-lint run ./...
run: ; air -c .air.toml
sqlc: ; $(SQLC) generate
gen: ; $(SQLC) generate && $(MAKE) gen-openapi
migrate: ; $(MIGRATE) -path migrations -database "$(MIGRATE_URL)&x-migrations-table=core.schema_migrations" up
seed: ; set -a; . ../../.env; set +a; go run ./seeds
gen-openapi:
	npx --yes @redocly/cli@1.34.25 bundle api/root.yml -o api/openapi.yml
	npx --yes @redocly/cli@1.34.25 lint api/openapi.yml
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.4.1 -config oapi-codegen.yaml api/openapi.yml
