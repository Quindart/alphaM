.PHONY: test lint run gen migrate seed sqlc gen-openapi
GOLANGCI ?= go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.6.2
SQLC ?= go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0
test: ; go test -race ./...
lint: ; $(GOLANGCI) run ./...
run: ; air -c .air.toml
sqlc: ; $(SQLC) generate
gen: ; $(SQLC) generate && $(MAKE) gen-openapi
migrate: ; set -a; . ../../.env; set +a; MIGRATIONS_DIR=migrations go run ./cmd/migrate
seed: ; set -a; . ../../.env; set +a; go run ./seeds
gen-openapi:
	npx --yes @redocly/cli@1.34.25 bundle api/root.yml -o api/openapi.yml
	npx --yes @redocly/cli@1.34.25 lint api/openapi.yml
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.4.1 -config oapi-codegen.yaml api/openapi.yml
