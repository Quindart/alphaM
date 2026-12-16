COMPOSE_DEV = docker compose -f deploy/compose/docker-compose.dev.yml
.PHONY: up down ps check-dev gen gen-check test lint migrate seed dev db-reset dev-login dev-down smoke-compose e2e-local
up: ; $(COMPOSE_DEV) up -d --wait postgres redis
down: ; $(COMPOSE_DEV) down
ps: ; $(COMPOSE_DEV) ps
check-dev: up ; ./scripts/check-dev-stack.sh
db-reset: ; $(COMPOSE_DEV) down -v && $(MAKE) up migrate seed
gen: ; $(MAKE) -C proto gen && $(MAKE) -C backend/api gen && $(MAKE) -C frontend/app gen
gen-check: gen ; git diff --exit-code
test: ; $(MAKE) -C backend/api test && $(MAKE) -C backend/analysis test && $(MAKE) -C frontend/app test
lint: ; $(MAKE) -C backend/api lint && $(MAKE) -C backend/analysis lint && $(MAKE) -C frontend/app lint
migrate: ; $(MAKE) -C backend/api migrate && $(MAKE) -C backend/analysis migrate
seed: ; $(MAKE) -C backend/api seed
# Dev login without Google: prints a DevTools snippet that sets the session cookie
dev-login: ; @cd backend/api && set -a && . ../../.env && set +a && \
	echo "document.cookie='alpham_sid='+'$$(go run ./cmd/admincli mint-session --email $${EMAIL:-dev-admin@alpham.local} --role admin)'+';path=/'"
dev: ; $(MAKE) up migrate && $(COMPOSE_DEV) --profile full up -d --build --wait
dev-down: ; $(COMPOSE_DEV) --profile full down
smoke-compose: ; ./scripts/smoke-compose.sh

e2e-local:
	@sid=$$(cd backend/api && set -a && . ../../.env && set +a && \
		go run ./cmd/admincli mint-session --email smoke@alpham.local --role admin) \
		|| { echo "e2e-local: mint-session failed (is the dev stack up? is .env present?)" >&2; exit 1; }; \
	[ -n "$$sid" ] || { echo "e2e-local: mint-session returned an empty session id" >&2; exit 1; }; \
	cd e2e && SMOKE_SID="$$sid" BASE_URL=http://localhost pnpm test
