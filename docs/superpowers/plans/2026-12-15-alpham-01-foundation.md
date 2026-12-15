# AlphaM #1 Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Dựng khung chạy được end-to-end: Go API (Gin) + Python analysis (Flask + gRPC) + React SPA + landing, đăng nhập Google, session Redis, phân quyền admin/user, OpenAPI spec-first, gRPC 2 chiều, Docker/NGINX, Jenkins CI/CD.

**Architecture:** Monorepo điều phối bằng Makefile. HTTP contract = `backend/api/api/openapi.yml` (oapi-codegen → Go, orval → FE). gRPC contract = `proto/` (buf → Go + Python). Postgres 1 instance, 2 schema (`core` do Go/golang-migrate, `analysis` do Python/alembic). Redis giữ session.

**Tech Stack:** Go 1.23, Gin, oapi-codegen v2, sqlc, golang-migrate, go-redis v9, coreos/go-oidc v3, testcontainers-go · Python 3.12, uv, Flask 3, grpcio, SQLAlchemy 2, alembic, pytest · Node 22, pnpm, Vite, React 18, TypeScript, TanStack Router/Query v5, zustand, zod, react-hook-form, tailwindcss, shadcn-ui, orval, vitest, MSW, Playwright · Astro · Docker, NGINX, Jenkins · buf.

**Spec:** `docs/superpowers/specs/2026-12-15-alpham-01-foundation-design.md`

## Global Constraints

- Go module: `github.com/alpham/api` (thư mục `backend/api`); Python package: `app` (thư mục `backend/analysis`).
- Prefix HTTP: `/api/v1`. Lỗi: RFC 7807 `application/problem+json` với `{type, title, status, detail, code, request_id}`.
- Cookie: `alpham_sid`, `HttpOnly; Secure; SameSite=Lax; Path=/`. Dev (`APP_ENV=dev`) cho phép `Secure=false`.
- Session: TTL 30 ngày trượt; từ chối nếu `now - created_at > 90 ngày`.
- Redis keys: `oauth:state:<state>` (10 phút), `session:<sid>`, `user_sessions:<user_id>`.
- gRPC: Python `analysis:50051` (`AnalysisService`), Go `api:50052` (`MarketDataService`); metadata `x-user-id`, `x-user-role`, `x-request-id`; deadline mặc định 5s, stream 120s.
- Code sinh ra được commit; `make gen && git diff --exit-code` phải sạch.
- Secret chỉ trong `.env` (gitignore); repo chỉ có `.env.example` để trống.
- **Lệch so với spec (có chủ đích):**
  - Seed mã/OHLCV giả (spec 7.4) dời sang plan #3, vì schema bảng mã/nến do #3 quyết định. Seed #1 chỉ gồm user.
  - Bỏ `SESSION_SECRET` (spec 8): session id là 32 byte ngẫu nhiên lưu ở Redis, không ký nên không cần secret.
  - `make dev` (spec 7.5) chạy full stack bằng Docker ở `http://localhost:80` để khớp redirect URI Google đã đăng ký. Muốn hot-reload: chạy `make -C backend/api run`, `make -C backend/analysis run`, `pnpm dev` trong `frontend/app` (Vite proxy `/api` → :8080) và đăng nhập bằng `make dev-login` thay cho Google.
- Vai trò subagent mỗi task ghi ở dòng **Role**.

## File Structure

```
Makefile, .env.example, .editorconfig, .dockerignore
proto/{buf.yaml, buf.gen.yaml, Makefile}, proto/alpham/v1/{common,analysis,marketdata}.proto
scripts/{check-dev-stack.sh, fix-py-grpc-imports.sh, contract-grpc.sh, smoke-compose.sh}
deploy/compose/docker-compose.{dev,edge}.yml, deploy/compose/docker-compose.yml   # staging+prod dùng chung, khác -p/--env-file
deploy/postgres/init/{01-roles.sql, 02-passwords.sh}
deploy/nginx/{web.conf, edge.conf}
deploy/jenkins/Jenkinsfile, deploy/scripts/{deploy.sh, rollback.sh, backup.sh, test/...}, deploy/README.md
backend/api/
  go.mod, Makefile, Dockerfile, .air.toml, sqlc.yaml, oapi-codegen.yaml, redocly.yaml
  api/{openapi.yml (bundled), root.yml, paths/*.yml, schemas/*.yml, openapi_test.go}
  cmd/{server, migrate, admincli}/main.go
  internal/config/config.go
  internal/httpx/problem.go            # RFC7807
  internal/auth/{session.go, google.go}
  internal/middleware/{requestid.go, logger.go, recover.go, origin.go, session.go, rbac.go}
  internal/repository/{queries/*.sql, db/ (sqlc gen), repo.go}
  internal/service/{auth.go, audit.go, seed.go}
  internal/handler/{server.go, responses.go, auth.go, me.go, admin.go, system.go, sse.go, gen/api.gen.go}
  internal/grpc/{server/marketdata.go, client/analysis.go, gen/...}
  internal/testutil/pg.go
  pkg/logger/logger.go
  migrations/000001_init.{up,down}.sql
  seeds/seed.go
backend/analysis/
  pyproject.toml, uv.lock, Makefile, Dockerfile, alembic.ini
  app/{__init__.py, config.py, db.py, main.py, grpc_server.py}
  app/controllers/{health.py, analysis_servicer.py}
  app/grpc/{gen/..., client.py}
  app/{views, models, services}/__init__.py
  migrations/{env.py, script.py.mako, versions/0001_baseline.py}
  tests/...
frontend/app/       Vite SPA, feature-based: src/features/{auth, shell, profile, admin, system}, src/lib/{api, sse.ts}
frontend/landing/   Astro
frontend/Dockerfile (build cả hai → image nginx "web")
e2e/                Playwright smoke
```

---
### Task 1: Repo scaffold + Postgres/Redis dev stack

**Role:** Senior Golang Backend (devops)

**Files:**
- Create: `Makefile`, `.env.example`, `.editorconfig`, `deploy/compose/docker-compose.dev.yml`, `deploy/postgres/init/01-roles.sql`, `scripts/check-dev-stack.sh`

**Interfaces:**
- Produces: `make up` / `make down` / `make ps`; Postgres `localhost:5432` DB `alpham` với schema `core`, `analysis`, extension `vector`; role `alpham_api` (chỉ `core`), `alpham_analysis` (chỉ `analysis`); Redis `localhost:6379`.

- [ ] **Step 1: Viết script kiểm tra (test) trước**

`scripts/check-dev-stack.sh`:
```bash
#!/usr/bin/env bash
set -euo pipefail
PG="docker compose -f deploy/compose/docker-compose.dev.yml exec -T postgres"
$PG psql -U postgres -d alpham -tAc "select string_agg(nspname, ',' order by nspname) from pg_namespace where nspname in ('core','analysis')" | grep -qx "analysis,core"
$PG psql -U postgres -d alpham -tAc "select 1 from pg_extension where extname='vector'" | grep -qx 1
# alpham_api không được đọc schema analysis
if $PG psql "postgresql://alpham_api:alpham_api@localhost/alpham" -tAc "create table analysis.x(i int)" 2>/dev/null; then echo "FAIL: api wrote analysis"; exit 1; fi
$PG psql "postgresql://alpham_api:alpham_api@localhost/alpham" -tAc "create table core._probe(i int); drop table core._probe;"
docker compose -f deploy/compose/docker-compose.dev.yml exec -T redis redis-cli ping | grep -qx PONG
echo "dev stack OK"
```

- [ ] **Step 2: Chạy để thấy fail**

Run: `chmod +x scripts/check-dev-stack.sh && ./scripts/check-dev-stack.sh`
Expected: FAIL (compose file chưa tồn tại).

- [ ] **Step 3: Viết compose, init SQL, Makefile, .env.example**

`deploy/compose/docker-compose.dev.yml`:
```yaml
name: alpham-dev
services:
  postgres:
    image: pgvector/pgvector:pg16
    environment:
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: alpham
    ports: ["5432:5432"]
    volumes:
      - pgdata:/var/lib/postgresql/data
      - ../postgres/init:/docker-entrypoint-initdb.d:ro
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres -d alpham"]
      interval: 5s
      retries: 20
  redis:
    image: redis:7-alpine
    command: ["redis-server", "--appendonly", "yes"]
    ports: ["6379:6379"]
    volumes: [redisdata:/data]
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      retries: 20
volumes:
  pgdata: {}
  redisdata: {}
```

`deploy/postgres/init/01-roles.sql` (mật khẩu dev; staging/prod đổi bằng biến môi trường ở Task 14):
```sql
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS unaccent;
CREATE SCHEMA IF NOT EXISTS core;
CREATE SCHEMA IF NOT EXISTS analysis;
CREATE ROLE alpham_api LOGIN PASSWORD 'alpham_api';
CREATE ROLE alpham_analysis LOGIN PASSWORD 'alpham_analysis';
REVOKE ALL ON SCHEMA public FROM PUBLIC;
GRANT USAGE, CREATE ON SCHEMA core TO alpham_api;
GRANT USAGE, CREATE ON SCHEMA analysis TO alpham_analysis;
ALTER ROLE alpham_api SET search_path = core;
ALTER ROLE alpham_analysis SET search_path = analysis, public;
GRANT USAGE ON SCHEMA public TO alpham_analysis; -- kiểu vector nằm ở public
```

`.env.example`:
```dotenv
APP_ENV=dev
PUBLIC_BASE_URL=http://localhost
ALLOWED_ORIGINS=http://localhost,http://localhost:5173
GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=
GOOGLE_REDIRECT_URL=http://localhost/api/v1/auth/google/callback
ADMIN_EMAILS=
INTEGRATIONS_MASTER_KEY=
DATABASE_URL_API=postgres://alpham_api:alpham_api@localhost:5432/alpham?sslmode=disable
DATABASE_URL_ANALYSIS=postgresql+psycopg://alpham_analysis:alpham_analysis@localhost:5432/alpham
REDIS_URL=redis://localhost:6379/0
ANALYSIS_GRPC_ADDR=localhost:50051
API_GRPC_ADDR=localhost:50052
```

`Makefile`:
```makefile
COMPOSE_DEV = docker compose -f deploy/compose/docker-compose.dev.yml
.PHONY: up down ps check-dev gen gen-check test lint migrate seed dev db-reset
up: ; $(COMPOSE_DEV) up -d --wait postgres redis
down: ; $(COMPOSE_DEV) down
ps: ; $(COMPOSE_DEV) ps
check-dev: up ; ./scripts/check-dev-stack.sh
db-reset: ; $(COMPOSE_DEV) down -v && $(MAKE) up migrate seed
gen: ; $(MAKE) -C backend/api gen && $(MAKE) -C proto gen && $(MAKE) -C frontend/app gen
gen-check: gen ; git diff --exit-code
test: ; $(MAKE) -C backend/api test && $(MAKE) -C backend/analysis test && $(MAKE) -C frontend/app test
lint: ; $(MAKE) -C backend/api lint && $(MAKE) -C backend/analysis lint && $(MAKE) -C frontend/app lint
migrate: ; $(MAKE) -C backend/api migrate && $(MAKE) -C backend/analysis migrate
seed: ; $(MAKE) -C backend/api seed
```
(Các target con được thêm ở task sau; `gen`, `test`, `lint`, `migrate`, `seed` chỉ chạy được sau Task 4/10/12.)

`.editorconfig`:
```ini
root = true
[*]
end_of_line = lf
insert_final_newline = true
charset = utf-8
indent_style = space
indent_size = 2
[*.{go,Makefile}]
indent_style = tab
[*.py]
indent_size = 4
```

- [ ] **Step 4: Chạy lại kiểm tra**

Run: `make check-dev`
Expected: in ra `dev stack OK`.

- [ ] **Step 5: Commit**

```bash
git add Makefile .env.example .editorconfig deploy/compose/docker-compose.dev.yml deploy/postgres scripts/check-dev-stack.sh
git commit -m "chore: dev stack with postgres (pgvector, core/analysis schemas) and redis"
```

---

### Task 2: Proto contracts + buf codegen

**Role:** Senior Golang Backend (+ Python Finance review)

**Files:**
- Create: `proto/buf.yaml`, `proto/buf.gen.yaml`, `proto/Makefile`, `proto/alpham/v1/common.proto`, `proto/alpham/v1/analysis.proto`, `proto/alpham/v1/marketdata.proto`
- Generated (commit): `backend/api/internal/grpc/gen/alpham/v1/*.go`, `backend/analysis/app/grpc/gen/alpham/v1/*_pb2*.py`, `docs/grpc/index.md`

**Interfaces:**
- Produces (Go package `github.com/alpham/api/internal/grpc/gen/alpham/v1`, alias `alphamv1`): `AnalysisServiceClient{Ping, StreamDemo}`, `MarketDataServiceServer{Ping}`; messages `PingRequest{message string}`, `PingResponse{message, service string, server_time *timestamppb.Timestamp}`, `StreamDemoRequest{prompt string}`, `StreamDemoChunk{text string, done bool}`.
- Python: `app.grpc.gen.alpham.v1.analysis_pb2(_grpc)`, `common_pb2`, `marketdata_pb2(_grpc)`.

- [ ] **Step 1: Viết proto**

`proto/alpham/v1/common.proto`:
```proto
syntax = "proto3";
package alpham.v1;
option go_package = "github.com/alpham/api/internal/grpc/gen/alpham/v1;alphamv1";
import "google/protobuf/timestamp.proto";

message PingRequest { string message = 1; }
message PingResponse {
  string message = 1;
  string service = 2;
  google.protobuf.Timestamp server_time = 3;
}
```

`proto/alpham/v1/analysis.proto`:
```proto
syntax = "proto3";
package alpham.v1;
option go_package = "github.com/alpham/api/internal/grpc/gen/alpham/v1;alphamv1";
import "alpham/v1/common.proto";

message StreamDemoRequest { string prompt = 1; }
message StreamDemoChunk { string text = 1; bool done = 2; }

service AnalysisService {
  rpc Ping(PingRequest) returns (PingResponse);
  rpc StreamDemo(StreamDemoRequest) returns (stream StreamDemoChunk);
}
```

`proto/alpham/v1/marketdata.proto`:
```proto
syntax = "proto3";
package alpham.v1;
option go_package = "github.com/alpham/api/internal/grpc/gen/alpham/v1;alphamv1";
import "alpham/v1/common.proto";

service MarketDataService {
  rpc Ping(PingRequest) returns (PingResponse);
}
```

`proto/buf.yaml`:
```yaml
version: v2
modules:
  - path: .
lint:
  use: [STANDARD]
breaking:
  use: [FILE]
```

`proto/buf.gen.yaml`:
```yaml
version: v2
plugins:
  - remote: buf.build/protocolbuffers/go
    out: ../backend/api/internal/grpc/gen
    opt: paths=source_relative
  - remote: buf.build/grpc/go
    out: ../backend/api/internal/grpc/gen
    opt: paths=source_relative
  - remote: buf.build/protocolbuffers/python
    out: ../backend/analysis/app/grpc/gen
  - remote: buf.build/grpc/python
    out: ../backend/analysis/app/grpc/gen
  - remote: buf.build/protocolbuffers/pyi
    out: ../backend/analysis/app/grpc/gen
  - remote: buf.build/community/pseudomuto-doc
    out: ../docs/grpc
    opt: markdown,index.md
```

`proto/Makefile`:
```makefile
.PHONY: gen lint breaking
gen: ; buf generate && ../scripts/fix-py-grpc-imports.sh
lint: ; buf lint
breaking: ; buf breaking --against '../.git#branch=main,subdir=proto'
```

`scripts/fix-py-grpc-imports.sh` (grpc python sinh `from alpham.v1 import ...`; đổi thành import tuyệt đối trong package `app`):
```bash
#!/usr/bin/env bash
set -euo pipefail
GEN=backend/analysis/app/grpc/gen
cd "$(git rev-parse --show-toplevel)"
find "$GEN" -name '*.py' -exec sed -i.bak -E 's/^from alpham\.v1 import/from app.grpc.gen.alpham.v1 import/' {} \;
find "$GEN" -name '*.bak' -delete
for d in "$GEN" "$GEN/alpham" "$GEN/alpham/v1"; do touch "$d/__init__.py"; done
```

- [ ] **Step 2: Lint và sinh code**

Run: `chmod +x scripts/fix-py-grpc-imports.sh && make -C proto lint && make -C proto gen`
Expected: lint không lỗi; có file `backend/api/internal/grpc/gen/alpham/v1/analysis_grpc.pb.go`, `backend/analysis/app/grpc/gen/alpham/v1/analysis_pb2_grpc.py`, `docs/grpc/index.md`.

- [ ] **Step 3: Kiểm tra import Python sinh ra**

Run: `grep -n "from app.grpc.gen.alpham.v1 import" backend/analysis/app/grpc/gen/alpham/v1/analysis_pb2_grpc.py`
Expected: có ít nhất 1 dòng.

- [ ] **Step 4: Commit**

```bash
git add proto scripts/fix-py-grpc-imports.sh backend/api/internal/grpc/gen backend/analysis/app/grpc/gen docs/grpc
git commit -m "feat(proto): AnalysisService and MarketDataService ping/stream contracts"
```

---

### Task 3: Go service skeleton (config, logger, problem+json, health)

**Role:** Senior Golang Backend

**Files:**
- Create: `backend/api/go.mod`, `backend/api/Makefile`, `backend/api/.air.toml`, `backend/api/cmd/server/main.go`, `backend/api/internal/config/config.go`, `backend/api/pkg/logger/logger.go`, `backend/api/internal/httpx/problem.go`
- Test: `backend/api/internal/config/config_test.go`, `backend/api/internal/httpx/problem_test.go`

**Interfaces:**
- Produces:
  - `config.Load() (*config.Config, error)` với fields: `Env string; HTTPAddr string; GRPCAddr string; PublicBaseURL string; AllowedOrigins []string; GoogleClientID, GoogleClientSecret, GoogleRedirectURL string; AdminEmails map[string]bool; DatabaseURL string; RedisURL string; AnalysisGRPCAddr string; SessionTTL time.Duration; SessionMaxAge time.Duration; CookieSecure bool`.
  - `httpx.WriteProblem(c *gin.Context, status int, code, detail string)`; `httpx.Problem` struct.
  - `logger.New(env string) *slog.Logger`.

- [ ] **Step 1: Viết test config**

`backend/api/internal/config/config_test.go`:
```go
package config

import (
	"testing"
	"time"
)

func TestLoadDefaultsAndParsing(t *testing.T) {
	t.Setenv("APP_ENV", "dev")
	t.Setenv("DATABASE_URL_API", "postgres://x")
	t.Setenv("REDIS_URL", "redis://localhost:6379/0")
	t.Setenv("ALLOWED_ORIGINS", "http://localhost, http://localhost:5173")
	t.Setenv("ADMIN_EMAILS", "A@x.com, b@y.com")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8080" || c.GRPCAddr != ":50052" {
		t.Fatalf("addr defaults: %s %s", c.HTTPAddr, c.GRPCAddr)
	}
	if len(c.AllowedOrigins) != 2 || c.AllowedOrigins[1] != "http://localhost:5173" {
		t.Fatalf("origins: %v", c.AllowedOrigins)
	}
	if !c.AdminEmails["a@x.com"] || !c.AdminEmails["b@y.com"] {
		t.Fatalf("admin emails must be lower-cased: %v", c.AdminEmails)
	}
	if c.SessionTTL != 30*24*time.Hour || c.SessionMaxAge != 90*24*time.Hour {
		t.Fatal("session durations")
	}
	if c.CookieSecure {
		t.Fatal("dev cookie must not be Secure")
	}
}

func TestLoadRequiresDatabase(t *testing.T) {
	t.Setenv("DATABASE_URL_API", "")
	t.Setenv("REDIS_URL", "redis://x")
	if _, err := Load(); err == nil {
		t.Fatal("expected error")
	}
}
```

- [ ] **Step 2: Chạy để thấy fail**

Run: `cd backend/api && go mod init github.com/alpham/api && go test ./internal/config/...`
Expected: FAIL (`undefined: Load`).

- [ ] **Step 3: Cài đặt config**

`backend/api/internal/config/config.go`:
```go
package config

import (
	"errors"
	"os"
	"strings"
	"time"
)

type Config struct {
	Env                string
	HTTPAddr           string
	GRPCAddr           string
	PublicBaseURL      string
	AllowedOrigins     []string
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
	AdminEmails        map[string]bool
	DatabaseURL        string
	RedisURL           string
	AnalysisGRPCAddr   string
	SessionTTL         time.Duration
	SessionMaxAge      time.Duration
	CookieSecure       bool
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func Load() (*Config, error) {
	c := &Config{
		Env:                env("APP_ENV", "dev"),
		HTTPAddr:           env("HTTP_ADDR", ":8080"),
		GRPCAddr:           env("GRPC_ADDR", ":50052"),
		PublicBaseURL:      env("PUBLIC_BASE_URL", "http://localhost"),
		AllowedOrigins:     splitList(env("ALLOWED_ORIGINS", "http://localhost")),
		GoogleClientID:     env("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: env("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL:  env("GOOGLE_REDIRECT_URL", ""),
		AdminEmails:        map[string]bool{},
		DatabaseURL:        env("DATABASE_URL_API", ""),
		RedisURL:           env("REDIS_URL", ""),
		AnalysisGRPCAddr:   env("ANALYSIS_GRPC_ADDR", "analysis:50051"),
		SessionTTL:         30 * 24 * time.Hour,
		SessionMaxAge:      90 * 24 * time.Hour,
	}
	for _, e := range splitList(env("ADMIN_EMAILS", "")) {
		c.AdminEmails[strings.ToLower(e)] = true
	}
	c.CookieSecure = c.Env != "dev"
	if c.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL_API is required")
	}
	if c.RedisURL == "" {
		return nil, errors.New("REDIS_URL is required")
	}
	return c, nil
}
```

- [ ] **Step 4: Chạy test config**

Run: `cd backend/api && go test ./internal/config/...`
Expected: PASS.

- [ ] **Step 5: Viết test problem+json**

`backend/api/internal/httpx/problem_test.go`:
```go
package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestWriteProblem(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/x", nil)
	c.Set(RequestIDKey, "req-1")
	WriteProblem(c, http.StatusForbidden, "forbidden", "admin only")

	if w.Code != 403 || w.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("status=%d ct=%s", w.Code, w.Header().Get("Content-Type"))
	}
	var p Problem
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p.Code != "forbidden" || p.RequestID != "req-1" || p.Status != 403 || p.Title != "Forbidden" {
		t.Fatalf("%+v", p)
	}
}
```

- [ ] **Step 6: Chạy để thấy fail, rồi cài đặt**

Run: `cd backend/api && go get github.com/gin-gonic/gin && go test ./internal/httpx/...` → FAIL.

`backend/api/internal/httpx/problem.go`:
```go
package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

const RequestIDKey = "request_id"

type Problem struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Detail    string `json:"detail,omitempty"`
	Code      string `json:"code"`
	RequestID string `json:"request_id"`
}

func WriteProblem(c *gin.Context, status int, code, detail string) {
	p := Problem{
		Type:      "https://alpham.local/problems/" + code,
		Title:     http.StatusText(status),
		Status:    status,
		Detail:    detail,
		Code:      code,
		RequestID: c.GetString(RequestIDKey),
	}
	b, _ := json.Marshal(p)
	c.Abort()
	c.Data(status, "application/problem+json", b)
}
```

Run: `go test ./internal/httpx/...` → PASS.

- [ ] **Step 7: Logger và main với /healthz**

`backend/api/pkg/logger/logger.go`:
```go
package logger

import (
	"log/slog"
	"os"
)

func New(env string) *slog.Logger {
	var h slog.Handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	if env == "dev" {
		h = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	}
	return slog.New(h)
}
```

`backend/api/cmd/server/main.go` (bản tạm; Task 9 và 11 thay bằng wiring đầy đủ):
```go
package main

import (
	"log"
	"net/http"

	"github.com/alpham/api/internal/config"
	"github.com/alpham/api/pkg/logger"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	lg := logger.New(cfg.Env)
	r := gin.New()
	r.GET("/healthz", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	lg.Info("api listening", "addr", cfg.HTTPAddr)
	if err := r.Run(cfg.HTTPAddr); err != nil {
		log.Fatal(err)
	}
}
```

`backend/api/Makefile`:
```makefile
.PHONY: test lint run gen migrate seed
test: ; go test -race ./...
lint: ; golangci-lint run ./...
run: ; air -c .air.toml
```

`backend/api/.air.toml`:
```toml
root = "."
[build]
cmd = "go build -o ./tmp/server ./cmd/server"
bin = "./tmp/server"
include_ext = ["go"]
exclude_dir = ["tmp", "internal/grpc/gen", "internal/handler/gen", "internal/repository/db"]
```

Run: `cd backend/api && go mod tidy && go build ./... && go test ./...`
Expected: build OK, tests PASS.

- [ ] **Step 8: Commit**

```bash
git add backend/api
git commit -m "feat(api): go skeleton with config, logger, problem+json"
```

---
### Task 4: Core migrations + sqlc repository (users, audit_logs)

**Role:** Senior Golang Backend

**Files:**
- Create: `backend/api/migrations/000001_init.up.sql`, `backend/api/migrations/000001_init.down.sql`, `backend/api/sqlc.yaml`, `backend/api/internal/repository/queries/users.sql`, `backend/api/internal/repository/queries/audit.sql`, `backend/api/internal/repository/repo.go`, `backend/api/internal/testutil/pg.go`
- Generated (commit): `backend/api/internal/repository/db/*.go`
- Modify: `backend/api/Makefile`
- Test: `backend/api/internal/repository/repo_test.go`

**Interfaces:**
- Produces (package `repository`):
  - `type Repo struct{ Q *db.Queries; Pool *pgxpool.Pool }`, `repository.New(pool *pgxpool.Pool) *Repo`
  - sqlc (package `db`): `UpsertUserByGoogleSub(ctx, UpsertUserByGoogleSubParams{GoogleSub, Email, Name, AvatarUrl string; Role db.UserRole}) (db.User, error)`, `GetUser(ctx, id pgtype.UUID) (db.User, error)`, `ListUsers(ctx, ListUsersParams{AfterCreatedAt pgtype.Timestamptz; AfterID pgtype.UUID; Lim int32}) ([]db.User, error)`, `UpdateUserRoleStatus(ctx, UpdateUserRoleStatusParams{ID pgtype.UUID; Role db.UserRole; Status db.UserStatus}) (db.User, error)`, `InsertAudit(ctx, InsertAuditParams{ActorID pgtype.UUID; Action string; TargetID pgtype.UUID; Metadata []byte; Ip string}) error`, `ListAudit(ctx, ListAuditParams{BeforeID int64; Lim int32}) ([]db.AuditLog, error)`.
  - Enum `db.UserRoleAdmin|db.UserRoleUser`, `db.UserStatusActive|db.UserStatusDisabled`.
  - `testutil.NewPostgres(t) *pgxpool.Pool` — container pgvector/pg16, chạy migration.

- [ ] **Step 1: Migration**

`backend/api/migrations/000001_init.up.sql`:
```sql
CREATE TYPE core.user_role AS ENUM ('admin', 'user');
CREATE TYPE core.user_status AS ENUM ('active', 'disabled');

CREATE TABLE core.users (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  google_sub    text NOT NULL UNIQUE,
  email         text NOT NULL UNIQUE,
  name          text NOT NULL DEFAULT '',
  avatar_url    text NOT NULL DEFAULT '',
  role          core.user_role NOT NULL DEFAULT 'user',
  status        core.user_status NOT NULL DEFAULT 'active',
  created_at    timestamptz NOT NULL DEFAULT now(),
  last_login_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE core.audit_logs (
  id         bigserial PRIMARY KEY,
  actor_id   uuid REFERENCES core.users(id),
  action     text NOT NULL,
  target_id  uuid,
  metadata   jsonb NOT NULL DEFAULT '{}',
  ip         text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_created_at_idx ON core.audit_logs (created_at DESC);
```

`backend/api/migrations/000001_init.down.sql`:
```sql
DROP TABLE core.audit_logs;
DROP TABLE core.users;
DROP TYPE core.user_status;
DROP TYPE core.user_role;
```

- [ ] **Step 2: Query sqlc**

`backend/api/internal/repository/queries/users.sql`:
```sql
-- name: UpsertUserByGoogleSub :one
INSERT INTO core.users (google_sub, email, name, avatar_url, role)
VALUES (@google_sub, @email, @name, @avatar_url, @role)
ON CONFLICT (google_sub) DO UPDATE
  SET email = EXCLUDED.email, name = EXCLUDED.name, avatar_url = EXCLUDED.avatar_url,
      role = CASE WHEN EXCLUDED.role = 'admin' THEN 'admin'::core.user_role ELSE core.users.role END,
      last_login_at = now()
RETURNING *;

-- name: GetUser :one
SELECT * FROM core.users WHERE id = @id;

-- name: ListUsers :many
SELECT * FROM core.users
WHERE (created_at, id) > (@after_created_at::timestamptz, @after_id::uuid)
ORDER BY created_at, id
LIMIT @lim;

-- name: UpdateUserRoleStatus :one
UPDATE core.users SET role = @role, status = @status WHERE id = @id RETURNING *;
```

`backend/api/internal/repository/queries/audit.sql`:
```sql
-- name: InsertAudit :exec
INSERT INTO core.audit_logs (actor_id, action, target_id, metadata, ip)
VALUES (@actor_id, @action, @target_id, @metadata, @ip);

-- name: ListAudit :many
SELECT * FROM core.audit_logs WHERE id < @before_id ORDER BY id DESC LIMIT @lim;
```

`backend/api/sqlc.yaml`:
```yaml
version: "2"
sql:
  - engine: postgresql
    schema: migrations
    queries: internal/repository/queries
    gen:
      go:
        package: db
        out: internal/repository/db
        sql_package: pgx/v5
        emit_enum_valid_method: true
```

Thêm vào `backend/api/Makefile`:
```makefile
MIGRATE_URL ?= $(shell grep ^DATABASE_URL_API ../../.env 2>/dev/null | cut -d= -f2-)
gen: ; sqlc generate && $(MAKE) gen-openapi
migrate: ; migrate -path migrations -database "$(MIGRATE_URL)&x-migrations-table=core.schema_migrations" up
seed: ; go run ./seeds
```
(`gen-openapi` được thêm ở Task 5.)

Run: `cd backend/api && sqlc generate`
Expected: có `internal/repository/db/users.sql.go`, `models.go`.

- [ ] **Step 3: Test helper Postgres + test repository (fail trước)**

`backend/api/internal/testutil/pg.go`:
```go
package testutil

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func migrationsDir() string {
	_, f, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(f), "..", "..", "migrations")
}

// NewPostgres starts pgvector/pg16, creates schema core and applies migrations.
func NewPostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	c, err := postgres.Run(ctx, "pgvector/pgvector:pg16",
		postgres.WithDatabase("alpham"), postgres.WithUsername("postgres"), postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Terminate(ctx) })
	dsn, _ := c.ConnectionString(ctx, "sslmode=disable")
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS core"); err != nil {
		t.Fatal(err)
	}
	m, err := migrate.New("file://"+migrationsDir(), "pgx5"+dsn[len("postgres"):]+"&x-migrations-table=core.schema_migrations")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Up(); err != nil {
		t.Fatal(err)
	}
	_ = os.Setenv("TESTCONTAINERS_RYUK_DISABLED", os.Getenv("TESTCONTAINERS_RYUK_DISABLED"))
	return pool
}
```

`backend/api/internal/repository/repo_test.go`:
```go
package repository

import (
	"context"
	"testing"

	"github.com/alpham/api/internal/repository/db"
	"github.com/alpham/api/internal/testutil"
)

func TestUpsertKeepsAdminAndUpdatesProfile(t *testing.T) {
	r := New(testutil.NewPostgres(t))
	ctx := context.Background()
	u, err := r.Q.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{
		GoogleSub: "g1", Email: "a@x.com", Name: "A", AvatarUrl: "", Role: db.UserRoleAdmin})
	if err != nil || u.Role != db.UserRoleAdmin {
		t.Fatalf("first upsert: %v %v", err, u.Role)
	}
	// Lần đăng nhập sau email không còn trong ADMIN_EMAILS → role truyền vào là user, nhưng vẫn giữ admin.
	u2, err := r.Q.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{
		GoogleSub: "g1", Email: "a@x.com", Name: "A2", AvatarUrl: "", Role: db.UserRoleUser})
	if err != nil || u2.ID != u.ID || u2.Role != db.UserRoleAdmin || u2.Name != "A2" {
		t.Fatalf("second upsert: %v %+v", err, u2)
	}
}

func TestListUsersCursor(t *testing.T) {
	r := New(testutil.NewPostgres(t))
	ctx := context.Background()
	for _, s := range []string{"g1", "g2", "g3"} {
		if _, err := r.Q.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{
			GoogleSub: s, Email: s + "@x.com", Role: db.UserRoleUser}); err != nil {
			t.Fatal(err)
		}
	}
	page1, err := r.ListUsersPage(ctx, "", 2)
	if err != nil || len(page1.Items) != 2 || page1.NextCursor == "" {
		t.Fatalf("page1: %v %+v", err, page1)
	}
	page2, err := r.ListUsersPage(ctx, page1.NextCursor, 2)
	if err != nil || len(page2.Items) != 1 || page2.NextCursor != "" {
		t.Fatalf("page2: %v %+v", err, page2)
	}
}
```

Run: `cd backend/api && go test ./internal/repository/...`
Expected: FAIL (`undefined: New`, `ListUsersPage`).

- [ ] **Step 4: Cài đặt Repo + phân trang cursor**

`backend/api/internal/repository/repo.go`:
```go
package repository

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	"github.com/alpham/api/internal/repository/db"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	Q    *db.Queries
	Pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repo { return &Repo{Q: db.New(pool), Pool: pool} }

type UsersPage struct {
	Items      []db.User
	NextCursor string
}

type userCursor struct {
	CreatedAt time.Time `json:"c"`
	ID        string    `json:"i"`
}

var ErrBadCursor = errors.New("bad cursor")

func (r *Repo) ListUsersPage(ctx context.Context, cursor string, limit int32) (UsersPage, error) {
	after := userCursor{CreatedAt: time.Unix(0, 0), ID: "00000000-0000-0000-0000-000000000000"}
	if cursor != "" {
		b, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil || json.Unmarshal(b, &after) != nil {
			return UsersPage{}, ErrBadCursor
		}
	}
	var id pgtype.UUID
	if err := id.Scan(after.ID); err != nil {
		return UsersPage{}, ErrBadCursor
	}
	rows, err := r.Q.ListUsers(ctx, db.ListUsersParams{
		AfterCreatedAt: pgtype.Timestamptz{Time: after.CreatedAt, Valid: true},
		AfterID:        id,
		Lim:            limit + 1,
	})
	if err != nil {
		return UsersPage{}, err
	}
	page := UsersPage{Items: rows}
	if int32(len(rows)) > limit {
		page.Items = rows[:limit]
		last := page.Items[limit-1]
		b, _ := json.Marshal(userCursor{CreatedAt: last.CreatedAt.Time, ID: uuidString(last.ID)})
		page.NextCursor = base64.RawURLEncoding.EncodeToString(b)
	}
	return page, nil
}

func uuidString(u pgtype.UUID) string {
	v, _ := u.Value()
	s, _ := v.(string)
	return s
}
```

- [ ] **Step 5: Chạy test**

Run: `cd backend/api && go mod tidy && go test ./internal/repository/...`
Expected: PASS (cần Docker đang chạy).

- [ ] **Step 6: Chạy migration lên dev DB**

Run: `cp -n .env.example .env; make up && make -C backend/api migrate`
Expected: `1/u init`.

- [ ] **Step 7: Commit**

```bash
git add backend/api
git commit -m "feat(api): core users/audit_logs migrations, sqlc repository with cursor paging"
```

---

### Task 5: OpenAPI spec + oapi-codegen strict server

**Role:** Senior Golang Backend (+ Frontend review contract)

**Files:**
- Create: `backend/api/api/root.yml`, `backend/api/api/paths/auth.yml`, `backend/api/api/paths/me.yml`, `backend/api/api/paths/admin.yml`, `backend/api/api/paths/system.yml`, `backend/api/api/schemas/common.yml`, `backend/api/api/schemas/user.yml`, `backend/api/oapi-codegen.yaml`, `backend/api/redocly.yaml`
- Generated (commit): `backend/api/api/openapi.yml`, `backend/api/internal/handler/gen/api.gen.go`
- Modify: `backend/api/Makefile`
- Test: `backend/api/api/openapi_test.go`

**Interfaces:**
- Produces: `gen.StrictServerInterface` với operationId: `authGoogleLogin`, `authGoogleCallback`, `authLogout`, `authLogoutAll`, `getMe`, `adminListUsers`, `adminUpdateUser`, `adminListAuditLogs`, `systemPingAnalysis`, `chatDemoStream`. Schemas: `User{id uuid, email, name, avatar_url, role: admin|user, status: active|disabled, created_at, last_login_at}`, `UserPage{items: User[], next_cursor?: string}`, `AuditLog{id int64, actor_id?, action, target_id?, metadata object, ip, created_at}`, `AuditLogPage{items, next_cursor?}`, `AdminUpdateUserRequest{role?, status?}`, `PingResult{message, service, server_time}`, `Problem`.

- [ ] **Step 1: Test spec hợp lệ (fail trước)**

`backend/api/api/openapi_test.go`:
```go
package api_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestBundledSpecIsValid(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile("openapi.yml")
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Validate(openapi3.NewLoader().Context); err != nil {
		t.Fatal(err)
	}
	want := []string{"authGoogleLogin", "authGoogleCallback", "authLogout", "authLogoutAll", "getMe",
		"adminListUsers", "adminUpdateUser", "adminListAuditLogs", "systemPingAnalysis", "chatDemoStream"}
	have := map[string]bool{}
	for _, p := range doc.Paths.Map() {
		for _, op := range p.Operations() {
			have[op.OperationID] = true
		}
	}
	for _, id := range want {
		if !have[id] {
			t.Errorf("missing operationId %s", id)
		}
	}
}
```

Run: `cd backend/api && go test ./api/...` → FAIL (chưa có `openapi.yml`).

- [ ] **Step 2: Viết spec nguồn**

`backend/api/api/root.yml`:
```yaml
openapi: 3.0.3
info: { title: AlphaM API, version: 0.1.0 }
servers: [{ url: /api/v1 }]
components:
  securitySchemes:
    cookieAuth: { type: apiKey, in: cookie, name: alpham_sid }
security: [{ cookieAuth: [] }]
paths:
  /auth/google/login: { $ref: paths/auth.yml#/login }
  /auth/google/callback: { $ref: paths/auth.yml#/callback }
  /auth/logout: { $ref: paths/auth.yml#/logout }
  /auth/logout-all: { $ref: paths/auth.yml#/logoutAll }
  /me: { $ref: paths/me.yml#/me }
  /admin/users: { $ref: paths/admin.yml#/users }
  /admin/users/{id}: { $ref: paths/admin.yml#/user }
  /admin/audit-logs: { $ref: paths/admin.yml#/auditLogs }
  /system/ping-analysis: { $ref: paths/system.yml#/pingAnalysis }
  /chat/demo/stream: { $ref: paths/system.yml#/demoStream }
```

`backend/api/api/schemas/common.yml`:
```yaml
Problem:
  type: object
  required: [type, title, status, code, request_id]
  properties:
    type: { type: string }
    title: { type: string }
    status: { type: integer }
    detail: { type: string }
    code: { type: string }
    request_id: { type: string }
Cursor: { name: cursor, in: query, required: false, schema: { type: string } }
Limit: { name: limit, in: query, required: false, schema: { type: integer, minimum: 1, maximum: 100, default: 50 } }
ProblemResponse:
  description: Error
  content:
    application/problem+json:
      schema: { $ref: '#/Problem' }
```

`backend/api/api/schemas/user.yml`:
```yaml
User:
  type: object
  required: [id, email, name, avatar_url, role, status, created_at, last_login_at]
  properties:
    id: { type: string, format: uuid }
    email: { type: string, format: email }
    name: { type: string }
    avatar_url: { type: string }
    role: { type: string, enum: [admin, user] }
    status: { type: string, enum: [active, disabled] }
    created_at: { type: string, format: date-time }
    last_login_at: { type: string, format: date-time }
UserPage:
  type: object
  required: [items]
  properties:
    items: { type: array, items: { $ref: '#/User' } }
    next_cursor: { type: string }
AdminUpdateUserRequest:
  type: object
  properties:
    role: { type: string, enum: [admin, user] }
    status: { type: string, enum: [active, disabled] }
AuditLog:
  type: object
  required: [id, action, metadata, ip, created_at]
  properties:
    id: { type: integer, format: int64 }
    actor_id: { type: string, format: uuid }
    action: { type: string }
    target_id: { type: string, format: uuid }
    metadata: { type: object, additionalProperties: true }
    ip: { type: string }
    created_at: { type: string, format: date-time }
AuditLogPage:
  type: object
  required: [items]
  properties:
    items: { type: array, items: { $ref: '#/AuditLog' } }
    next_cursor: { type: string }
PingResult:
  type: object
  required: [message, service, server_time]
  properties:
    message: { type: string }
    service: { type: string }
    server_time: { type: string, format: date-time }
```

`backend/api/api/paths/auth.yml`:
```yaml
login:
  get:
    operationId: authGoogleLogin
    tags: [auth]
    security: []
    parameters:
      - { name: redirect_to, in: query, required: false, schema: { type: string } }
    responses:
      '302': { description: Redirect to Google, headers: { Location: { schema: { type: string } } } }
callback:
  get:
    operationId: authGoogleCallback
    tags: [auth]
    security: []
    parameters:
      - { name: code, in: query, required: true, schema: { type: string } }
      - { name: state, in: query, required: true, schema: { type: string } }
    responses:
      '302': { description: Redirect to app, headers: { Location: { schema: { type: string } }, Set-Cookie: { schema: { type: string } } } }
      '400': { $ref: ../schemas/common.yml#/ProblemResponse }
logout:
  post:
    operationId: authLogout
    tags: [auth]
    responses:
      '204': { description: Logged out }
      '401': { $ref: ../schemas/common.yml#/ProblemResponse }
logoutAll:
  post:
    operationId: authLogoutAll
    tags: [auth]
    responses:
      '204': { description: All sessions revoked }
      '401': { $ref: ../schemas/common.yml#/ProblemResponse }
```

`backend/api/api/paths/me.yml`:
```yaml
me:
  get:
    operationId: getMe
    tags: [me]
    responses:
      '200': { description: Current user, content: { application/json: { schema: { $ref: ../schemas/user.yml#/User } } } }
      '401': { $ref: ../schemas/common.yml#/ProblemResponse }
```

`backend/api/api/paths/admin.yml`:
```yaml
users:
  get:
    operationId: adminListUsers
    tags: [admin]
    parameters:
      - $ref: ../schemas/common.yml#/Cursor
      - $ref: ../schemas/common.yml#/Limit
    responses:
      '200': { description: Users, content: { application/json: { schema: { $ref: ../schemas/user.yml#/UserPage } } } }
      '401': { $ref: ../schemas/common.yml#/ProblemResponse }
      '403': { $ref: ../schemas/common.yml#/ProblemResponse }
user:
  patch:
    operationId: adminUpdateUser
    tags: [admin]
    parameters:
      - { name: id, in: path, required: true, schema: { type: string, format: uuid } }
    requestBody:
      required: true
      content: { application/json: { schema: { $ref: ../schemas/user.yml#/AdminUpdateUserRequest } } }
    responses:
      '200': { description: Updated, content: { application/json: { schema: { $ref: ../schemas/user.yml#/User } } } }
      '400': { $ref: ../schemas/common.yml#/ProblemResponse }
      '403': { $ref: ../schemas/common.yml#/ProblemResponse }
      '404': { $ref: ../schemas/common.yml#/ProblemResponse }
auditLogs:
  get:
    operationId: adminListAuditLogs
    tags: [admin]
    parameters:
      - $ref: ../schemas/common.yml#/Cursor
      - $ref: ../schemas/common.yml#/Limit
    responses:
      '200': { description: Audit logs, content: { application/json: { schema: { $ref: ../schemas/user.yml#/AuditLogPage } } } }
      '403': { $ref: ../schemas/common.yml#/ProblemResponse }
```

`backend/api/api/paths/system.yml`:
```yaml
pingAnalysis:
  get:
    operationId: systemPingAnalysis
    tags: [system]
    responses:
      '200': { description: Pong from analysis, content: { application/json: { schema: { $ref: ../schemas/user.yml#/PingResult } } } }
      '403': { $ref: ../schemas/common.yml#/ProblemResponse }
      '502': { $ref: ../schemas/common.yml#/ProblemResponse }
demoStream:
  get:
    operationId: chatDemoStream
    tags: [chat]
    parameters:
      - { name: prompt, in: query, required: false, schema: { type: string, maxLength: 200 } }
    responses:
      '200': { description: SSE stream (events token, done), content: { text/event-stream: { schema: { type: string } } } }
      '401': { $ref: ../schemas/common.yml#/ProblemResponse }
```

`backend/api/redocly.yaml`:
```yaml
extends: [recommended]
rules:
  operation-4xx-response: off
  no-server-example.com: off
```

`backend/api/oapi-codegen.yaml`:
```yaml
package: gen
output: internal/handler/gen/api.gen.go
generate:
  gin-server: true
  strict-server: true
  models: true
  embedded-spec: true
```

Thêm vào `backend/api/Makefile`:
```makefile
gen-openapi:
	npx --yes @redocly/cli@1 bundle api/root.yml -o api/openapi.yml
	npx --yes @redocly/cli@1 lint api/openapi.yml
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.4.1 -config oapi-codegen.yaml api/openapi.yml
```

- [ ] **Step 3: Sinh và chạy test**

Run: `cd backend/api && make gen-openapi && go get github.com/getkin/kin-openapi/openapi3 && go mod tidy && go test ./api/... && go build ./...`
Expected: PASS; có `internal/handler/gen/api.gen.go` chứa `type StrictServerInterface interface`.

- [ ] **Step 4: Commit**

```bash
git add backend/api
git commit -m "feat(api): openapi spec-first contract for auth/me/admin/system with oapi-codegen"
```

---
### Task 6: Redis session store (30 ngày trượt, tối đa 90 ngày)

**Role:** Senior Golang Backend

**Files:**
- Create: `backend/api/internal/auth/session.go`
- Test: `backend/api/internal/auth/session_test.go`

**Interfaces:**
- Produces (package `auth`):
  - `type Session struct { ID, UserID, Role, IP, UA string; CreatedAt time.Time }` (JSON tags `id,user_id,role,ip,ua,created_at`)
  - `NewStore(rdb redis.UniversalClient, ttl, maxAge time.Duration) *Store`; field `Now func() time.Time` (mặc định `time.Now`)
  - `(*Store) Create(ctx, userID, role, ip, ua string) (Session, error)`
  - `(*Store) Get(ctx, sid string) (Session, error)` — trả `ErrSessionNotFound`; quá 90 ngày → xóa và trả `ErrSessionNotFound`; còn hạn → đặt lại TTL = `min(ttl, maxAge - age)`
  - `(*Store) Delete(ctx, sid string) error`
  - `(*Store) DeleteAllForUser(ctx, userID string) error`
  - `(*Store) SetRoleForUser(ctx, userID, role string) error`

- [ ] **Step 1: Viết test (fail trước)**

`backend/api/internal/auth/session_test.go`:
```go
package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newStore(t *testing.T) (*Store, *miniredis.Miniredis, *time.Time) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	s := NewStore(rdb, 30*24*time.Hour, 90*24*time.Hour)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	return s, mr, &now
}

func TestCreateGetSlidingTTL(t *testing.T) {
	s, mr, now := newStore(t)
	ctx := context.Background()
	sess, err := s.Create(ctx, "u1", "user", "1.2.3.4", "ua")
	if err != nil || len(sess.ID) < 40 {
		t.Fatalf("create: %v id=%q", err, sess.ID)
	}
	mr.FastForward(29 * 24 * time.Hour)
	*now = now.Add(29 * 24 * time.Hour)
	if _, err := s.Get(ctx, sess.ID); err != nil {
		t.Fatalf("get within ttl: %v", err)
	}
	if ttl := mr.TTL("session:" + sess.ID); ttl != 30*24*time.Hour {
		t.Fatalf("ttl not refreshed: %v", ttl)
	}
}

func TestExpiresAfterIdleTTL(t *testing.T) {
	s, mr, _ := newStore(t)
	ctx := context.Background()
	sess, _ := s.Create(ctx, "u1", "user", "", "")
	mr.FastForward(31 * 24 * time.Hour)
	if _, err := s.Get(ctx, sess.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestAbsoluteMaxAge(t *testing.T) {
	s, _, now := newStore(t)
	ctx := context.Background()
	sess, _ := s.Create(ctx, "u1", "user", "", "")
	*now = now.Add(89*24*time.Hour + 23*time.Hour)
	if _, err := s.Get(ctx, sess.ID); err != nil {
		t.Fatalf("before 90d: %v", err)
	}
	*now = now.Add(2 * time.Hour)
	if _, err := s.Get(ctx, sess.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("after 90d want not found, got %v", err)
	}
}

func TestDeleteAllAndSetRole(t *testing.T) {
	s, _, _ := newStore(t)
	ctx := context.Background()
	a, _ := s.Create(ctx, "u1", "user", "", "")
	b, _ := s.Create(ctx, "u1", "user", "", "")
	other, _ := s.Create(ctx, "u2", "user", "", "")
	if err := s.SetRoleForUser(ctx, "u1", "admin"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(ctx, a.ID); got.Role != "admin" {
		t.Fatalf("role not updated: %+v", got)
	}
	if err := s.DeleteAllForUser(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{a.ID, b.ID} {
		if _, err := s.Get(ctx, id); !errors.Is(err, ErrSessionNotFound) {
			t.Fatalf("session %s still alive", id)
		}
	}
	if _, err := s.Get(ctx, other.ID); err != nil {
		t.Fatalf("other user's session deleted: %v", err)
	}
}
```

Run: `cd backend/api && go get github.com/alicebob/miniredis/v2 github.com/redis/go-redis/v9 && go test ./internal/auth/...`
Expected: FAIL (`undefined: NewStore`).

- [ ] **Step 2: Cài đặt**

`backend/api/internal/auth/session.go`:
```go
package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrSessionNotFound = errors.New("session not found")

type Session struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Role      string    `json:"role"`
	IP        string    `json:"ip"`
	UA        string    `json:"ua"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	rdb    redis.UniversalClient
	ttl    time.Duration
	maxAge time.Duration
	Now    func() time.Time
}

func NewStore(rdb redis.UniversalClient, ttl, maxAge time.Duration) *Store {
	return &Store{rdb: rdb, ttl: ttl, maxAge: maxAge, Now: time.Now}
}

func sessKey(id string) string     { return "session:" + id }
func userKey(userID string) string { return "user_sessions:" + userID }

func randomID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (s *Store) Create(ctx context.Context, userID, role, ip, ua string) (Session, error) {
	id, err := randomID()
	if err != nil {
		return Session{}, err
	}
	sess := Session{ID: id, UserID: userID, Role: role, IP: ip, UA: ua, CreatedAt: s.Now().UTC()}
	b, _ := json.Marshal(sess)
	pipe := s.rdb.TxPipeline()
	pipe.Set(ctx, sessKey(id), b, s.ttl)
	pipe.SAdd(ctx, userKey(userID), id)
	pipe.Expire(ctx, userKey(userID), s.maxAge)
	_, err = pipe.Exec(ctx)
	return sess, err
}

func (s *Store) Get(ctx context.Context, sid string) (Session, error) {
	if sid == "" {
		return Session{}, ErrSessionNotFound
	}
	b, err := s.rdb.Get(ctx, sessKey(sid)).Bytes()
	if errors.Is(err, redis.Nil) {
		return Session{}, ErrSessionNotFound
	}
	if err != nil {
		return Session{}, err
	}
	var sess Session
	if err := json.Unmarshal(b, &sess); err != nil {
		return Session{}, err
	}
	age := s.Now().Sub(sess.CreatedAt)
	if age >= s.maxAge {
		_ = s.Delete(ctx, sid)
		return Session{}, ErrSessionNotFound
	}
	ttl := s.ttl
	if rest := s.maxAge - age; rest < ttl {
		ttl = rest
	}
	if err := s.rdb.Expire(ctx, sessKey(sid), ttl).Err(); err != nil {
		return Session{}, err
	}
	return sess, nil
}

func (s *Store) Delete(ctx context.Context, sid string) error {
	b, err := s.rdb.GetDel(ctx, sessKey(sid)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil
	}
	if err != nil {
		return err
	}
	var sess Session
	if json.Unmarshal(b, &sess) == nil {
		s.rdb.SRem(ctx, userKey(sess.UserID), sid)
	}
	return nil
}

func (s *Store) DeleteAllForUser(ctx context.Context, userID string) error {
	ids, err := s.rdb.SMembers(ctx, userKey(userID)).Result()
	if err != nil {
		return err
	}
	keys := []string{userKey(userID)}
	for _, id := range ids {
		keys = append(keys, sessKey(id))
	}
	return s.rdb.Del(ctx, keys...).Err()
}

func (s *Store) SetRoleForUser(ctx context.Context, userID, role string) error {
	ids, err := s.rdb.SMembers(ctx, userKey(userID)).Result()
	if err != nil {
		return err
	}
	for _, id := range ids {
		b, err := s.rdb.Get(ctx, sessKey(id)).Bytes()
		if err != nil {
			continue
		}
		var sess Session
		if json.Unmarshal(b, &sess) != nil {
			continue
		}
		sess.Role = role
		nb, _ := json.Marshal(sess)
		s.rdb.Set(ctx, sessKey(id), nb, redis.KeepTTL)
	}
	return nil
}
```

- [ ] **Step 3: Chạy test**

Run: `cd backend/api && go test ./internal/auth/...`
Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add backend/api
git commit -m "feat(api): redis session store with sliding 30d ttl and 90d absolute cap"
```

---

### Task 7: Google OAuth2 (state + PKCE) và dịch vụ đăng nhập

**Role:** Senior Golang Backend

**Files:**
- Create: `backend/api/internal/auth/google.go`, `backend/api/internal/service/auth.go`, `backend/api/internal/service/audit.go`
- Test: `backend/api/internal/auth/google_test.go`, `backend/api/internal/service/auth_test.go`

**Interfaces:**
- Consumes: `auth.Store` (Task 6), `repository.Repo`, `db.UpsertUserByGoogleSubParams`, `db.InsertAuditParams` (Task 4).
- Produces:
  - `auth.Identity{Sub, Email, Name, Picture string}`
  - `auth.TokenExchanger` interface `{ AuthCodeURL(state string, opts ...oauth2.AuthCodeOption) string; Exchange(ctx, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) }` (thỏa mãn bởi `*oauth2.Config`)
  - `auth.IDVerifier` interface `{ Verify(ctx, rawIDToken string) (Claims, error) }`; `auth.Claims{Sub, Email, Name, Picture string; EmailVerified bool}`
  - `auth.NewGoogle(ex TokenExchanger, v IDVerifier, rdb redis.UniversalClient) *Google`
  - `(*Google) Begin(ctx, redirectTo string) (authURL string, err error)`
  - `(*Google) Finish(ctx, code, state string) (Identity, redirectTo string, err error)`; lỗi `ErrInvalidState`, `ErrEmailNotVerified`
  - `auth.NewOIDCVerifier(ctx, clientID string) (IDVerifier, error)` — dùng `https://accounts.google.com`
  - `service.Auth{Repo *repository.Repo; Sessions *auth.Store; AdminEmails map[string]bool}`; `(*service.Auth) Login(ctx, id auth.Identity, ip, ua string) (auth.Session, db.User, error)`; lỗi `service.ErrUserDisabled`
  - `service.Audit(ctx, repo *repository.Repo, actorID, action, targetID, ip string, meta map[string]any) error`

- [ ] **Step 1: Test Google flow với fake (fail trước)**

`backend/api/internal/auth/google_test.go`:
```go
package auth

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
)

type fakeEx struct {
	gotVerifier string
	cfg         *oauth2.Config
}

func (f *fakeEx) AuthCodeURL(state string, opts ...oauth2.AuthCodeOption) string {
	return f.cfg.AuthCodeURL(state, opts...)
}
func (f *fakeEx) Exchange(_ context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	// oauth2.VerifierOption đặt code_verifier; dùng cfg giả để đọc lại qua URL không khả thi,
	// nên fake chỉ ghi nhận số option và trả token có id_token.
	if len(opts) == 0 {
		return nil, errors.New("missing PKCE verifier")
	}
	f.gotVerifier = "set"
	return (&oauth2.Token{AccessToken: "at"}).WithExtra(map[string]any{"id_token": "raw-" + code}), nil
}

type fakeVerifier struct{ claims Claims }

func (v fakeVerifier) Verify(_ context.Context, raw string) (Claims, error) {
	if raw != "raw-good" {
		return Claims{}, errors.New("bad token")
	}
	return v.claims, nil
}

func newGoogle(t *testing.T, c Claims) (*Google, *fakeEx) {
	mr := miniredis.RunT(t)
	ex := &fakeEx{cfg: &oauth2.Config{ClientID: "cid", Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.google.com/o/oauth2/v2/auth"}, Scopes: []string{"openid", "email", "profile"}}}
	return NewGoogle(ex, fakeVerifier{claims: c}, redis.NewClient(&redis.Options{Addr: mr.Addr()})), ex
}

func TestBeginFinishHappyPath(t *testing.T) {
	g, ex := newGoogle(t, Claims{Sub: "s1", Email: "A@x.com", EmailVerified: true, Name: "A"})
	ctx := context.Background()
	u, err := g.Begin(ctx, "/app/admin")
	if err != nil {
		t.Fatal(err)
	}
	q, _ := url.Parse(u)
	state := q.Query().Get("state")
	if state == "" || q.Query().Get("code_challenge_method") != "S256" || q.Query().Get("code_challenge") == "" {
		t.Fatalf("missing state/PKCE in %s", u)
	}
	id, redirect, err := g.Finish(ctx, "good", state)
	if err != nil || id.Sub != "s1" || id.Email != "a@x.com" || redirect != "/app/admin" || ex.gotVerifier == "" {
		t.Fatalf("finish: %v %+v %q", err, id, redirect)
	}
	if _, _, err := g.Finish(ctx, "good", state); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("state must be single-use, got %v", err)
	}
}

func TestRejectsUnverifiedEmailAndOpenRedirect(t *testing.T) {
	g, _ := newGoogle(t, Claims{Sub: "s1", Email: "a@x.com", EmailVerified: false})
	ctx := context.Background()
	u, _ := g.Begin(ctx, "https://evil.com")
	q, _ := url.Parse(u)
	_, _, err := g.Finish(ctx, "good", q.Query().Get("state"))
	if !errors.Is(err, ErrEmailNotVerified) {
		t.Fatalf("want ErrEmailNotVerified, got %v", err)
	}
	g2, _ := newGoogle(t, Claims{Sub: "s1", Email: "a@x.com", EmailVerified: true})
	u2, _ := g2.Begin(ctx, "https://evil.com")
	q2, _ := url.Parse(u2)
	_, redirect, _ := g2.Finish(ctx, "good", q2.Query().Get("state"))
	if redirect != "/app" {
		t.Fatalf("open redirect not blocked: %q", redirect)
	}
}
```

Run: `cd backend/api && go get golang.org/x/oauth2 github.com/coreos/go-oidc/v3/oidc && go test ./internal/auth/...`
Expected: FAIL (`undefined: NewGoogle`).

- [ ] **Step 2: Cài đặt google.go**

`backend/api/internal/auth/google.go`:
```go
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
)

var (
	ErrInvalidState     = errors.New("invalid oauth state")
	ErrEmailNotVerified = errors.New("email not verified")
)

type Identity struct{ Sub, Email, Name, Picture string }

type Claims struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

type TokenExchanger interface {
	AuthCodeURL(state string, opts ...oauth2.AuthCodeOption) string
	Exchange(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error)
}

type IDVerifier interface {
	Verify(ctx context.Context, rawIDToken string) (Claims, error)
}

type oidcVerifier struct{ v *oidc.IDTokenVerifier }

func (o oidcVerifier) Verify(ctx context.Context, raw string) (Claims, error) {
	tok, err := o.v.Verify(ctx, raw)
	if err != nil {
		return Claims{}, err
	}
	var c Claims
	err = tok.Claims(&c)
	return c, err
}

func NewOIDCVerifier(ctx context.Context, clientID string) (IDVerifier, error) {
	p, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return nil, err
	}
	return oidcVerifier{v: p.Verifier(&oidc.Config{ClientID: clientID})}, nil
}

type Google struct {
	ex  TokenExchanger
	v   IDVerifier
	rdb redis.UniversalClient
}

func NewGoogle(ex TokenExchanger, v IDVerifier, rdb redis.UniversalClient) *Google {
	return &Google{ex: ex, v: v, rdb: rdb}
}

type pendingState struct {
	Verifier   string `json:"verifier"`
	RedirectTo string `json:"redirect_to"`
}

// safeRedirect chỉ cho phép đường dẫn nội bộ bắt đầu bằng /app.
func safeRedirect(p string) string {
	if strings.HasPrefix(p, "/app") && !strings.HasPrefix(p, "//") {
		return p
	}
	return "/app"
}

func (g *Google) Begin(ctx context.Context, redirectTo string) (string, error) {
	state, err := randomID()
	if err != nil {
		return "", err
	}
	verifier := oauth2.GenerateVerifier()
	b, _ := json.Marshal(pendingState{Verifier: verifier, RedirectTo: safeRedirect(redirectTo)})
	if err := g.rdb.Set(ctx, "oauth:state:"+state, b, 10*time.Minute).Err(); err != nil {
		return "", err
	}
	return g.ex.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)), nil
}

func (g *Google) Finish(ctx context.Context, code, state string) (Identity, string, error) {
	b, err := g.rdb.GetDel(ctx, "oauth:state:"+state).Bytes()
	if err != nil {
		return Identity{}, "", ErrInvalidState
	}
	var ps pendingState
	if err := json.Unmarshal(b, &ps); err != nil {
		return Identity{}, "", ErrInvalidState
	}
	tok, err := g.ex.Exchange(ctx, code, oauth2.VerifierOption(ps.Verifier))
	if err != nil {
		return Identity{}, "", err
	}
	raw, _ := tok.Extra("id_token").(string)
	c, err := g.v.Verify(ctx, raw)
	if err != nil {
		return Identity{}, "", err
	}
	if !c.EmailVerified {
		return Identity{}, "", ErrEmailNotVerified
	}
	return Identity{Sub: c.Sub, Email: strings.ToLower(c.Email), Name: c.Name, Picture: c.Picture}, ps.RedirectTo, nil
}
```

Run: `go test ./internal/auth/...` → PASS.

- [ ] **Step 3: Test service.Auth (fail trước)**

`backend/api/internal/service/auth_test.go`:
```go
package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
	"github.com/alpham/api/internal/testutil"
	"github.com/redis/go-redis/v9"
)

func newAuth(t *testing.T) *Auth {
	mr := miniredis.RunT(t)
	return &Auth{
		Repo:        repository.New(testutil.NewPostgres(t)),
		Sessions:    auth.NewStore(redis.NewClient(&redis.Options{Addr: mr.Addr()}), 30*24*time.Hour, 90*24*time.Hour),
		AdminEmails: map[string]bool{"boss@x.com": true},
	}
}

func TestLoginAssignsAdminFromEnvAndAudits(t *testing.T) {
	a := newAuth(t)
	ctx := context.Background()
	sess, u, err := a.Login(ctx, auth.Identity{Sub: "s1", Email: "boss@x.com", Name: "B"}, "1.1.1.1", "ua")
	if err != nil || u.Role != db.UserRoleAdmin || sess.Role != "admin" {
		t.Fatalf("%v %+v %+v", err, u, sess)
	}
	logs, _ := a.Repo.Q.ListAudit(ctx, db.ListAuditParams{BeforeID: 1 << 62, Lim: 10})
	if len(logs) != 1 || logs[0].Action != "login" {
		t.Fatalf("audit: %+v", logs)
	}
	_, u2, _ := a.Login(ctx, auth.Identity{Sub: "s2", Email: "joe@x.com"}, "", "")
	if u2.Role != db.UserRoleUser {
		t.Fatal("non-admin email must be user")
	}
}

func TestLoginRejectsDisabled(t *testing.T) {
	a := newAuth(t)
	ctx := context.Background()
	_, u, _ := a.Login(ctx, auth.Identity{Sub: "s1", Email: "joe@x.com"}, "", "")
	if _, err := a.Repo.Q.UpdateUserRoleStatus(ctx, db.UpdateUserRoleStatusParams{ID: u.ID, Role: u.Role, Status: db.UserStatusDisabled}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.Login(ctx, auth.Identity{Sub: "s1", Email: "joe@x.com"}, "", ""); !errors.Is(err, ErrUserDisabled) {
		t.Fatalf("want ErrUserDisabled, got %v", err)
	}
}
```

Run: `go test ./internal/service/...` → FAIL.

- [ ] **Step 4: Cài đặt service**

`backend/api/internal/service/audit.go`:
```go
package service

import (
	"context"
	"encoding/json"

	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
	"github.com/jackc/pgx/v5/pgtype"
)

func parseUUID(s string) pgtype.UUID {
	var u pgtype.UUID
	if s != "" {
		_ = u.Scan(s)
	}
	return u
}

func Audit(ctx context.Context, repo *repository.Repo, actorID, action, targetID, ip string, meta map[string]any) error {
	if meta == nil {
		meta = map[string]any{}
	}
	b, _ := json.Marshal(meta)
	return repo.Q.InsertAudit(ctx, db.InsertAuditParams{
		ActorID: parseUUID(actorID), Action: action, TargetID: parseUUID(targetID), Metadata: b, Ip: ip,
	})
}
```

`backend/api/internal/service/auth.go`:
```go
package service

import (
	"context"
	"errors"

	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
)

var ErrUserDisabled = errors.New("user disabled")

type Auth struct {
	Repo        *repository.Repo
	Sessions    *auth.Store
	AdminEmails map[string]bool
}

func UUIDString(u db.User) string {
	v, _ := u.ID.Value()
	s, _ := v.(string)
	return s
}

func (a *Auth) Login(ctx context.Context, id auth.Identity, ip, ua string) (auth.Session, db.User, error) {
	role := db.UserRoleUser
	if a.AdminEmails[id.Email] {
		role = db.UserRoleAdmin
	}
	u, err := a.Repo.Q.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{
		GoogleSub: id.Sub, Email: id.Email, Name: id.Name, AvatarUrl: id.Picture, Role: role,
	})
	if err != nil {
		return auth.Session{}, db.User{}, err
	}
	if u.Status == db.UserStatusDisabled {
		return auth.Session{}, u, ErrUserDisabled
	}
	sess, err := a.Sessions.Create(ctx, UUIDString(u), string(u.Role), ip, ua)
	if err != nil {
		return auth.Session{}, u, err
	}
	_ = Audit(ctx, a.Repo, UUIDString(u), "login", UUIDString(u), ip, nil)
	return sess, u, nil
}
```

Run: `go test ./internal/service/... ./internal/auth/...` → PASS.

- [ ] **Step 5: Commit**

```bash
git add backend/api
git commit -m "feat(api): google oauth with state+PKCE and login service with admin bootstrap"
```

---
### Task 8: Gin middleware (RequestID, Logger, Recover, OriginCheck, Session, RequireAuth, RequireRole)

**Role:** Senior Golang Backend

**Files:**
- Create: `backend/api/internal/middleware/{requestid.go, logger.go, recover.go, origin.go, session.go, rbac.go}`
- Test: `backend/api/internal/middleware/middleware_test.go`

**Interfaces:**
- Consumes: `httpx.WriteProblem`, `httpx.RequestIDKey` (Task 3), `auth.Store`, `auth.Session` (Task 6).
- Produces (package `middleware`):
  - `RequestID() gin.HandlerFunc` — đọc/đặt header `X-Request-ID`, lưu `httpx.RequestIDKey`
  - `Logger(l *slog.Logger) gin.HandlerFunc`, `Recover(l *slog.Logger) gin.HandlerFunc`
  - `OriginCheck(allowed []string) gin.HandlerFunc` — POST/PUT/PATCH/DELETE phải có `Origin` thuộc allowlist, không thì 403 `bad_origin`
  - `SessionLoader(store *auth.Store, cookieName string) gin.HandlerFunc` — nạp `auth.Session` vào context key `SessionKey` nếu có
  - `RequireAuth() gin.HandlerFunc` → 401 `unauthenticated`; `RequireRole(role string) gin.HandlerFunc` → 403 `forbidden`
  - `CurrentSession(c *gin.Context) (auth.Session, bool)`
  - `const SessionKey = "session"`, `const CookieName = "alpham_sid"`

- [ ] **Step 1: Viết test (fail trước)**

`backend/api/internal/middleware/middleware_test.go`:
```go
package middleware

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/alpham/api/internal/auth"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func setup(t *testing.T) (*gin.Engine, *auth.Store) {
	gin.SetMode(gin.TestMode)
	mr := miniredis.RunT(t)
	store := auth.NewStore(redis.NewClient(&redis.Options{Addr: mr.Addr()}), 30*24*time.Hour, 90*24*time.Hour)
	r := gin.New()
	l := slog.New(slog.NewTextHandler(io.Discard, nil))
	r.Use(RequestID(), Recover(l), Logger(l), OriginCheck([]string{"http://localhost"}), SessionLoader(store, CookieName))
	r.GET("/public", func(c *gin.Context) { c.String(200, c.GetString("request_id")) })
	r.POST("/write", RequireAuth(), func(c *gin.Context) { c.Status(204) })
	r.GET("/admin", RequireAuth(), RequireRole("admin"), func(c *gin.Context) { c.Status(200) })
	r.GET("/panic", func(c *gin.Context) { panic("boom") })
	return r, store
}

func do(r http.Handler, method, path, origin, sid string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if sid != "" {
		req.AddCookie(&http.Cookie{Name: CookieName, Value: sid})
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRequestIDAndRecover(t *testing.T) {
	r, _ := setup(t)
	w := do(r, "GET", "/public", "", "")
	if w.Body.String() == "" || w.Header().Get("X-Request-ID") != w.Body.String() {
		t.Fatalf("request id: %q %q", w.Body.String(), w.Header().Get("X-Request-ID"))
	}
	if w := do(r, "GET", "/panic", "", ""); w.Code != 500 || w.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("recover: %d", w.Code)
	}
}

func TestOriginAndAuth(t *testing.T) {
	r, store := setup(t)
	user, _ := store.Create(context.Background(), "u1", "user", "", "")
	admin, _ := store.Create(context.Background(), "u2", "admin", "", "")
	cases := []struct {
		name, method, path, origin, sid string
		want                            int
	}{
		{"write no origin", "POST", "/write", "", user.ID, 403},
		{"write evil origin", "POST", "/write", "https://evil.com", user.ID, 403},
		{"write no session", "POST", "/write", "http://localhost", "", 401},
		{"write ok", "POST", "/write", "http://localhost", user.ID, 204},
		{"admin as user", "GET", "/admin", "", user.ID, 403},
		{"admin ok", "GET", "/admin", "", admin.ID, 200},
		{"bad cookie", "GET", "/admin", "", "nope", 401},
	}
	for _, tc := range cases {
		if w := do(r, tc.method, tc.path, tc.origin, tc.sid); w.Code != tc.want {
			t.Errorf("%s: got %d want %d", tc.name, w.Code, tc.want)
		}
	}
}
```

Run: `cd backend/api && go test ./internal/middleware/...`
Expected: FAIL (undefined symbols).

- [ ] **Step 2: Cài đặt**

`backend/api/internal/middleware/requestid.go`:
```go
package middleware

import (
	"github.com/alpham/api/internal/httpx"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if id == "" || len(id) > 64 {
			id = uuid.NewString()
		}
		c.Set(httpx.RequestIDKey, id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}
```

`backend/api/internal/middleware/logger.go`:
```go
package middleware

import (
	"log/slog"
	"time"

	"github.com/alpham/api/internal/httpx"
	"github.com/gin-gonic/gin"
)

func Logger(l *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		l.Info("http",
			"method", c.Request.Method, "path", c.FullPath(), "status", c.Writer.Status(),
			"dur_ms", time.Since(start).Milliseconds(), "request_id", c.GetString(httpx.RequestIDKey))
	}
}
```

`backend/api/internal/middleware/recover.go`:
```go
package middleware

import (
	"log/slog"
	"net/http"

	"github.com/alpham/api/internal/httpx"
	"github.com/gin-gonic/gin"
)

func Recover(l *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				l.Error("panic", "err", r, "request_id", c.GetString(httpx.RequestIDKey))
				httpx.WriteProblem(c, http.StatusInternalServerError, "internal", "unexpected error")
			}
		}()
		c.Next()
	}
}
```

`backend/api/internal/middleware/origin.go`:
```go
package middleware

import (
	"net/http"

	"github.com/alpham/api/internal/httpx"
	"github.com/gin-gonic/gin"
)

func OriginCheck(allowed []string) gin.HandlerFunc {
	ok := map[string]bool{}
	for _, o := range allowed {
		ok[o] = true
	}
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			if !ok[c.GetHeader("Origin")] {
				httpx.WriteProblem(c, http.StatusForbidden, "bad_origin", "origin not allowed")
				return
			}
		}
		c.Next()
	}
}
```

`backend/api/internal/middleware/session.go`:
```go
package middleware

import (
	"github.com/alpham/api/internal/auth"
	"github.com/gin-gonic/gin"
)

const (
	SessionKey = "session"
	CookieName = "alpham_sid"
)

func SessionLoader(store *auth.Store, cookieName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if sid, err := c.Cookie(cookieName); err == nil {
			if sess, err := store.Get(c.Request.Context(), sid); err == nil {
				c.Set(SessionKey, sess)
			}
		}
		c.Next()
	}
}

func CurrentSession(c *gin.Context) (auth.Session, bool) {
	v, ok := c.Get(SessionKey)
	if !ok {
		return auth.Session{}, false
	}
	s, ok := v.(auth.Session)
	return s, ok
}
```

`backend/api/internal/middleware/rbac.go`:
```go
package middleware

import (
	"net/http"

	"github.com/alpham/api/internal/httpx"
	"github.com/gin-gonic/gin"
)

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := CurrentSession(c); !ok {
			httpx.WriteProblem(c, http.StatusUnauthorized, "unauthenticated", "login required")
			return
		}
		c.Next()
	}
}

func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		s, ok := CurrentSession(c)
		if !ok || s.Role != role {
			httpx.WriteProblem(c, http.StatusForbidden, "forbidden", role+" only")
			return
		}
		c.Next()
	}
}
```

- [ ] **Step 3: Chạy test**

Run: `cd backend/api && go get github.com/google/uuid && go test ./internal/middleware/...`
Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add backend/api
git commit -m "feat(api): request id, logging, recover, origin check, session and rbac middleware"
```

---
### Task 9: HTTP handlers (auth, me, admin) + wiring main

**Role:** Senior Golang Backend

**Files:**
- Create: `backend/api/internal/handler/server.go`, `backend/api/internal/handler/responses.go`, `backend/api/internal/handler/auth.go`, `backend/api/internal/handler/me.go`, `backend/api/internal/handler/admin.go`, `backend/api/internal/handler/system.go`
- Modify: `backend/api/cmd/server/main.go` (thay toàn bộ)
- Test: `backend/api/internal/handler/handler_test.go`

**Interfaces:**
- Consumes: `gen.StrictServerInterface`, `gen.NewStrictHandler`, `gen.RegisterHandlersWithOptions`, `gen.GinServerOptions` (Task 5); middleware (Task 8); `service.Auth`, `service.Audit` (Task 7); `auth.Store`, `auth.Google` (Task 6–7); `repository.Repo` (Task 4).
- Produces:
  - `handler.Server{Cfg *config.Config; Repo *repository.Repo; Sessions *auth.Store; Google *auth.Google; AuthSvc *service.Auth; Analysis alphamv1.AnalysisServiceClient; Log *slog.Logger}`
  - `handler.NewRouter(s *Server) *gin.Engine` — đăng ký `/healthz`, `/readyz`, và mọi route `/api/v1/*`
  - `handler.toAPIUser(db.User) gen.User`
  - Kiểu response tùy biến: `problemResp`, `redirectResp`, `noContentResp` (implement các phương thức `Visit<Op>Response`)
  - Quy tắc guard theo đường dẫn: `/api/v1/auth/google/*` public; `/api/v1/admin/*` và `/api/v1/system/*` cần admin; còn lại cần đăng nhập.

> Ghi chú cho người làm: trong gin strict server do oapi-codegen sinh, tham số `ctx context.Context` của mỗi method chính là `*gin.Context`. Mở `internal/handler/gen/api.gen.go` để xác nhận tên các kiểu `<Op>RequestObject`, `<Op>ResponseObject`, `<Op>200JSONResponse` trước khi viết code. Tên dưới đây theo quy ước của oapi-codegen v2.4.

- [ ] **Step 1: Viết test (fail trước)**

`backend/api/internal/handler/handler_test.go`:
```go
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/config"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/service"
	"github.com/alpham/api/internal/testutil"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
)

type fakeEx struct{ cfg *oauth2.Config }

func (f fakeEx) AuthCodeURL(s string, o ...oauth2.AuthCodeOption) string { return f.cfg.AuthCodeURL(s, o...) }
func (f fakeEx) Exchange(_ context.Context, code string, _ ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	return (&oauth2.Token{AccessToken: "x"}).WithExtra(map[string]any{"id_token": code}), nil
}

type fakeV struct{}

func (fakeV) Verify(_ context.Context, raw string) (auth.Claims, error) {
	parts := strings.SplitN(raw, ":", 2) // "sub:email"
	if len(parts) != 2 {
		return auth.Claims{}, errors.New("bad")
	}
	return auth.Claims{Sub: parts[0], Email: parts[1], EmailVerified: true, Name: parts[0]}, nil
}

type env struct {
	r *gin.Engine
	s *Server
}

func newEnv(t *testing.T) env {
	gin.SetMode(gin.TestMode)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	cfg := &config.Config{Env: "dev", AllowedOrigins: []string{"http://localhost"}, AdminEmails: map[string]bool{"boss@x.com": true},
		SessionTTL: 30 * 24 * time.Hour, SessionMaxAge: 90 * 24 * time.Hour}
	repo := repository.New(testutil.NewPostgres(t))
	store := auth.NewStore(rdb, cfg.SessionTTL, cfg.SessionMaxAge)
	s := &Server{
		Cfg: cfg, Repo: repo, Sessions: store,
		Google:  auth.NewGoogle(fakeEx{cfg: &oauth2.Config{Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.google.com/auth"}}}, fakeV{}, rdb),
		AuthSvc: &service.Auth{Repo: repo, Sessions: store, AdminEmails: cfg.AdminEmails},
		Log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	return env{r: NewRouter(s), s: s}
}

// login thực hiện đủ luồng OAuth giả và trả cookie session.
func (e env) login(t *testing.T, sub, email string) *http.Cookie {
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/auth/google/login?redirect_to=/app/admin", nil))
	if w.Code != 302 {
		t.Fatalf("login status %d", w.Code)
	}
	loc, _ := url.Parse(w.Header().Get("Location"))
	state := loc.Query().Get("state")
	w = httptest.NewRecorder()
	e.r.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/auth/google/callback?code="+url.QueryEscape(sub+":"+email)+"&state="+state, nil))
	if w.Code != 302 || w.Header().Get("Location") != "/app/admin" {
		t.Fatalf("callback %d %q", w.Code, w.Header().Get("Location"))
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == "alpham_sid" {
			if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
				t.Fatalf("cookie attrs: %+v", c)
			}
			return c
		}
	}
	t.Fatal("no session cookie")
	return nil
}

func (e env) call(method, path string, c *http.Cookie, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Origin", "http://localhost")
	req.Header.Set("Content-Type", "application/json")
	if c != nil {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	return w
}

func TestMeAndLogout(t *testing.T) {
	e := newEnv(t)
	c := e.login(t, "s1", "joe@x.com")
	w := e.call("GET", "/api/v1/me", c, "")
	var me map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &me)
	if w.Code != 200 || me["email"] != "joe@x.com" || me["role"] != "user" {
		t.Fatalf("me: %d %s", w.Code, w.Body)
	}
	if w := e.call("POST", "/api/v1/auth/logout", c, ""); w.Code != 204 {
		t.Fatalf("logout %d", w.Code)
	}
	if w := e.call("GET", "/api/v1/me", c, ""); w.Code != 401 {
		t.Fatalf("after logout %d", w.Code)
	}
}

func TestAdminFlow(t *testing.T) {
	e := newEnv(t)
	admin := e.login(t, "a1", "boss@x.com")
	joe := e.login(t, "s1", "joe@x.com")
	if w := e.call("GET", "/api/v1/admin/users", joe, ""); w.Code != 403 {
		t.Fatalf("user on admin route: %d", w.Code)
	}
	w := e.call("GET", "/api/v1/admin/users?limit=10", admin, "")
	var page struct {
		Items []map[string]any `json:"items"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &page)
	if w.Code != 200 || len(page.Items) != 2 {
		t.Fatalf("list: %d %s", w.Code, w.Body)
	}
	var joeID string
	for _, u := range page.Items {
		if u["email"] == "joe@x.com" {
			joeID = u["id"].(string)
		}
	}
	w = e.call("PATCH", "/api/v1/admin/users/"+joeID, admin, `{"status":"disabled"}`)
	if w.Code != 200 {
		t.Fatalf("disable: %d %s", w.Code, w.Body)
	}
	if w := e.call("GET", "/api/v1/me", joe, ""); w.Code != 401 {
		t.Fatalf("disabled user's session must be revoked: %d", w.Code)
	}
	if w := e.call("PATCH", "/api/v1/admin/users/"+joeID, admin, `{"role":"root"}`); w.Code != 400 {
		t.Fatalf("invalid role must be 400: %d", w.Code)
	}
	w = e.call("GET", "/api/v1/admin/audit-logs", admin, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"user.update"`) {
		t.Fatalf("audit: %d %s", w.Code, w.Body)
	}
}

func TestHealth(t *testing.T) {
	e := newEnv(t)
	if w := e.call("GET", "/healthz", nil, ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
}
```

Run: `cd backend/api && go test ./internal/handler/...`
Expected: FAIL (undefined `Server`, `NewRouter`).

- [ ] **Step 2: Kiểu response tùy biến**

`backend/api/internal/handler/responses.go`:
```go
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/alpham/api/internal/httpx"
)

type problemResp struct{ p httpx.Problem }

func newProblem(reqID string, status int, code, detail string) problemResp {
	return problemResp{httpx.Problem{Type: "https://alpham.local/problems/" + code, Title: http.StatusText(status),
		Status: status, Detail: detail, Code: code, RequestID: reqID}}
}

func (r problemResp) write(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(r.p.Status)
	return json.NewEncoder(w).Encode(r.p)
}

func (r problemResp) VisitAuthGoogleLoginResponse(w http.ResponseWriter) error    { return r.write(w) }
func (r problemResp) VisitAuthGoogleCallbackResponse(w http.ResponseWriter) error { return r.write(w) }
func (r problemResp) VisitAuthLogoutResponse(w http.ResponseWriter) error         { return r.write(w) }
func (r problemResp) VisitAuthLogoutAllResponse(w http.ResponseWriter) error      { return r.write(w) }
func (r problemResp) VisitGetMeResponse(w http.ResponseWriter) error              { return r.write(w) }
func (r problemResp) VisitAdminListUsersResponse(w http.ResponseWriter) error     { return r.write(w) }
func (r problemResp) VisitAdminUpdateUserResponse(w http.ResponseWriter) error    { return r.write(w) }
func (r problemResp) VisitAdminListAuditLogsResponse(w http.ResponseWriter) error { return r.write(w) }
func (r problemResp) VisitSystemPingAnalysisResponse(w http.ResponseWriter) error { return r.write(w) }
func (r problemResp) VisitChatDemoStreamResponse(w http.ResponseWriter) error     { return r.write(w) }

type redirectResp struct {
	location string
	cookies  []*http.Cookie
}

func (r redirectResp) write(w http.ResponseWriter) error {
	for _, c := range r.cookies {
		http.SetCookie(w, c)
	}
	w.Header().Set("Location", r.location)
	w.WriteHeader(http.StatusFound)
	return nil
}
func (r redirectResp) VisitAuthGoogleLoginResponse(w http.ResponseWriter) error    { return r.write(w) }
func (r redirectResp) VisitAuthGoogleCallbackResponse(w http.ResponseWriter) error { return r.write(w) }

type noContentResp struct{ cookies []*http.Cookie }

func (r noContentResp) write(w http.ResponseWriter) error {
	for _, c := range r.cookies {
		http.SetCookie(w, c)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
func (r noContentResp) VisitAuthLogoutResponse(w http.ResponseWriter) error    { return r.write(w) }
func (r noContentResp) VisitAuthLogoutAllResponse(w http.ResponseWriter) error { return r.write(w) }
```

- [ ] **Step 3: Server, router, guard**

`backend/api/internal/handler/server.go`:
```go
package handler

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/config"
	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/httpx"
	"github.com/alpham/api/internal/middleware"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/service"
	"github.com/gin-gonic/gin"
)

type Server struct {
	Cfg      *config.Config
	Repo     *repository.Repo
	Sessions *auth.Store
	Google   *auth.Google
	AuthSvc  *service.Auth
	Analysis alphamv1.AnalysisServiceClient
	Log      *slog.Logger
}

var _ gen.StrictServerInterface = (*Server)(nil)

func guard(c *gin.Context) {
	p := c.FullPath()
	switch {
	case strings.HasPrefix(p, "/api/v1/auth/google/"):
	case strings.HasPrefix(p, "/api/v1/admin/"), strings.HasPrefix(p, "/api/v1/system/"):
		middleware.RequireAuth()(c)
		if !c.IsAborted() {
			middleware.RequireRole("admin")(c)
		}
	default:
		middleware.RequireAuth()(c)
	}
}

func NewRouter(s *Server) *gin.Engine {
	r := gin.New()
	r.Use(middleware.RequestID(), middleware.Recover(s.Log), middleware.Logger(s.Log),
		middleware.OriginCheck(s.Cfg.AllowedOrigins), middleware.SessionLoader(s.Sessions, middleware.CookieName))
	r.GET("/healthz", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.GET("/readyz", func(c *gin.Context) {
		if err := s.Repo.Pool.Ping(c); err != nil {
			httpx.WriteProblem(c, http.StatusServiceUnavailable, "db_unavailable", err.Error())
			return
		}
		c.String(http.StatusOK, "ready")
	})
	gen.RegisterHandlersWithOptions(r, gen.NewStrictHandler(s, nil), gen.GinServerOptions{
		BaseURL:     "/api/v1",
		Middlewares: []gen.MiddlewareFunc{gen.MiddlewareFunc(guard)},
	})
	return r
}

func reqID(c *gin.Context) string { return c.GetString(httpx.RequestIDKey) }

func (s *Server) sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: middleware.CookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.Cfg.CookieSecure, SameSite: http.SameSiteLaxMode}
}
```

- [ ] **Step 4: Auth handlers**

`backend/api/internal/handler/auth.go`:
```go
package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/middleware"
	"github.com/alpham/api/internal/service"
	"github.com/gin-gonic/gin"
)

func (s *Server) AuthGoogleLogin(ctx context.Context, req gen.AuthGoogleLoginRequestObject) (gen.AuthGoogleLoginResponseObject, error) {
	c := ctx.(*gin.Context)
	redirectTo := ""
	if req.Params.RedirectTo != nil {
		redirectTo = *req.Params.RedirectTo
	}
	u, err := s.Google.Begin(c, redirectTo)
	if err != nil {
		return newProblem(reqID(c), http.StatusInternalServerError, "oauth_begin_failed", err.Error()), nil
	}
	return redirectResp{location: u}, nil
}

func (s *Server) AuthGoogleCallback(ctx context.Context, req gen.AuthGoogleCallbackRequestObject) (gen.AuthGoogleCallbackResponseObject, error) {
	c := ctx.(*gin.Context)
	id, redirectTo, err := s.Google.Finish(c, req.Params.Code, req.Params.State)
	if err != nil {
		code := "oauth_failed"
		switch {
		case errors.Is(err, auth.ErrInvalidState):
			code = "invalid_state"
		case errors.Is(err, auth.ErrEmailNotVerified):
			code = "email_not_verified"
		}
		return newProblem(reqID(c), http.StatusBadRequest, code, "đăng nhập thất bại"), nil
	}
	sess, _, err := s.AuthSvc.Login(c, id, c.ClientIP(), c.Request.UserAgent())
	if errors.Is(err, service.ErrUserDisabled) {
		return newProblem(reqID(c), http.StatusForbidden, "user_disabled", "tài khoản đã bị khóa"), nil
	}
	if err != nil {
		return newProblem(reqID(c), http.StatusInternalServerError, "login_failed", err.Error()), nil
	}
	return redirectResp{location: redirectTo, cookies: []*http.Cookie{s.sessionCookie(sess.ID, int(s.Cfg.SessionMaxAge.Seconds()))}}, nil
}

func (s *Server) AuthLogout(ctx context.Context, _ gen.AuthLogoutRequestObject) (gen.AuthLogoutResponseObject, error) {
	c := ctx.(*gin.Context)
	sess, _ := middleware.CurrentSession(c)
	_ = s.Sessions.Delete(c, sess.ID)
	_ = service.Audit(c, s.Repo, sess.UserID, "logout", sess.UserID, c.ClientIP(), nil)
	return noContentResp{cookies: []*http.Cookie{s.sessionCookie("", -1)}}, nil
}

func (s *Server) AuthLogoutAll(ctx context.Context, _ gen.AuthLogoutAllRequestObject) (gen.AuthLogoutAllResponseObject, error) {
	c := ctx.(*gin.Context)
	sess, _ := middleware.CurrentSession(c)
	_ = s.Sessions.DeleteAllForUser(c, sess.UserID)
	_ = service.Audit(c, s.Repo, sess.UserID, "logout_all", sess.UserID, c.ClientIP(), nil)
	return noContentResp{cookies: []*http.Cookie{s.sessionCookie("", -1)}}, nil
}
```

- [ ] **Step 5: Me + admin handlers**

`backend/api/internal/handler/me.go`:
```go
package handler

import (
	"context"
	"net/http"

	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/middleware"
	"github.com/alpham/api/internal/repository/db"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func toAPIUser(u db.User) gen.User {
	return gen.User{
		Id: uuid.UUID(u.ID.Bytes), Email: openapi_types.Email(u.Email), Name: u.Name, AvatarUrl: u.AvatarUrl,
		Role: gen.UserRole(u.Role), Status: gen.UserStatus(u.Status),
		CreatedAt: u.CreatedAt.Time, LastLoginAt: u.LastLoginAt.Time,
	}
}

func pgUUID(s string) (pgtype.UUID, bool) {
	var id pgtype.UUID
	return id, id.Scan(s) == nil
}

func (s *Server) GetMe(ctx context.Context, _ gen.GetMeRequestObject) (gen.GetMeResponseObject, error) {
	c := ctx.(*gin.Context)
	sess, _ := middleware.CurrentSession(c)
	id, _ := pgUUID(sess.UserID)
	u, err := s.Repo.Q.GetUser(c, id)
	if err != nil {
		return newProblem(reqID(c), http.StatusUnauthorized, "unauthenticated", "user not found"), nil
	}
	return gen.GetMe200JSONResponse(toAPIUser(u)), nil
}
```

`backend/api/internal/handler/admin.go`:
```go
package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/middleware"
	"github.com/alpham/api/internal/repository/db"
	"github.com/alpham/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func limitOf(p *int) int32 {
	if p == nil || *p < 1 || *p > 100 {
		return 50
	}
	return int32(*p)
}

func strOf(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func (s *Server) AdminListUsers(ctx context.Context, req gen.AdminListUsersRequestObject) (gen.AdminListUsersResponseObject, error) {
	c := ctx.(*gin.Context)
	page, err := s.Repo.ListUsersPage(c, strOf(req.Params.Cursor), limitOf(req.Params.Limit))
	if err != nil {
		return newProblem(reqID(c), http.StatusBadRequest, "bad_cursor", err.Error()), nil
	}
	out := gen.UserPage{Items: make([]gen.User, 0, len(page.Items))}
	for _, u := range page.Items {
		out.Items = append(out.Items, toAPIUser(u))
	}
	if page.NextCursor != "" {
		out.NextCursor = &page.NextCursor
	}
	return gen.AdminListUsers200JSONResponse(out), nil
}

func (s *Server) AdminUpdateUser(ctx context.Context, req gen.AdminUpdateUserRequestObject) (gen.AdminUpdateUserResponseObject, error) {
	c := ctx.(*gin.Context)
	actor, _ := middleware.CurrentSession(c)
	target := req.Id.String()
	if target == actor.UserID {
		return newProblem(reqID(c), http.StatusBadRequest, "self_modify", "không thể tự đổi quyền/khóa chính mình"), nil
	}
	id, _ := pgUUID(target)
	u, err := s.Repo.Q.GetUser(c, id)
	if err != nil {
		return newProblem(reqID(c), http.StatusNotFound, "not_found", "user not found"), nil
	}
	role, status := u.Role, u.Status
	if req.Body.Role != nil {
		role = db.UserRole(*req.Body.Role)
	}
	if req.Body.Status != nil {
		status = db.UserStatus(*req.Body.Status)
	}
	if !role.Valid() || !status.Valid() {
		return newProblem(reqID(c), http.StatusBadRequest, "invalid_value", "role/status không hợp lệ"), nil
	}
	updated, err := s.Repo.Q.UpdateUserRoleStatus(c, db.UpdateUserRoleStatusParams{ID: id, Role: role, Status: status})
	if err != nil {
		return newProblem(reqID(c), http.StatusInternalServerError, "update_failed", err.Error()), nil
	}
	if status == db.UserStatusDisabled {
		_ = s.Sessions.DeleteAllForUser(c, target)
	} else if role != u.Role {
		_ = s.Sessions.SetRoleForUser(c, target, string(role))
	}
	_ = service.Audit(c, s.Repo, actor.UserID, "user.update", target, c.ClientIP(),
		map[string]any{"role": role, "status": status, "prev_role": u.Role, "prev_status": u.Status})
	return gen.AdminUpdateUser200JSONResponse(toAPIUser(updated)), nil
}

func (s *Server) AdminListAuditLogs(ctx context.Context, req gen.AdminListAuditLogsRequestObject) (gen.AdminListAuditLogsResponseObject, error) {
	c := ctx.(*gin.Context)
	before := int64(1) << 62
	if cur := strOf(req.Params.Cursor); cur != "" {
		b, err := base64.RawURLEncoding.DecodeString(cur)
		n, err2 := strconv.ParseInt(string(b), 10, 64)
		if err != nil || err2 != nil {
			return newProblem(reqID(c), http.StatusBadRequest, "bad_cursor", "invalid cursor"), nil
		}
		before = n
	}
	lim := limitOf(req.Params.Limit)
	rows, err := s.Repo.Q.ListAudit(c, db.ListAuditParams{BeforeID: before, Lim: lim + 1})
	if err != nil {
		return newProblem(reqID(c), http.StatusInternalServerError, "query_failed", err.Error()), nil
	}
	out := gen.AuditLogPage{Items: []gen.AuditLog{}}
	for i, r := range rows {
		if int32(i) == lim {
			next := base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(rows[i-1].ID, 10)))
			out.NextCursor = &next
			break
		}
		var meta map[string]interface{}
		_ = json.Unmarshal(r.Metadata, &meta)
		item := gen.AuditLog{Id: r.ID, Action: r.Action, Metadata: meta, Ip: r.Ip, CreatedAt: r.CreatedAt.Time}
		if r.ActorID.Valid {
			a := uuid.UUID(r.ActorID.Bytes)
			item.ActorId = &a
		}
		if r.TargetID.Valid {
			t := uuid.UUID(r.TargetID.Bytes)
			item.TargetId = &t
		}
		out.Items = append(out.Items, item)
	}
	return gen.AdminListAuditLogs200JSONResponse(out), nil
}
```

`backend/api/internal/handler/system.go` (tạm thời; Task 11 thay bằng gọi gRPC thật):
```go
package handler

import (
	"context"
	"net/http"

	"github.com/alpham/api/internal/handler/gen"
	"github.com/gin-gonic/gin"
)

func (s *Server) SystemPingAnalysis(ctx context.Context, _ gen.SystemPingAnalysisRequestObject) (gen.SystemPingAnalysisResponseObject, error) {
	c := ctx.(*gin.Context)
	return newProblem(reqID(c), http.StatusBadGateway, "analysis_unavailable", "analysis client not configured"), nil
}

func (s *Server) ChatDemoStream(ctx context.Context, _ gen.ChatDemoStreamRequestObject) (gen.ChatDemoStreamResponseObject, error) {
	c := ctx.(*gin.Context)
	return newProblem(reqID(c), http.StatusBadGateway, "analysis_unavailable", "analysis client not configured"), nil
}
```

- [ ] **Step 6: main.go đầy đủ**

`backend/api/cmd/server/main.go`:
```go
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
```

- [ ] **Step 7: Chạy test và build**

Run: `cd backend/api && go mod tidy && go build ./... && go test ./internal/handler/...`
Expected: PASS. Nếu compile báo sai tên kiểu sinh (ví dụ `AvatarUrl`), sửa theo tên trong `internal/handler/gen/api.gen.go`.

- [ ] **Step 8: Commit**

```bash
git add backend/api
git commit -m "feat(api): auth, me and admin handlers on strict server with path-based guard"
```

---
### Task 10: Python analysis skeleton (Flask health + gRPC AnalysisService + alembic)

**Role:** Senior Python Finance

**Files:**
- Create: `backend/analysis/pyproject.toml`, `backend/analysis/Makefile`, `backend/analysis/alembic.ini`, `backend/analysis/migrations/env.py`, `backend/analysis/migrations/script.py.mako`, `backend/analysis/migrations/versions/0001_baseline.py`, `backend/analysis/app/__init__.py`, `backend/analysis/app/config.py`, `backend/analysis/app/db.py`, `backend/analysis/app/controllers/__init__.py`, `backend/analysis/app/controllers/health.py`, `backend/analysis/app/controllers/analysis_servicer.py`, `backend/analysis/app/grpc_server.py`, `backend/analysis/app/main.py`, `backend/analysis/app/{models,views,services}/__init__.py`
- Test: `backend/analysis/tests/conftest.py`, `backend/analysis/tests/test_health.py`, `backend/analysis/tests/test_analysis_servicer.py`

**Interfaces:**
- Consumes: `app.grpc.gen.alpham.v1.{analysis_pb2, analysis_pb2_grpc, common_pb2}` (Task 2).
- Produces:
  - `app.config.Settings` (pydantic-settings): `database_url: str` (env `DATABASE_URL_ANALYSIS`), `grpc_addr: str = "0.0.0.0:50051"`, `http_port: int = 8000`, `api_grpc_addr: str = "api:50052"` (env `API_GRPC_ADDR`), `demo_token_delay: float = 0.05`
  - `app.create_app(settings: Settings, engine: sqlalchemy.Engine | None = None) -> flask.Flask` — routes `/healthz`, `/readyz`, `/metrics`
  - `app.controllers.analysis_servicer.AnalysisServicer(settings)` — `Ping`, `StreamDemo`
  - `app.grpc_server.build_server(settings, port: str | None = None) -> grpc.Server`
  - `python -m app.main` chạy gRPC + HTTP

- [ ] **Step 1: pyproject + Makefile**

`backend/analysis/pyproject.toml`:
```toml
[project]
name = "alpham-analysis"
version = "0.1.0"
requires-python = ">=3.12,<3.13"
dependencies = [
  "flask>=3.0",
  "waitress>=3.0",
  "grpcio>=1.66",
  "protobuf>=5.28",
  "sqlalchemy>=2.0",
  "psycopg[binary]>=3.2",
  "alembic>=1.13",
  "pydantic-settings>=2.4",
  "prometheus-client>=0.21",
]

[dependency-groups]
dev = ["pytest>=8", "ruff>=0.6", "mypy>=1.11", "types-protobuf", "grpcio-testing>=1.66"]

[tool.ruff]
line-length = 110
extend-exclude = ["app/grpc/gen"]

[tool.mypy]
python_version = "3.12"
ignore_missing_imports = true
exclude = ["app/grpc/gen"]

[tool.pytest.ini_options]
testpaths = ["tests"]
```

`backend/analysis/Makefile`:
```makefile
.PHONY: install test lint run migrate
install: ; uv sync
test: ; uv run pytest -q
lint: ; uv run ruff check . && uv run mypy app
run: ; uv run python -m app.main
migrate: ; uv run alembic upgrade head
```

Run: `cd backend/analysis && uv sync`
Expected: tạo `.venv`, `uv.lock`.

- [ ] **Step 2: Viết test (fail trước)**

`backend/analysis/tests/conftest.py`:
```python
import pytest

from app.config import Settings


@pytest.fixture
def settings() -> Settings:
    return Settings(database_url="sqlite+pysqlite:///:memory:", demo_token_delay=0.0)
```

`backend/analysis/tests/test_health.py`:
```python
from sqlalchemy import create_engine

from app import create_app


def test_healthz_and_readyz_ok(settings):
    app = create_app(settings, engine=create_engine(settings.database_url))
    c = app.test_client()
    assert c.get("/healthz").status_code == 200
    r = c.get("/readyz")
    assert r.status_code == 200 and r.json == {"status": "ready"}


def test_readyz_fails_when_db_down(settings):
    app = create_app(settings, engine=create_engine("postgresql+psycopg://x:y@127.0.0.1:1/none"))
    r = app.test_client().get("/readyz")
    assert r.status_code == 503 and r.json["status"] == "db_unavailable"


def test_metrics_exposed(settings):
    app = create_app(settings, engine=create_engine(settings.database_url))
    r = app.test_client().get("/metrics")
    assert r.status_code == 200 and b"python_info" in r.data
```

`backend/analysis/tests/test_analysis_servicer.py`:
```python
import grpc

from app.grpc.gen.alpham.v1 import analysis_pb2, analysis_pb2_grpc, common_pb2
from app.grpc_server import build_server


def _start(settings):
    server = build_server(settings, port="127.0.0.1:0")
    port = server.add_insecure_port("127.0.0.1:0")
    server.start()
    return server, grpc.insecure_channel(f"127.0.0.1:{port}")


def test_ping_echoes(settings):
    server, ch = _start(settings)
    try:
        stub = analysis_pb2_grpc.AnalysisServiceStub(ch)
        resp = stub.Ping(common_pb2.PingRequest(message="hi"), timeout=5)
        assert resp.message == "hi" and resp.service == "analysis" and resp.server_time.seconds > 0
    finally:
        server.stop(None)


def test_stream_demo_yields_tokens_then_done(settings):
    server, ch = _start(settings)
    try:
        stub = analysis_pb2_grpc.AnalysisServiceStub(ch)
        chunks = list(stub.StreamDemo(analysis_pb2.StreamDemoRequest(prompt="xin chao"), timeout=5))
        assert len(chunks) >= 3
        assert chunks[-1].done is True and all(not c.done for c in chunks[:-1])
        assert "xin chao" in "".join(c.text for c in chunks)
    finally:
        server.stop(None)
```

Run: `cd backend/analysis && uv run pytest -q`
Expected: FAIL (`ModuleNotFoundError: app.config`).

- [ ] **Step 3: Cài đặt**

`backend/analysis/app/config.py`:
```python
from pydantic import Field
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    model_config = SettingsConfigDict(env_file=None, extra="ignore", populate_by_name=True)

    database_url: str = Field(alias="DATABASE_URL_ANALYSIS")
    grpc_addr: str = Field(default="0.0.0.0:50051", alias="GRPC_ADDR")
    http_port: int = Field(default=8000, alias="HTTP_PORT")
    api_grpc_addr: str = Field(default="api:50052", alias="API_GRPC_ADDR")
    demo_token_delay: float = Field(default=0.05, alias="DEMO_TOKEN_DELAY")
```

`backend/analysis/app/db.py`:
```python
from sqlalchemy import Engine, create_engine


def make_engine(url: str) -> Engine:
    return create_engine(url, pool_pre_ping=True, pool_size=5, max_overflow=5)
```

`backend/analysis/app/controllers/health.py`:
```python
from flask import Blueprint, Response, current_app, jsonify
from prometheus_client import CONTENT_TYPE_LATEST, generate_latest
from sqlalchemy import text

bp = Blueprint("health", __name__)


@bp.get("/healthz")
def healthz():
    return "ok", 200


@bp.get("/readyz")
def readyz():
    try:
        with current_app.config["ENGINE"].connect() as conn:
            conn.execute(text("select 1"))
    except Exception:  # noqa: BLE001 - mọi lỗi DB đều là chưa sẵn sàng
        return jsonify(status="db_unavailable"), 503
    return jsonify(status="ready"), 200


@bp.get("/metrics")
def metrics():
    return Response(generate_latest(), mimetype=CONTENT_TYPE_LATEST)
```

`backend/analysis/app/__init__.py`:
```python
from flask import Flask
from sqlalchemy import Engine

from app.config import Settings
from app.db import make_engine


def create_app(settings: Settings, engine: Engine | None = None) -> Flask:
    app = Flask(__name__)
    app.config["SETTINGS"] = settings
    app.config["ENGINE"] = engine or make_engine(settings.database_url)
    from app.controllers.health import bp as health_bp

    app.register_blueprint(health_bp)
    return app
```

`backend/analysis/app/controllers/analysis_servicer.py`:
```python
import time
from collections.abc import Iterator

import grpc
from google.protobuf.timestamp_pb2 import Timestamp

from app.config import Settings
from app.grpc.gen.alpham.v1 import analysis_pb2, analysis_pb2_grpc, common_pb2


class AnalysisServicer(analysis_pb2_grpc.AnalysisServiceServicer):
    def __init__(self, settings: Settings) -> None:
        self._settings = settings

    def Ping(self, request: common_pb2.PingRequest, context: grpc.ServicerContext) -> common_pb2.PingResponse:
        ts = Timestamp()
        ts.GetCurrentTime()
        return common_pb2.PingResponse(message=request.message, service="analysis", server_time=ts)

    def StreamDemo(
        self, request: analysis_pb2.StreamDemoRequest, context: grpc.ServicerContext
    ) -> Iterator[analysis_pb2.StreamDemoChunk]:
        text = f"AlphaM demo stream: {request.prompt or 'xin chào'} — kết nối gRPC hoạt động."
        for word in text.split(" "):
            if not context.is_active():
                return
            yield analysis_pb2.StreamDemoChunk(text=word + " ", done=False)
            time.sleep(self._settings.demo_token_delay)
        yield analysis_pb2.StreamDemoChunk(text="", done=True)
```

`backend/analysis/app/grpc_server.py`:
```python
from concurrent import futures

import grpc

from app.config import Settings
from app.controllers.analysis_servicer import AnalysisServicer
from app.grpc.gen.alpham.v1 import analysis_pb2_grpc


def build_server(settings: Settings, port: str | None = None) -> grpc.Server:
    """Tạo server; nếu port=None thì bind settings.grpc_addr. Test tự add port."""
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=16))
    analysis_pb2_grpc.add_AnalysisServiceServicer_to_server(AnalysisServicer(settings), server)
    if port is None:
        server.add_insecure_port(settings.grpc_addr)
    return server
```

`backend/analysis/app/main.py`:
```python
import logging

from waitress import serve

from app import create_app
from app.config import Settings
from app.grpc_server import build_server


def main() -> None:
    logging.basicConfig(level=logging.INFO)
    settings = Settings()  # đọc từ biến môi trường
    grpc_server = build_server(settings)
    grpc_server.start()
    logging.info("grpc listening on %s", settings.grpc_addr)
    try:
        serve(create_app(settings), host="0.0.0.0", port=settings.http_port)
    finally:
        grpc_server.stop(grace=5)


if __name__ == "__main__":
    main()
```

Tạo các file rỗng: `app/controllers/__init__.py`, `app/models/__init__.py`, `app/views/__init__.py`, `app/services/__init__.py`.

- [ ] **Step 4: Chạy test**

Run: `cd backend/analysis && uv run pytest -q && uv run ruff check . && uv run mypy app`
Expected: 5 passed; ruff, mypy sạch.

- [ ] **Step 5: Alembic cho schema `analysis`**

`backend/analysis/alembic.ini`:
```ini
[alembic]
script_location = migrations
[loggers]
keys = root
[handlers]
keys = console
[formatters]
keys = generic
[logger_root]
level = WARN
handlers = console
[handler_console]
class = StreamHandler
args = (sys.stderr,)
formatter = generic
[formatter_generic]
format = %(levelname)s %(name)s %(message)s
```

`backend/analysis/migrations/env.py`:
```python
import os

from alembic import context
from sqlalchemy import create_engine

url = os.environ["DATABASE_URL_ANALYSIS"]


def run_migrations_online() -> None:
    engine = create_engine(url)
    with engine.connect() as conn:
        context.configure(connection=conn, version_table_schema="analysis", include_schemas=True)
        with context.begin_transaction():
            context.run_migrations()


run_migrations_online()
```

`backend/analysis/migrations/script.py.mako`:
```mako
"""${message}

Revision ID: ${up_revision}
Revises: ${down_revision | comma,n}
"""
from alembic import op
import sqlalchemy as sa

revision = ${repr(up_revision)}
down_revision = ${repr(down_revision)}
branch_labels = None
depends_on = None


def upgrade() -> None:
    ${upgrades if upgrades else "pass"}


def downgrade() -> None:
    ${downgrades if downgrades else "pass"}
```

`backend/analysis/migrations/versions/0001_baseline.py`:
```python
"""baseline: schema analysis đã được tạo bởi init SQL; bảng thật thêm ở #5

Revision ID: 0001
Revises:
"""

revision = "0001"
down_revision = None
branch_labels = None
depends_on = None


def upgrade() -> None:
    pass


def downgrade() -> None:
    pass
```

Run: `cd backend/analysis && set -a && . ../../.env && set +a && uv run alembic upgrade head`
Expected: `Running upgrade  -> 0001`; bảng `analysis.alembic_version` tồn tại.

- [ ] **Step 6: Commit**

```bash
git add backend/analysis
git commit -m "feat(analysis): flask health/metrics, grpc AnalysisService ping+stream demo, alembic baseline"
```

---
### Task 11: gRPC hai chiều + endpoint ping-analysis và SSE demo

**Role:** Senior Golang Backend (+ Python Finance cho phía Python)

**Files:**
- Create: `backend/api/internal/grpc/client/analysis.go`, `backend/api/internal/grpc/server/marketdata.go`, `backend/api/internal/handler/sse.go`, `backend/analysis/app/grpc/client.py`, `scripts/contract-grpc.sh`
- Modify: `backend/api/internal/handler/system.go` (thay toàn bộ), `backend/api/cmd/server/main.go` (thêm gRPC server + client)
- Test: `backend/api/internal/handler/system_test.go`, `backend/api/internal/grpc/server/marketdata_test.go`, `backend/api/internal/grpc/client/contract_test.go` (build tag `contract`), `backend/analysis/tests/test_api_client.py`

**Interfaces:**
- Consumes: `alphamv1.AnalysisServiceClient`, `alphamv1.MarketDataServiceServer` (Task 2); `handler.Server` (Task 9); `middleware.CurrentSession`.
- Produces:
  - `client.DialAnalysis(addr string) (*grpc.ClientConn, alphamv1.AnalysisServiceClient, error)` — kèm interceptor gắn metadata
  - `client.WithIdentity(ctx context.Context, userID, role, requestID string) context.Context`
  - `server.MarketData{}` implement `alphamv1.MarketDataServiceServer`; `server.Serve(addr string) (*grpc.Server, net.Listener, error)`
  - `handler.sseResp` (Visit `ChatDemoStream`) — event `token` (`{"text":...}`), `done` (`{}`), `error` (problem JSON)
  - Python: `app.grpc.client.ping_api(addr: str, message: str, timeout: float = 5.0) -> common_pb2.PingResponse`

- [ ] **Step 1: Test SSE + ping với client giả (fail trước)**

`backend/api/internal/handler/system_test.go`:
```go
package handler

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type fakeStream struct {
	grpc.ClientStream
	chunks []*alphamv1.StreamDemoChunk
}

func (f *fakeStream) Recv() (*alphamv1.StreamDemoChunk, error) {
	if len(f.chunks) == 0 {
		return nil, io.EOF
	}
	c := f.chunks[0]
	f.chunks = f.chunks[1:]
	return c, nil
}

type fakeAnalysis struct{ gotMD metadata.MD }

func (f *fakeAnalysis) Ping(ctx context.Context, in *alphamv1.PingRequest, _ ...grpc.CallOption) (*alphamv1.PingResponse, error) {
	f.gotMD, _ = metadata.FromOutgoingContext(ctx)
	return &alphamv1.PingResponse{Message: in.Message, Service: "analysis", ServerTime: timestamppb.New(time.Unix(1700000000, 0))}, nil
}

func (f *fakeAnalysis) StreamDemo(ctx context.Context, _ *alphamv1.StreamDemoRequest, _ ...grpc.CallOption) (grpc.ServerStreamingClient[alphamv1.StreamDemoChunk], error) {
	return &fakeStream{chunks: []*alphamv1.StreamDemoChunk{{Text: "xin "}, {Text: "chào"}, {Done: true}}}, nil
}

func TestPingAnalysisAdminOnlyAndForwardsIdentity(t *testing.T) {
	e := newEnv(t)
	fa := &fakeAnalysis{}
	e.s.Analysis = fa
	admin := e.login(t, "a1", "boss@x.com")
	joe := e.login(t, "s1", "joe@x.com")
	if w := e.call("GET", "/api/v1/system/ping-analysis", joe, ""); w.Code != 403 {
		t.Fatalf("user: %d", w.Code)
	}
	w := e.call("GET", "/api/v1/system/ping-analysis", admin, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"service":"analysis"`) {
		t.Fatalf("ping: %d %s", w.Code, w.Body)
	}
	if fa.gotMD.Get("x-user-role")[0] != "admin" || fa.gotMD.Get("x-request-id")[0] == "" {
		t.Fatalf("metadata not forwarded: %v", fa.gotMD)
	}
}

func TestDemoStreamSSE(t *testing.T) {
	e := newEnv(t)
	e.s.Analysis = &fakeAnalysis{}
	joe := e.login(t, "s1", "joe@x.com")
	w := e.call("GET", "/api/v1/chat/demo/stream?prompt=hi", joe, "")
	body := w.Body.String()
	if w.Code != 200 || w.Header().Get("Content-Type") != "text/event-stream" {
		t.Fatalf("sse: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	want := "event: token\ndata: {\"text\":\"xin \"}\n\nevent: token\ndata: {\"text\":\"chào\"}\n\nevent: done\ndata: {}\n\n"
	if body != want {
		t.Fatalf("body:\n%q\nwant:\n%q", body, want)
	}
}
```

Run: `cd backend/api && go test ./internal/handler/ -run 'Ping|Demo'`
Expected: FAIL (vẫn trả 502 từ stub Task 9).

- [ ] **Step 2: Client gRPC có interceptor metadata**

`backend/api/internal/grpc/client/analysis.go`:
```go
package client

import (
	"context"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

func WithIdentity(ctx context.Context, userID, role, requestID string) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "x-user-id", userID, "x-user-role", role, "x-request-id", requestID)
}

func DialAnalysis(addr string) (*grpc.ClientConn, alphamv1.AnalysisServiceClient, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultServiceConfig(`{"methodConfig":[{"name":[{"service":"alpham.v1.AnalysisService","method":"Ping"}],
			"retryPolicy":{"maxAttempts":3,"initialBackoff":"0.1s","maxBackoff":"1s","backoffMultiplier":2,"retryableStatusCodes":["UNAVAILABLE"]}}]}`))
	if err != nil {
		return nil, nil, err
	}
	return conn, alphamv1.NewAnalysisServiceClient(conn), nil
}
```

- [ ] **Step 3: Handler thật + SSE**

`backend/api/internal/handler/sse.go`:
```go
package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/httpx"
	"google.golang.org/grpc"
)

type sseResp struct {
	stream grpc.ServerStreamingClient[alphamv1.StreamDemoChunk]
	reqID  string
}

func writeEvent(w http.ResponseWriter, event string, v any) {
	b, _ := json.Marshal(v)
	_, _ = io.WriteString(w, "event: "+event+"\ndata: "+string(b)+"\n\n")
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func (r sseResp) VisitChatDemoStreamResponse(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	for {
		chunk, err := r.stream.Recv()
		if errors.Is(err, io.EOF) {
			writeEvent(w, "done", struct{}{})
			return nil
		}
		if err != nil {
			writeEvent(w, "error", httpx.Problem{Type: "https://alpham.local/problems/stream_failed", Title: "Bad Gateway",
				Status: 502, Code: "stream_failed", Detail: err.Error(), RequestID: r.reqID})
			return nil
		}
		if chunk.Done {
			writeEvent(w, "done", struct{}{})
			return nil
		}
		writeEvent(w, "token", map[string]string{"text": chunk.Text})
	}
}
```

`backend/api/internal/handler/system.go` (thay toàn bộ):
```go
package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/alpham/api/internal/grpc/client"
	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/middleware"
	"github.com/gin-gonic/gin"
)

func (s *Server) outgoing(c *gin.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	sess, _ := middleware.CurrentSession(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
	return client.WithIdentity(ctx, sess.UserID, sess.Role, reqID(c)), cancel
}

func (s *Server) SystemPingAnalysis(ctx context.Context, _ gen.SystemPingAnalysisRequestObject) (gen.SystemPingAnalysisResponseObject, error) {
	c := ctx.(*gin.Context)
	if s.Analysis == nil {
		return newProblem(reqID(c), http.StatusBadGateway, "analysis_unavailable", "analysis client not configured"), nil
	}
	octx, cancel := s.outgoing(c, 5*time.Second)
	defer cancel()
	resp, err := s.Analysis.Ping(octx, &alphamv1.PingRequest{Message: "ping from api"})
	if err != nil {
		return newProblem(reqID(c), http.StatusBadGateway, "analysis_unavailable", err.Error()), nil
	}
	return gen.SystemPingAnalysis200JSONResponse(gen.PingResult{
		Message: resp.Message, Service: resp.Service, ServerTime: resp.ServerTime.AsTime()}), nil
}

func (s *Server) ChatDemoStream(ctx context.Context, req gen.ChatDemoStreamRequestObject) (gen.ChatDemoStreamResponseObject, error) {
	c := ctx.(*gin.Context)
	if s.Analysis == nil {
		return newProblem(reqID(c), http.StatusBadGateway, "analysis_unavailable", "analysis client not configured"), nil
	}
	octx, cancel := s.outgoing(c, 120*time.Second)
	prompt := ""
	if req.Params.Prompt != nil {
		prompt = *req.Params.Prompt
	}
	stream, err := s.Analysis.StreamDemo(octx, &alphamv1.StreamDemoRequest{Prompt: prompt})
	if err != nil {
		cancel()
		return newProblem(reqID(c), http.StatusBadGateway, "analysis_unavailable", err.Error()), nil
	}
	go func() { <-c.Request.Context().Done(); cancel() }() // client đóng tab → hủy stream gRPC
	return sseResp{stream: stream, reqID: reqID(c)}, nil
}
```

Run: `cd backend/api && go test ./internal/handler/...`
Expected: PASS.

- [ ] **Step 4: Go MarketDataService server (test trước)**

`backend/api/internal/grpc/server/marketdata_test.go`:
```go
package server

import (
	"context"
	"testing"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestPing(t *testing.T) {
	srv, lis, err := Serve("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Stop()
	conn, _ := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer conn.Close()
	resp, err := alphamv1.NewMarketDataServiceClient(conn).Ping(context.Background(), &alphamv1.PingRequest{Message: "hi"})
	if err != nil || resp.Message != "hi" || resp.Service != "api" {
		t.Fatalf("%v %+v", err, resp)
	}
}
```

`backend/api/internal/grpc/server/marketdata.go`:
```go
package server

import (
	"context"
	"net"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type MarketData struct {
	alphamv1.UnimplementedMarketDataServiceServer
}

func (MarketData) Ping(_ context.Context, in *alphamv1.PingRequest) (*alphamv1.PingResponse, error) {
	return &alphamv1.PingResponse{Message: in.Message, Service: "api", ServerTime: timestamppb.Now()}, nil
}

// Serve bind addr và phục vụ trong goroutine; server pool riêng với client pool (spec #1 §4).
func Serve(addr string) (*grpc.Server, net.Listener, error) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, nil, err
	}
	s := grpc.NewServer()
	alphamv1.RegisterMarketDataServiceServer(s, MarketData{})
	go func() { _ = s.Serve(lis) }()
	return s, lis, nil
}
```

Run: `go test ./internal/grpc/...` → PASS.

- [ ] **Step 5: Wiring main**

Trong `backend/api/cmd/server/main.go`, thêm import `"github.com/alpham/api/internal/grpc/client"` và `grpcserver "github.com/alpham/api/internal/grpc/server"`, và chèn trước `r := handler.NewRouter(srv)`:
```go
	conn, analysis, err := client.DialAnalysis(cfg.AnalysisGRPCAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	srv.Analysis = analysis
	gsrv, _, err := grpcserver.Serve(cfg.GRPCAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer gsrv.GracefulStop()
	lg.Info("grpc listening", "addr", cfg.GRPCAddr)
```

Run: `go build ./...` → OK.

- [ ] **Step 6: Python client gọi Go (test trước)**

`backend/analysis/tests/test_api_client.py`:
```python
from concurrent import futures

import grpc
from google.protobuf.timestamp_pb2 import Timestamp

from app.grpc.client import ping_api
from app.grpc.gen.alpham.v1 import common_pb2, marketdata_pb2_grpc


class _FakeMarketData(marketdata_pb2_grpc.MarketDataServiceServicer):
    def Ping(self, request, context):
        md = dict(context.invocation_metadata())
        ts = Timestamp()
        ts.GetCurrentTime()
        return common_pb2.PingResponse(message=request.message + "|" + md.get("x-caller", ""), service="api", server_time=ts)


def test_ping_api_roundtrip():
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=2))
    marketdata_pb2_grpc.add_MarketDataServiceServicer_to_server(_FakeMarketData(), server)
    port = server.add_insecure_port("127.0.0.1:0")
    server.start()
    try:
        resp = ping_api(f"127.0.0.1:{port}", "hello")
        assert resp.service == "api" and resp.message == "hello|analysis"
    finally:
        server.stop(None)
```

`backend/analysis/app/grpc/client.py`:
```python
import grpc

from app.grpc.gen.alpham.v1 import common_pb2, marketdata_pb2_grpc


def ping_api(addr: str, message: str, timeout: float = 5.0) -> common_pb2.PingResponse:
    with grpc.insecure_channel(addr) as ch:
        stub = marketdata_pb2_grpc.MarketDataServiceStub(ch)
        return stub.Ping(common_pb2.PingRequest(message=message), timeout=timeout, metadata=(("x-caller", "analysis"),))
```

Run: `cd backend/analysis && uv run pytest -q` → PASS.

- [ ] **Step 7: Contract test chéo ngôn ngữ**

`backend/api/internal/grpc/client/contract_test.go`:
```go
//go:build contract

package client

import (
	"context"
	"io"
	"os"
	"testing"
	"time"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
)

func TestContractWithPythonAnalysis(t *testing.T) {
	_, c, err := DialAnalysis(os.Getenv("ANALYSIS_GRPC_ADDR"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(WithIdentity(context.Background(), "u1", "user", "r1"), 10*time.Second)
	defer cancel()
	p, err := c.Ping(ctx, &alphamv1.PingRequest{Message: "x"})
	if err != nil || p.Service != "analysis" {
		t.Fatalf("ping: %v %+v", err, p)
	}
	st, err := c.StreamDemo(ctx, &alphamv1.StreamDemoRequest{Prompt: "contract"})
	if err != nil {
		t.Fatal(err)
	}
	gotDone := false
	for {
		ch, err := st.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		gotDone = gotDone || ch.Done
	}
	if !gotDone {
		t.Fatal("stream ended without done chunk")
	}
}
```

`scripts/contract-grpc.sh`:
```bash
#!/usr/bin/env bash
set -euo pipefail
ROOT=$(git rev-parse --show-toplevel)
cd "$ROOT/backend/analysis"
DATABASE_URL_ANALYSIS=sqlite+pysqlite:///:memory: GRPC_ADDR=127.0.0.1:55051 HTTP_PORT=18000 DEMO_TOKEN_DELAY=0 \
  uv run python -m app.main & PY=$!
trap 'kill $PY' EXIT
for i in $(seq 1 30); do curl -sf localhost:18000/healthz >/dev/null && break; sleep 0.5; done
cd "$ROOT/backend/api"
ANALYSIS_GRPC_ADDR=127.0.0.1:55051 go test -tags contract ./internal/grpc/client/...
echo "grpc contract OK"
```

Run: `chmod +x scripts/contract-grpc.sh && ./scripts/contract-grpc.sh`
Expected: `grpc contract OK`.

- [ ] **Step 8: Commit**

```bash
git add backend scripts/contract-grpc.sh
git commit -m "feat: bidirectional grpc (api<->analysis), ping-analysis endpoint, SSE demo stream, contract test"
```

---
### Task 12: Frontend app (Vite SPA) — auth, admin, SSE demo

**Role:** Senior Frontend (+ Senior UI/UX cho token và layout)

**Files:**
- Create: `frontend/app/package.json`, `frontend/app/vite.config.ts`, `frontend/app/tsconfig.json`, `frontend/app/index.html`, `frontend/app/orval.config.ts`, `frontend/app/components.json`
- Create: `frontend/app/src/main.tsx`, `src/styles/globals.css`, `src/lib/api/fetcher.ts`, `src/lib/sse.ts`, `src/lib/query-client.ts`, `src/router.tsx`
- Create: `src/features/auth/{use-session.ts, login-page.tsx, require-role.tsx}`, `src/features/shell/app-layout.tsx`, `src/features/profile/profile-page.tsx`, `src/features/admin/{users-page.tsx, audit-page.tsx}`, `src/features/system/sse-demo-page.tsx`
- Generated (commit): `src/lib/api/gen/**` (orval)
- Test: `src/test/setup.ts`, `src/test/handlers.ts`, `src/lib/sse.test.ts`, `src/lib/api/fetcher.test.ts`, `src/features/admin/users-page.test.tsx`

**Interfaces:**
- Consumes: `api/openapi.yml` (Task 5); endpoints từ Task 9, 11.
- Produces:
  - `customFetch<T>(url: string, init: RequestInit): Promise<T>` — mutator của orval; `credentials: "include"`; lỗi ném `ApiError{status, problem}`; 401 gọi `onUnauthorized()`
  - `setUnauthorizedHandler(fn: () => void)`
  - `streamSSE(url: string, onEvent: (ev: {event: string; data: unknown}) => void, signal?: AbortSignal): Promise<void>` — parser SSE dùng `fetch` + `ReadableStream`
  - Hooks sinh bởi orval: `useGetMe`, `useAdminListUsersInfinite`, `useAdminUpdateUser`, `useAdminListAuditLogsInfinite`, `useAuthLogout`, `useSystemPingAnalysis`; zod schemas trong `src/lib/api/gen/zod.ts`
  - Routes: `/app/login`, `/app` (profile), `/app/admin/users`, `/app/admin/audit`, `/app/system/sse-demo`

- [ ] **Step 1: Scaffold**

```bash
cd frontend && pnpm create vite@latest app --template react-ts && cd app
pnpm add @tanstack/react-query @tanstack/react-router zustand zod react-hook-form @hookform/resolvers framer-motion lucide-react clsx tailwind-merge class-variance-authority
pnpm add -D tailwindcss @tailwindcss/vite orval vitest @testing-library/react @testing-library/user-event @testing-library/jest-dom jsdom msw @fontsource/poppins @fontsource/roboto-mono
pnpm dlx shadcn@latest init -d && pnpm dlx shadcn@latest add button table badge dropdown-menu select skeleton sonner
```

`frontend/app/vite.config.ts`:
```ts
import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import path from "node:path";

export default defineConfig({
  base: "/app/",
  plugins: [react(), tailwindcss()],
  resolve: { alias: { "@": path.resolve(__dirname, "src") } },
  server: { port: 5173, proxy: { "/api": { target: "http://localhost:8080", changeOrigin: false } } },
  test: { environment: "jsdom", setupFiles: ["src/test/setup.ts"], globals: true },
});
```

`frontend/app/orval.config.ts`:
```ts
import { defineConfig } from "orval";

export default defineConfig({
  api: {
    input: "../../backend/api/api/openapi.yml",
    output: {
      mode: "tags-split",
      target: "src/lib/api/gen/endpoints.ts",
      schemas: "src/lib/api/gen/model",
      client: "react-query",
      baseUrl: "/api/v1",
      override: {
        mutator: { path: "src/lib/api/fetcher.ts", name: "customFetch" },
        query: { useInfinite: true, useInfiniteQueryParam: "cursor" },
      },
    },
  },
  zod: {
    input: "../../backend/api/api/openapi.yml",
    output: { mode: "single", client: "zod", target: "src/lib/api/gen/zod.ts" },
  },
});
```

Thêm scripts vào `package.json`: `"gen": "orval"`, `"test": "vitest run"`, `"lint": "tsc -b && eslint ."`.

`frontend/app/Makefile` (root `Makefile` gọi `$(MAKE) -C frontend/app ...`):
```makefile
.PHONY: install gen test lint build
install: ; pnpm install --frozen-lockfile
gen: ; pnpm gen
test: ; pnpm test
lint: ; pnpm lint
build: ; pnpm build
```

- [ ] **Step 2: Design tokens (spec #2)**

`frontend/app/src/styles/globals.css`:
```css
@import "tailwindcss";
@import "@fontsource/poppins/400.css";
@import "@fontsource/poppins/500.css";
@import "@fontsource/roboto-mono/400.css";

@theme {
  --color-bg: #0b0b0b;
  --color-surface: #111111;
  --color-surface-raised: #181818;
  --color-border: #232323;
  --color-border-strong: #333333;
  --color-text: #ededed;
  --color-text-muted: #8c8c8c;
  --color-text-disabled: #555555;
  --color-primary: #ffffff;
  --color-ceiling: #c084fc;
  --color-up: #22c55e;
  --color-ref: #eab308;
  --color-down: #ef4444;
  --color-floor: #38bdf8;
  --font-sans: "Poppins", system-ui, sans-serif;
  --font-mono: "Roboto Mono", ui-monospace, monospace;
  --text-xs: 12px;
  --text-sm: 13px;
  --text-base: 14px;
  --radius-sm: 2px;
  --radius: 2px;
}

html, body, #root { height: 100%; }
body { background: var(--color-bg); color: var(--color-text); font-family: var(--font-sans); font-size: 13px; }
.num { font-family: var(--font-mono); font-variant-numeric: tabular-nums; }
```

Sửa `components.json` của shadcn: `"style": "new-york"`, `"baseColor": "neutral"`, `"iconLibrary": "lucide"`. Sau khi `shadcn add`, thay mọi class `rounded-md|rounded-lg` trong `src/components/ui/*` bằng `rounded-sm` và bỏ `shadow-*`: `sed -i '' -E 's/rounded-(md|lg|xl)/rounded-sm/g; s/ shadow(-[a-z]+)?//g' src/components/ui/*.tsx`.

- [ ] **Step 3: Test fetcher + SSE parser (fail trước)**

`frontend/app/src/test/setup.ts`:
```ts
import "@testing-library/jest-dom/vitest";
import { afterAll, afterEach, beforeAll } from "vitest";
import { server } from "./handlers";

beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());
```

`frontend/app/src/test/handlers.ts`:
```ts
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";

export const users = [
  { id: "00000000-0000-0000-0000-000000000001", email: "boss@x.com", name: "Boss", avatar_url: "", role: "admin", status: "active", created_at: "2026-01-01T00:00:00Z", last_login_at: "2026-01-02T00:00:00Z" },
  { id: "00000000-0000-0000-0000-000000000002", email: "joe@x.com", name: "Joe", avatar_url: "", role: "user", status: "active", created_at: "2026-01-01T00:00:00Z", last_login_at: "2026-01-02T00:00:00Z" },
];

export const server = setupServer(
  http.get("/api/v1/me", () => HttpResponse.json(users[0])),
  http.get("/api/v1/admin/users", () => HttpResponse.json({ items: users, next_cursor: null })),
  http.patch("/api/v1/admin/users/:id", async ({ params, request }) => {
    const body = (await request.json()) as Record<string, string>;
    const u = users.find((x) => x.id === params.id)!;
    return HttpResponse.json({ ...u, ...body });
  }),
);
```

`frontend/app/src/lib/api/fetcher.test.ts`:
```ts
import { http, HttpResponse } from "msw";
import { describe, expect, it, vi } from "vitest";
import { server } from "@/test/handlers";
import { ApiError, customFetch, setUnauthorizedHandler } from "./fetcher";

describe("customFetch", () => {
  it("returns json on success", async () => {
    const me = await customFetch<{ email: string }>("/api/v1/me", { method: "GET" });
    expect(me.email).toBe("boss@x.com");
  });

  it("throws ApiError with problem and calls 401 handler", async () => {
    server.use(http.get("/api/v1/me", () =>
      HttpResponse.json({ status: 401, code: "unauthenticated", title: "Unauthorized" }, { status: 401, headers: { "Content-Type": "application/problem+json" } })));
    const spy = vi.fn();
    setUnauthorizedHandler(spy);
    await expect(customFetch("/api/v1/me", { method: "GET" })).rejects.toMatchObject({ status: 401, problem: { code: "unauthenticated" } });
    expect(spy).toHaveBeenCalledOnce();
  });

  it("returns undefined on 204", async () => {
    server.use(http.post("/api/v1/auth/logout", () => new HttpResponse(null, { status: 204 })));
    await expect(customFetch("/api/v1/auth/logout", { method: "POST" })).resolves.toBeUndefined();
  });

  it("ApiError is an Error", () => {
    expect(new ApiError(500, { code: "x" })).toBeInstanceOf(Error);
  });
});
```

`frontend/app/src/lib/sse.test.ts`:
```ts
import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";
import { server } from "@/test/handlers";
import { streamSSE } from "./sse";

it("parses events split across chunks", async () => {
  const enc = new TextEncoder();
  server.use(http.get("/api/v1/chat/demo/stream", () => new HttpResponse(new ReadableStream({
    start(c) {
      c.enqueue(enc.encode('event: token\ndata: {"text":"xin '));
      c.enqueue(enc.encode('"}\n\nevent: token\ndata: {"text":"chào"}\n\n'));
      c.enqueue(enc.encode("event: done\ndata: {}\n\n"));
      c.close();
    },
  }), { headers: { "Content-Type": "text/event-stream" } })));
  const got: { event: string; data: unknown }[] = [];
  await streamSSE("/api/v1/chat/demo/stream", (e) => got.push(e));
  expect(got).toEqual([
    { event: "token", data: { text: "xin " } },
    { event: "token", data: { text: "chào" } },
    { event: "done", data: {} },
  ]);
});
```

Run: `cd frontend/app && pnpm test`
Expected: FAIL (module not found).

- [ ] **Step 4: Cài đặt fetcher + SSE**

`frontend/app/src/lib/api/fetcher.ts`:
```ts
export type Problem = { type?: string; title?: string; status?: number; detail?: string; code?: string; request_id?: string };

export class ApiError extends Error {
  constructor(public status: number, public problem: Problem) {
    super(problem.detail || problem.title || `HTTP ${status}`);
  }
}

let onUnauthorized: () => void = () => {};
export const setUnauthorizedHandler = (fn: () => void) => { onUnauthorized = fn; };

export async function customFetch<T>(url: string, init: RequestInit): Promise<T> {
  const res = await fetch(url, { ...init, credentials: "include", headers: { "Content-Type": "application/json", ...init.headers } });
  if (res.status === 204) return undefined as T;
  const isJson = (res.headers.get("Content-Type") || "").includes("json");
  const body = isJson ? await res.json() : await res.text();
  if (!res.ok) {
    if (res.status === 401) onUnauthorized();
    throw new ApiError(res.status, isJson ? (body as Problem) : { status: res.status, detail: String(body) });
  }
  return body as T;
}

export default customFetch;
```

`frontend/app/src/lib/sse.ts`:
```ts
export type SSEEvent = { event: string; data: unknown };

export async function streamSSE(url: string, onEvent: (e: SSEEvent) => void, signal?: AbortSignal): Promise<void> {
  const res = await fetch(url, { credentials: "include", headers: { Accept: "text/event-stream" }, signal });
  if (!res.ok || !res.body) throw new Error(`SSE HTTP ${res.status}`);
  const reader = res.body.pipeThrough(new TextDecoderStream()).getReader();
  let buf = "";
  for (;;) {
    const { value, done } = await reader.read();
    if (done) break;
    buf += value;
    let idx: number;
    while ((idx = buf.indexOf("\n\n")) >= 0) {
      const raw = buf.slice(0, idx);
      buf = buf.slice(idx + 2);
      let event = "message";
      const data: string[] = [];
      for (const line of raw.split("\n")) {
        if (line.startsWith("event:")) event = line.slice(6).trim();
        else if (line.startsWith("data:")) data.push(line.slice(5).trimStart());
      }
      const text = data.join("\n");
      let parsed: unknown = text;
      try { parsed = JSON.parse(text); } catch { /* giữ chuỗi thô */ }
      onEvent({ event, data: parsed });
    }
  }
}
```

Run: `pnpm test` → fetcher + sse PASS.

- [ ] **Step 5: Sinh client**

Run: `cd frontend/app && pnpm gen && pnpm tsc -b`
Expected: tạo `src/lib/api/gen/**`; typecheck sạch.

- [ ] **Step 6: Query client, session, router, layout**

`frontend/app/src/lib/query-client.ts`:
```ts
import { QueryClient } from "@tanstack/react-query";
import { ApiError, setUnauthorizedHandler } from "./api/fetcher";

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: { staleTime: 30_000, retry: (n, e) => !(e instanceof ApiError && e.status < 500) && n < 2 },
  },
});

setUnauthorizedHandler(() => {
  queryClient.clear();
  if (!location.pathname.startsWith("/app/login")) {
    location.assign(`/app/login?redirect_to=${encodeURIComponent(location.pathname)}`);
  }
});
```

`frontend/app/src/features/auth/use-session.ts`:
```ts
import { useGetMe } from "@/lib/api/gen/me/me";

export function useSession() {
  const q = useGetMe({ query: { retry: false } });
  return { user: q.data, isLoading: q.isLoading, isAdmin: q.data?.role === "admin" };
}
```

`frontend/app/src/features/auth/login-page.tsx`:
```tsx
export function LoginPage() {
  const redirect = new URLSearchParams(location.search).get("redirect_to") ?? "/app";
  return (
    <div className="flex h-full items-center justify-center">
      <div className="w-80 border border-border bg-surface p-6">
        <img src="/app/logo.png" alt="AlphaM" className="mb-6 h-8 w-8" />
        <h1 className="mb-1 text-base font-medium">Đăng nhập AlphaM</h1>
        <p className="mb-6 text-xs text-text-muted">Dùng tài khoản Google được cấp quyền.</p>
        <a
          href={`/api/v1/auth/google/login?redirect_to=${encodeURIComponent(redirect)}`}
          className="block w-full rounded-sm bg-primary py-2 text-center text-sm font-medium text-bg"
        >
          Tiếp tục với Google
        </a>
      </div>
    </div>
  );
}
```

`frontend/app/src/features/auth/require-role.tsx`:
```tsx
import type { ReactNode } from "react";
import { useSession } from "./use-session";

export function RequireRole({ role, children }: { role: "admin" | "user"; children: ReactNode }) {
  const { user, isLoading } = useSession();
  if (isLoading) return null;
  if (!user || (role === "admin" && user.role !== "admin")) {
    return <div className="p-6 text-sm text-text-muted">Bạn không có quyền truy cập trang này.</div>;
  }
  return <>{children}</>;
}
```

`frontend/app/src/features/shell/app-layout.tsx`:
```tsx
import { Link, Outlet } from "@tanstack/react-router";
import { LogOut } from "lucide-react";
import { useAuthLogout } from "@/lib/api/gen/auth/auth";
import { useSession } from "@/features/auth/use-session";

const nav = "px-3 py-1.5 text-sm text-text-muted hover:text-text [&.active]:text-text";

export function AppLayout() {
  const { user, isAdmin } = useSession();
  const logout = useAuthLogout({ mutation: { onSuccess: () => location.assign("/app/login") } });
  return (
    <div className="flex h-full flex-col">
      <header className="flex h-10 items-center gap-2 border-b border-border px-3">
        <img src="/app/logo.png" alt="" className="h-5 w-5" />
        <span className="mr-4 text-sm font-medium">AlphaM</span>
        <Link to="/" className={nav}>Hồ sơ</Link>
        {isAdmin && <Link to="/admin/users" className={nav}>Người dùng</Link>}
        {isAdmin && <Link to="/admin/audit" className={nav}>Nhật ký</Link>}
        <Link to="/system/sse-demo" className={nav}>SSE demo</Link>
        <div className="ml-auto flex items-center gap-3 text-xs text-text-muted">
          <span>{user?.email}</span>
          <button aria-label="Đăng xuất" onClick={() => logout.mutate()} className="hover:text-text">
            <LogOut size={14} strokeWidth={1.5} />
          </button>
        </div>
      </header>
      <main className="min-h-0 flex-1 overflow-auto"><Outlet /></main>
    </div>
  );
}
```

`frontend/app/src/router.tsx`:
```tsx
import { createRootRoute, createRoute, createRouter } from "@tanstack/react-router";
import { AppLayout } from "@/features/shell/app-layout";
import { LoginPage } from "@/features/auth/login-page";
import { RequireRole } from "@/features/auth/require-role";
import { ProfilePage } from "@/features/profile/profile-page";
import { UsersPage } from "@/features/admin/users-page";
import { AuditPage } from "@/features/admin/audit-page";
import { SseDemoPage } from "@/features/system/sse-demo-page";

const root = createRootRoute();
const login = createRoute({ getParentRoute: () => root, path: "/login", component: LoginPage });
const shell = createRoute({ getParentRoute: () => root, id: "shell", component: AppLayout });
const profile = createRoute({ getParentRoute: () => shell, path: "/", component: ProfilePage });
const users = createRoute({ getParentRoute: () => shell, path: "/admin/users",
  component: () => <RequireRole role="admin"><UsersPage /></RequireRole> });
const audit = createRoute({ getParentRoute: () => shell, path: "/admin/audit",
  component: () => <RequireRole role="admin"><AuditPage /></RequireRole> });
const sse = createRoute({ getParentRoute: () => shell, path: "/system/sse-demo", component: SseDemoPage });

export const router = createRouter({
  routeTree: root.addChildren([login, shell.addChildren([profile, users, audit, sse])]),
  basepath: "/app",
});

declare module "@tanstack/react-router" {
  interface Register { router: typeof router }
}
```

`frontend/app/src/main.tsx`:
```tsx
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import { Toaster } from "@/components/ui/sonner";
import { queryClient } from "@/lib/query-client";
import { router } from "@/router";
import "@/styles/globals.css";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
      <Toaster theme="dark" />
    </QueryClientProvider>
  </StrictMode>,
);
```

Copy `logo.png` ở gốc repo vào `frontend/app/public/logo.png`.

> Đường dẫn import hook (`@/lib/api/gen/me/me`, `@/lib/api/gen/auth/auth`, `.../admin/admin`, `.../system/system`) theo `mode: "tags-split"` của orval — tên thư mục = tag trong OpenAPI (Task 5: `auth`, `me`, `admin`, `system`). Kiểm tra lại sau Step 5.

- [ ] **Step 7: Test trang admin users (fail trước)**

`frontend/app/src/features/admin/users-page.test.tsx`:
```tsx
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";
import { server } from "@/test/handlers";
import { UsersPage } from "./users-page";

function renderPage() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(<QueryClientProvider client={qc}><UsersPage /></QueryClientProvider>);
}

it("lists users and disables one", async () => {
  let patched: unknown;
  server.use(http.patch("/api/v1/admin/users/:id", async ({ request }) => {
    patched = await request.json();
    return HttpResponse.json({ id: "00000000-0000-0000-0000-000000000002", email: "joe@x.com", name: "Joe", avatar_url: "", role: "user", status: "disabled", created_at: "2026-01-01T00:00:00Z", last_login_at: "2026-01-02T00:00:00Z" });
  }));
  renderPage();
  const row = (await screen.findByText("joe@x.com")).closest("tr")!;
  await userEvent.click(within(row).getByRole("button", { name: "Khóa" }));
  expect(patched).toEqual({ status: "disabled" });
});
```

Run: `pnpm test` → FAIL.

- [ ] **Step 8: Các trang**

`frontend/app/src/features/admin/users-page.tsx`:
```tsx
import { useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { getAdminListUsersQueryKey, useAdminListUsersInfinite, useAdminUpdateUser } from "@/lib/api/gen/admin/admin";
import { ApiError } from "@/lib/api/fetcher";

const th = "h-6 border-b border-border px-2 text-left text-xs font-normal text-text-muted";
const td = "h-6 border-b border-border px-2 text-sm";

export function UsersPage() {
  const qc = useQueryClient();
  const q = useAdminListUsersInfinite({ limit: 50 }, {
    query: { getNextPageParam: (p) => p.next_cursor ?? undefined, initialPageParam: undefined },
  });
  const update = useAdminUpdateUser({
    mutation: {
      onSuccess: () => qc.invalidateQueries({ queryKey: getAdminListUsersQueryKey() }),
      onError: (e) => toast.error(e instanceof ApiError ? e.message : "Cập nhật thất bại"),
    },
  });
  const rows = q.data?.pages.flatMap((p) => p.items) ?? [];
  return (
    <div className="p-4">
      <h1 className="mb-3 text-base font-medium">Người dùng</h1>
      <table className="w-full border-collapse">
        <thead><tr><th className={th}>Email</th><th className={th}>Tên</th><th className={th}>Vai trò</th><th className={th}>Trạng thái</th><th className={th} /></tr></thead>
        <tbody>
          {rows.map((u) => (
            <tr key={u.id}>
              <td className={td}>{u.email}</td>
              <td className={td}>{u.name}</td>
              <td className={td}>
                <select
                  aria-label={`Vai trò ${u.email}`}
                  className="bg-transparent text-sm"
                  value={u.role}
                  onChange={(e) => update.mutate({ id: u.id, data: { role: e.target.value as "admin" | "user" } })}
                >
                  <option value="user">user</option><option value="admin">admin</option>
                </select>
              </td>
              <td className={td}>{u.status === "active" ? "Hoạt động" : "Đã khóa"}</td>
              <td className={`${td} text-right`}>
                <Button size="sm" variant="ghost"
                  onClick={() => update.mutate({ id: u.id, data: { status: u.status === "active" ? "disabled" : "active" } })}>
                  {u.status === "active" ? "Khóa" : "Mở khóa"}
                </Button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      {q.hasNextPage && <Button className="mt-3" size="sm" variant="outline" onClick={() => q.fetchNextPage()}>Tải thêm</Button>}
    </div>
  );
}
```

`frontend/app/src/features/admin/audit-page.tsx`:
```tsx
import { Button } from "@/components/ui/button";
import { useAdminListAuditLogsInfinite } from "@/lib/api/gen/admin/admin";

const td = "h-6 border-b border-border px-2 text-sm";

export function AuditPage() {
  const q = useAdminListAuditLogsInfinite({ limit: 50 }, {
    query: { getNextPageParam: (p) => p.next_cursor ?? undefined, initialPageParam: undefined },
  });
  const rows = q.data?.pages.flatMap((p) => p.items) ?? [];
  return (
    <div className="p-4">
      <h1 className="mb-3 text-base font-medium">Nhật ký hệ thống</h1>
      <table className="w-full border-collapse">
        <tbody>
          {rows.map((r) => (
            <tr key={r.id}>
              <td className={`${td} num text-text-muted`}>{new Date(r.created_at).toLocaleString("vi-VN")}</td>
              <td className={td}>{r.action}</td>
              <td className={`${td} num text-xs text-text-muted`}>{r.actor_id}</td>
              <td className={`${td} num text-xs text-text-muted`}>{r.ip}</td>
              <td className={`${td} num text-xs text-text-muted`}>{JSON.stringify(r.metadata)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {q.hasNextPage && <Button className="mt-3" size="sm" variant="outline" onClick={() => q.fetchNextPage()}>Tải thêm</Button>}
    </div>
  );
}
```

`frontend/app/src/features/profile/profile-page.tsx`:
```tsx
import { Button } from "@/components/ui/button";
import { useAuthLogoutAll } from "@/lib/api/gen/auth/auth";
import { useSession } from "@/features/auth/use-session";

export function ProfilePage() {
  const { user } = useSession();
  const logoutAll = useAuthLogoutAll({ mutation: { onSuccess: () => location.assign("/app/login") } });
  if (!user) return null;
  return (
    <div className="max-w-md p-4">
      <h1 className="mb-3 text-base font-medium">Hồ sơ</h1>
      <dl className="grid grid-cols-[120px_1fr] gap-y-1 text-sm">
        <dt className="text-text-muted">Email</dt><dd>{user.email}</dd>
        <dt className="text-text-muted">Tên</dt><dd>{user.name}</dd>
        <dt className="text-text-muted">Vai trò</dt><dd>{user.role}</dd>
      </dl>
      <Button className="mt-4" size="sm" variant="outline" onClick={() => logoutAll.mutate()}>Đăng xuất mọi thiết bị</Button>
    </div>
  );
}
```

`frontend/app/src/features/system/sse-demo-page.tsx`:
```tsx
import { useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { streamSSE } from "@/lib/sse";

export function SseDemoPage() {
  const [text, setText] = useState("");
  const [running, setRunning] = useState(false);
  const ctrl = useRef<AbortController | null>(null);

  async function run() {
    ctrl.current?.abort();
    ctrl.current = new AbortController();
    setText("");
    setRunning(true);
    try {
      await streamSSE("/api/v1/chat/demo/stream?prompt=xin%20chao", (e) => {
        if (e.event === "token") setText((t) => t + (e.data as { text: string }).text);
        if (e.event === "error") setText((t) => t + "\n[lỗi] " + JSON.stringify(e.data));
      }, ctrl.current.signal);
    } finally {
      setRunning(false);
    }
  }

  return (
    <div className="max-w-xl p-4">
      <h1 className="mb-3 text-base font-medium">SSE demo (api → gRPC → analysis)</h1>
      <div className="flex gap-2">
        <Button size="sm" onClick={run} disabled={running}>Chạy</Button>
        <Button size="sm" variant="outline" onClick={() => ctrl.current?.abort()} disabled={!running}>Dừng</Button>
      </div>
      <pre data-testid="sse-output" className="mt-3 min-h-24 whitespace-pre-wrap border border-border bg-surface p-3 text-sm">{text}</pre>
    </div>
  );
}
```

- [ ] **Step 9: Chạy test + build**

Run: `cd frontend/app && pnpm test && pnpm build`
Expected: mọi test PASS; `dist/` được tạo với `base=/app/`.

- [ ] **Step 10: Commit**

```bash
git add frontend/app
git commit -m "feat(frontend): vite spa with orval client, auth/admin pages and SSE demo"
```

---

### Task 13: Landing page (Astro)

**Role:** Senior UI/UX + Senior Frontend

**Files:**
- Create: `frontend/landing/package.json`, `frontend/landing/astro.config.mjs`, `frontend/landing/src/pages/index.astro`, `frontend/landing/public/{logo.png, alpham-bg.png}`

**Interfaces:**
- Produces: trang tĩnh build vào `frontend/landing/dist`, nút "Đăng nhập" trỏ `/app/login`.

- [ ] **Step 1: Scaffold**

```bash
cd frontend && pnpm create astro@latest landing -- --template minimal --no-install --no-git --typescript strict
cd landing && pnpm install && pnpm add @fontsource/poppins
cp ../../logo.png ../../alpham-bg.png public/
```

`frontend/landing/astro.config.mjs`:
```js
import { defineConfig } from "astro/config";
export default defineConfig({ site: "https://alpham.local", output: "static" });
```

- [ ] **Step 2: Trang**

`frontend/landing/src/pages/index.astro`:
```astro
---
import "@fontsource/poppins/400.css";
import "@fontsource/poppins/500.css";
---
<html lang="vi">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <link rel="icon" href="/logo.png" />
    <title>AlphaM — phân tích swing trading thị trường Việt Nam</title>
  </head>
  <body>
    <header>
      <img src="/logo.png" alt="AlphaM" width="24" height="24" />
      <a class="cta" href="/app/login">Đăng nhập</a>
    </header>
    <main>
      <img class="hero" src="/alpham-bg.png" alt="AlphaM" />
      <p>Nền tảng nội bộ: lọc cổ phiếu theo chiến lược swing, chấm điểm rủi ro, kế hoạch giao dịch và trợ lý AI.</p>
      <p class="muted">Thông tin tham khảo, không phải khuyến nghị đầu tư.</p>
    </main>
    <style is:global>
      body { margin: 0; background: #0b0b0b; color: #ededed; font: 14px/1.5 Poppins, system-ui, sans-serif; }
      header { display: flex; align-items: center; justify-content: space-between; height: 48px; padding: 0 24px; border-bottom: 1px solid #232323; }
      .cta { color: #0b0b0b; background: #fff; padding: 6px 14px; border-radius: 2px; text-decoration: none; font-size: 13px; font-weight: 500; }
      main { max-width: 720px; margin: 64px auto; padding: 0 24px; }
      .hero { width: 100%; border: 1px solid #232323; }
      .muted { color: #8c8c8c; font-size: 12px; }
    </style>
  </body>
</html>
```

- [ ] **Step 3: Build**

Run: `cd frontend/landing && pnpm build && test -f dist/index.html && grep -q '/app/login' dist/index.html && echo OK`
Expected: `OK`.

- [ ] **Step 4: Commit**

```bash
git add frontend/landing
git commit -m "feat(landing): minimal astro landing with login CTA"
```

---
### Task 14: Dockerfiles, NGINX, compose (dev full stack / staging / prod / edge)

**Role:** Senior Golang Backend (devops)

**Files:**
- Create: `backend/api/Dockerfile`, `backend/api/cmd/migrate/main.go`, `backend/analysis/Dockerfile`, `frontend/Dockerfile`, `deploy/nginx/web.conf`, `deploy/nginx/edge.conf`, `deploy/postgres/init/02-passwords.sh`, `deploy/compose/docker-compose.yml`, `deploy/compose/docker-compose.edge.yml`, `scripts/smoke-compose.sh`, `.dockerignore`
- Modify: `deploy/compose/docker-compose.dev.yml` (thêm profile `full`), `Makefile` (thêm `dev`, `dev-down`, `smoke-compose`)

**Interfaces:**
- Consumes: binary `cmd/server` (Task 9/11), `python -m app.main` (Task 10), `frontend/app/dist` + `frontend/landing/dist` (Task 12–13).
- Produces:
  - Images: `ghcr.io/${GHCR_ORG}/alpham-api:${IMAGE_TAG}`, `.../alpham-analysis:${IMAGE_TAG}`, `.../alpham-web:${IMAGE_TAG}`
  - Container `api` có 2 lệnh: `/server` và `/migrate`; `analysis` chạy `alembic upgrade head` qua `command: ["alembic","upgrade","head"]` khi migrate
  - Compose dịch vụ: `postgres`, `redis`, `migrate-api`, `migrate-analysis`, `api`, `analysis`, `web`; mạng ngoài `edge` (chỉ `web` gắn vào)
  - `make dev` → full stack ở `http://localhost` (cổng 80), khớp redirect URI Google dev

- [ ] **Step 1: Viết smoke test compose trước**

`scripts/smoke-compose.sh`:
```bash
#!/usr/bin/env bash
# Kiểm tra full stack dev qua nginx: landing, SPA, API (401 problem+json), health analysis qua gRPC đòi admin nên chỉ kiểm 401.
set -euo pipefail
BASE=${BASE:-http://localhost}
for i in $(seq 1 60); do curl -sf "$BASE/healthz" >/dev/null && break; sleep 2; done
curl -sf "$BASE/" | grep -q "/app/login"                              || { echo "FAIL landing"; exit 1; }
curl -sf "$BASE/app/" | grep -q '<div id="root">'                      || { echo "FAIL spa index"; exit 1; }
curl -sf "$BASE/app/admin/users" | grep -q '<div id="root">'           || { echo "FAIL spa fallback"; exit 1; }
hdr=$(curl -s -o /dev/null -w '%{http_code} %{content_type}' "$BASE/api/v1/me")
[[ "$hdr" == "401 application/problem+json" ]]                         || { echo "FAIL api: $hdr"; exit 1; }
loc=$(curl -s -o /dev/null -w '%{redirect_url}' "$BASE/api/v1/auth/google/login")
[[ "$loc" == https://accounts.google.com/* && "$loc" == *code_challenge_method=S256* ]] || { echo "FAIL oauth: $loc"; exit 1; }
echo "compose smoke OK"
```

Run: `chmod +x scripts/smoke-compose.sh && ./scripts/smoke-compose.sh`
Expected: FAIL (chưa có stack trên cổng 80).

- [ ] **Step 2: Lệnh migrate cho Go**

`backend/api/cmd/migrate/main.go`:
```go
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
	dsn := "pgx5" + strings.TrimPrefix(strings.TrimPrefix(url, "postgresql"), "postgres") + sep + "x-migrations-table=core.schema_migrations&x-migrations-table-quoted=1"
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
```

> `x-migrations-table-quoted=1` cần cho tên bảng có schema `core.schema_migrations`; giữ đồng bộ với target `migrate` trong `backend/api/Makefile` (Task 4) — sửa target đó thành `go run ./cmd/migrate` với `MIGRATIONS_DIR=migrations` để chỉ có một cách chạy migrate.

Sửa `backend/api/Makefile`:
```makefile
migrate: ; MIGRATIONS_DIR=migrations go run ./cmd/migrate
```

- [ ] **Step 3: Dockerfiles**

`.dockerignore` (gốc repo):
```
**/node_modules
**/dist
**/.venv
**/__pycache__
.git
.env
.env.*
!.env.example
```

`backend/api/Dockerfile` (build context = `backend/api`):
```dockerfile
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/admincli ./cmd/admincli

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ /
COPY migrations /migrations
EXPOSE 8080 50052
USER nonroot
ENTRYPOINT ["/server"]
```

> `cmd/admincli` được tạo ở Task 15; trước Task 15, bỏ dòng build admincli hoặc làm Task 15 trước khi build image.

`backend/analysis/Dockerfile` (build context = `backend/analysis`):
```dockerfile
FROM python:3.12-slim AS base
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 UV_COMPILE_BYTECODE=1 UV_LINK_MODE=copy
COPY --from=ghcr.io/astral-sh/uv:0.5 /uv /usr/local/bin/uv
WORKDIR /srv
COPY pyproject.toml uv.lock ./
RUN uv sync --frozen --no-dev --no-install-project
COPY . .
RUN uv sync --frozen --no-dev && useradd -r -u 10001 app
USER app
ENV PATH="/srv/.venv/bin:$PATH"
EXPOSE 8000 50051
CMD ["python", "-m", "app.main"]
```

`frontend/Dockerfile` (build context = `.` gốc repo, vì orval đọc `backend/api/api/openapi.yml`):
```dockerfile
FROM node:22-alpine AS build
RUN corepack enable
WORKDIR /src
COPY frontend/app/package.json frontend/app/pnpm-lock.yaml frontend/app/
COPY frontend/landing/package.json frontend/landing/pnpm-lock.yaml frontend/landing/
RUN cd frontend/app && pnpm install --frozen-lockfile && cd ../landing && pnpm install --frozen-lockfile
COPY frontend frontend
RUN cd frontend/app && pnpm build && cd ../landing && pnpm build

FROM nginx:1.27-alpine
COPY deploy/nginx/web.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/frontend/landing/dist /usr/share/nginx/html
COPY --from=build /src/frontend/app/dist /usr/share/nginx/html/app
```

> Client orval đã commit (`src/lib/api/gen`), nên image không cần chạy `pnpm gen`; CI kiểm `make gen-check` riêng.

- [ ] **Step 4: NGINX**

`deploy/nginx/web.conf` (trong container `web`, nghe :80, sau edge/Cloudflare):
```nginx
map $http_cf_connecting_ip $client_ip { default $http_cf_connecting_ip; "" $remote_addr; }

server {
  listen 80;
  server_name _;
  root /usr/share/nginx/html;
  server_tokens off;
  client_max_body_size 5m;

  add_header X-Content-Type-Options nosniff always;
  add_header Referrer-Policy strict-origin-when-cross-origin always;
  add_header X-Frame-Options DENY always;

  location = /healthz { access_log off; return 200 "ok"; }

  location /api/ {
    proxy_pass http://api:8080;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $client_ip;
    proxy_set_header X-Forwarded-Proto $http_x_forwarded_proto;
    proxy_set_header Connection "";
    proxy_buffering off;          # SSE
    proxy_cache off;
    proxy_read_timeout 300s;
  }

  location /app/assets/ { expires 1y; add_header Cache-Control "public, immutable"; try_files $uri =404; }
  location /app/ { try_files $uri /app/index.html; add_header Cache-Control "no-cache"; }
  location / { try_files $uri $uri/ /index.html; }
}
```

`deploy/nginx/edge.conf` (container `edge` dùng chung cho staging + prod; cert Cloudflare Origin mount từ `/srv/alpham/certs`):
```nginx
server {
  listen 443 ssl;
  http2 on;
  server_name ${PROD_HOST};
  ssl_certificate /certs/origin.pem;
  ssl_certificate_key /certs/origin.key;
  location / {
    proxy_pass http://alpham-prod-web-1:80;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header CF-Connecting-IP $http_cf_connecting_ip;
    proxy_set_header X-Forwarded-Proto https;
    proxy_set_header Connection "";
    proxy_buffering off;
    proxy_read_timeout 300s;
  }
}

server {
  listen 443 ssl;
  http2 on;
  server_name ${STAGING_HOST};
  ssl_certificate /certs/origin.pem;
  ssl_certificate_key /certs/origin.key;
  location / {
    proxy_pass http://alpham-staging-web-1:80;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header CF-Connecting-IP $http_cf_connecting_ip;
    proxy_set_header X-Forwarded-Proto https;
    proxy_set_header Connection "";
    proxy_buffering off;
    proxy_read_timeout 300s;
  }
}

server { listen 80 default_server; return 301 https://$host$request_uri; }
```

> Image `nginx:1.27-alpine` tự `envsubst` các file `*.template` trong `/etc/nginx/templates` → ta mount `edge.conf` vào `/etc/nginx/templates/default.conf.template`. Với `web.conf` không có biến nên copy thẳng. Lưu ý `$host`, `$request_uri`... không bị thay vì envsubst của image chỉ thay biến đã định nghĩa trong môi trường (`NGINX_ENVSUBST_FILTER` mặc định thay mọi biến có trong env, các biến nginx không tồn tại trong env nên giữ nguyên).

- [ ] **Step 5: Mật khẩu DB cho staging/prod**

`deploy/postgres/init/02-passwords.sh`:
```bash
#!/usr/bin/env bash
# Chạy sau 01-roles.sql khi khởi tạo volume. Dev không đặt biến → giữ mật khẩu dev.
set -euo pipefail
if [[ -n "${ALPHAM_API_DB_PASSWORD:-}" ]]; then
  psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v pw="$ALPHAM_API_DB_PASSWORD" <<<"ALTER ROLE alpham_api PASSWORD :'pw';"
fi
if [[ -n "${ALPHAM_ANALYSIS_DB_PASSWORD:-}" ]]; then
  psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v pw="$ALPHAM_ANALYSIS_DB_PASSWORD" <<<"ALTER ROLE alpham_analysis PASSWORD :'pw';"
fi
```

- [ ] **Step 6: Compose staging/prod (một file, khác nhau bằng project + env-file)**

`deploy/compose/docker-compose.yml`:
```yaml
# Dùng: docker compose -p alpham-<env> --env-file /srv/alpham/<env>/.env -f deploy/compose/docker-compose.yml up -d
x-api-env: &api-env
  APP_ENV: ${APP_ENV}
  PUBLIC_BASE_URL: ${PUBLIC_BASE_URL}
  ALLOWED_ORIGINS: ${ALLOWED_ORIGINS}
  GOOGLE_CLIENT_ID: ${GOOGLE_CLIENT_ID}
  GOOGLE_CLIENT_SECRET: ${GOOGLE_CLIENT_SECRET}
  GOOGLE_REDIRECT_URL: ${GOOGLE_REDIRECT_URL}
  ADMIN_EMAILS: ${ADMIN_EMAILS}
  DATABASE_URL_API: postgres://alpham_api:${ALPHAM_API_DB_PASSWORD}@postgres:5432/alpham?sslmode=disable
  REDIS_URL: redis://redis:6379/0
  ANALYSIS_GRPC_ADDR: analysis:50051
  INTEGRATIONS_MASTER_KEY: ${INTEGRATIONS_MASTER_KEY}

services:
  postgres:
    image: pgvector/pgvector:pg16
    restart: unless-stopped
    environment:
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
      POSTGRES_DB: alpham
      ALPHAM_API_DB_PASSWORD: ${ALPHAM_API_DB_PASSWORD}
      ALPHAM_ANALYSIS_DB_PASSWORD: ${ALPHAM_ANALYSIS_DB_PASSWORD}
    volumes:
      - pgdata:/var/lib/postgresql/data
      - ../postgres/init:/docker-entrypoint-initdb.d:ro
    healthcheck: { test: ["CMD-SHELL", "pg_isready -U postgres -d alpham"], interval: 5s, retries: 30 }

  redis:
    image: redis:7-alpine
    restart: unless-stopped
    command: ["redis-server", "--appendonly", "yes", "--maxmemory", "512mb", "--maxmemory-policy", "noeviction"]
    volumes: [redisdata:/data]
    healthcheck: { test: ["CMD", "redis-cli", "ping"], interval: 5s, retries: 30 }

  migrate-api:
    image: ghcr.io/${GHCR_ORG}/alpham-api:${IMAGE_TAG}
    entrypoint: ["/migrate"]
    environment: *api-env
    depends_on: { postgres: { condition: service_healthy } }
    restart: "no"

  migrate-analysis:
    image: ghcr.io/${GHCR_ORG}/alpham-analysis:${IMAGE_TAG}
    command: ["alembic", "upgrade", "head"]
    environment:
      DATABASE_URL_ANALYSIS: postgresql+psycopg://alpham_analysis:${ALPHAM_ANALYSIS_DB_PASSWORD}@postgres:5432/alpham
    depends_on: { postgres: { condition: service_healthy } }
    restart: "no"

  analysis:
    image: ghcr.io/${GHCR_ORG}/alpham-analysis:${IMAGE_TAG}
    restart: unless-stopped
    environment:
      DATABASE_URL_ANALYSIS: postgresql+psycopg://alpham_analysis:${ALPHAM_ANALYSIS_DB_PASSWORD}@postgres:5432/alpham
      API_GRPC_ADDR: api:50052
    depends_on:
      migrate-analysis: { condition: service_completed_successfully }
    healthcheck:
      test: ["CMD", "python", "-c", "import urllib.request;urllib.request.urlopen('http://localhost:8000/readyz')"]
      interval: 10s
      retries: 30

  api:
    image: ghcr.io/${GHCR_ORG}/alpham-api:${IMAGE_TAG}
    restart: unless-stopped
    environment: *api-env
    depends_on:
      migrate-api: { condition: service_completed_successfully }
      redis: { condition: service_healthy }
      analysis: { condition: service_healthy }

  web:
    image: ghcr.io/${GHCR_ORG}/alpham-web:${IMAGE_TAG}
    restart: unless-stopped
    depends_on: [api]
    networks: [default, edge]
    healthcheck: { test: ["CMD", "wget", "-qO-", "http://localhost/healthz"], interval: 10s, retries: 30 }

networks:
  edge: { external: true }

volumes:
  pgdata: {}
  redisdata: {}
```

> Image distroless của `api` không có shell nên không có healthcheck trong container; `deploy.sh` (Task 16) kiểm sức khỏe qua `web` → `/api/v1/me` trả 401.

`deploy/compose/docker-compose.edge.yml`:
```yaml
name: alpham-edge
services:
  edge:
    image: nginx:1.27-alpine
    restart: unless-stopped
    ports: ["80:80", "443:443"]
    environment:
      PROD_HOST: ${PROD_HOST}
      STAGING_HOST: ${STAGING_HOST}
    volumes:
      - ../nginx/edge.conf:/etc/nginx/templates/default.conf.template:ro
      - /srv/alpham/certs:/certs:ro
    networks: [edge]
networks:
  edge: { external: true }
```

- [ ] **Step 7: Dev full stack**

Thêm vào `deploy/compose/docker-compose.dev.yml` trong `services:` (giữ nguyên `postgres`, `redis`):
```yaml
  api:
    profiles: ["full"]
    build: { context: ../../backend/api }
    env_file: ../../.env
    environment:
      DATABASE_URL_API: postgres://alpham_api:alpham_api@postgres:5432/alpham?sslmode=disable
      REDIS_URL: redis://redis:6379/0
      ANALYSIS_GRPC_ADDR: analysis:50051
      ALLOWED_ORIGINS: http://localhost
    depends_on:
      postgres: { condition: service_healthy }
      redis: { condition: service_healthy }
  analysis:
    profiles: ["full"]
    build: { context: ../../backend/analysis }
    environment:
      DATABASE_URL_ANALYSIS: postgresql+psycopg://alpham_analysis:alpham_analysis@postgres:5432/alpham
      API_GRPC_ADDR: api:50052
    depends_on:
      postgres: { condition: service_healthy }
  web:
    profiles: ["full"]
    build: { context: ../.., dockerfile: frontend/Dockerfile }
    ports: ["80:80"]
    depends_on: [api]
```

Thêm vào root `Makefile`:
```makefile
dev: ; $(MAKE) up migrate && $(COMPOSE_DEV) --profile full up -d --build --wait
dev-down: ; $(COMPOSE_DEV) --profile full down
smoke-compose: ; ./scripts/smoke-compose.sh
```
và thêm `dev dev-down smoke-compose` vào `.PHONY`.

- [ ] **Step 8: Chạy smoke**

Run: `cp -n .env.example .env` (rồi điền `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` thật vào `.env` — **không commit**), sau đó `make dev && make smoke-compose`
Expected: `compose smoke OK`.

Run thêm: `docker compose -f deploy/compose/docker-compose.yml config -q` với env giả:
`GHCR_ORG=x IMAGE_TAG=t APP_ENV=staging POSTGRES_PASSWORD=p ALPHAM_API_DB_PASSWORD=p ALPHAM_ANALYSIS_DB_PASSWORD=p docker compose -f deploy/compose/docker-compose.yml config -q`
Expected: không lỗi (cảnh báo biến trống chấp nhận được).

- [ ] **Step 9: Commit**

```bash
git add backend/api/Dockerfile backend/api/cmd/migrate backend/api/Makefile backend/analysis/Dockerfile frontend/Dockerfile deploy scripts/smoke-compose.sh .dockerignore Makefile
git commit -m "build: dockerfiles, nginx web/edge, compose dev-full/staging/prod, compose smoke"
```

---

### Task 15: Seed users + admin CLI (mint-session cho dev và smoke test)

**Role:** Senior Golang Backend

**Files:**
- Create: `backend/api/seeds/seed.go`, `backend/api/cmd/admincli/main.go`, `backend/api/internal/service/seed.go`
- Test: `backend/api/internal/service/seed_test.go`
- Modify: root `Makefile` (thêm `dev-login`)

**Interfaces:**
- Consumes: `repository.Repo`, `db.UpsertUserByGoogleSubParams`, `auth.Store`, `config.Load`.
- Produces:
  - `service.SeedUsers(ctx, repo *repository.Repo, env string) (int, error)` — từ chối khi `env == "prod"`; tạo `dev-admin@alpham.local` (admin), `dev-user@alpham.local` (user), google_sub `seed:<email>`; idempotent
  - `service.MintSession(ctx, repo, store *auth.Store, email string, role db.UserRole) (sid string, err error)` — upsert user `cli:<email>`, tạo session; ghi audit `session.mint`
  - CLI: `admincli mint-session --email E [--role admin|user]` in ra sid; `admincli revoke-sessions --email E`

- [ ] **Step 1: Test (fail trước)**

`backend/api/internal/service/seed_test.go`:
```go
package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
	"github.com/alpham/api/internal/testutil"
	"github.com/redis/go-redis/v9"
)

func TestSeedUsersIdempotentAndBlockedInProd(t *testing.T) {
	repo := repository.New(testutil.NewPostgres(t))
	ctx := context.Background()
	if _, err := SeedUsers(ctx, repo, "prod"); err == nil {
		t.Fatal("seed must refuse prod")
	}
	for i := 0; i < 2; i++ {
		n, err := SeedUsers(ctx, repo, "dev")
		if err != nil || n != 2 {
			t.Fatalf("seed run %d: n=%d err=%v", i, n, err)
		}
	}
	page, _ := repo.ListUsersPage(ctx, "", 10)
	if len(page.Items) != 2 {
		t.Fatalf("want 2 users, got %d", len(page.Items))
	}
}

func TestMintSession(t *testing.T) {
	repo := repository.New(testutil.NewPostgres(t))
	mr := miniredis.RunT(t)
	store := auth.NewStore(redis.NewClient(&redis.Options{Addr: mr.Addr()}), 30*24*time.Hour, 90*24*time.Hour)
	ctx := context.Background()
	sid, err := MintSession(ctx, repo, store, "smoke@alpham.local", db.UserRoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := store.Get(ctx, sid)
	if err != nil || sess.Role != "admin" {
		t.Fatalf("%v %+v", err, sess)
	}
}
```

Run: `cd backend/api && go test ./internal/service/ -run 'Seed|Mint'` → FAIL.

- [ ] **Step 2: Cài đặt**

`backend/api/internal/service/seed.go`:
```go
package service

import (
	"context"
	"errors"

	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
)

func SeedUsers(ctx context.Context, repo *repository.Repo, env string) (int, error) {
	if env == "prod" {
		return 0, errors.New("refusing to seed in prod")
	}
	users := []struct {
		email, name string
		role        db.UserRole
	}{
		{"dev-admin@alpham.local", "Dev Admin", db.UserRoleAdmin},
		{"dev-user@alpham.local", "Dev User", db.UserRoleUser},
	}
	for _, u := range users {
		if _, err := repo.Q.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{
			GoogleSub: "seed:" + u.email, Email: u.email, Name: u.name, Role: u.role,
		}); err != nil {
			return 0, err
		}
	}
	return len(users), nil
}

func MintSession(ctx context.Context, repo *repository.Repo, store *auth.Store, email string, role db.UserRole) (string, error) {
	u, err := repo.Q.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{
		GoogleSub: "cli:" + email, Email: email, Name: email, Role: role,
	})
	if err != nil {
		return "", err
	}
	if u.Status == db.UserStatusDisabled {
		return "", ErrUserDisabled
	}
	sess, err := store.Create(ctx, UUIDString(u), string(u.Role), "cli", "admincli")
	if err != nil {
		return "", err
	}
	_ = Audit(ctx, repo, UUIDString(u), "session.mint", UUIDString(u), "cli", nil)
	return sess.ID, nil
}
```

> `UpsertUserByGoogleSub` (Task 4) giữ quyền admin đã cấp, nên `--role user` không hạ quyền một user đã là admin — đây là hành vi mong muốn.

`backend/api/seeds/seed.go`:
```go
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
	n, err := service.SeedUsers(context.Background(), repository.New(pool), cfg.Env)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("seeded %d users", n)
}
```

`backend/api/cmd/admincli/main.go`:
```go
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
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	ropt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		log.Fatal(err)
	}
	repo := repository.New(pool)
	store := auth.NewStore(redis.NewClient(ropt), cfg.SessionTTL, cfg.SessionMaxAge)
	switch os.Args[1] {
	case "mint-session":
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
```

> CLI chỉ chạy được khi có shell trên server (`docker compose exec api /admincli ...`) — không mở endpoint HTTP nào, nên không phải cửa hậu. Mọi lần mint đều ghi audit.

Thêm vào root `Makefile` (và `.PHONY`):
```makefile
# Đăng nhập dev không cần Google: in ra lệnh đặt cookie cho DevTools
dev-login: ; @cd backend/api && set -a && . ../../.env && set +a && \
	echo "document.cookie='alpham_sid='+'$$(go run ./cmd/admincli mint-session --email $${EMAIL:-dev-admin@alpham.local} --role admin)'+';path=/'"
```

- [ ] **Step 3: Chạy test**

Run: `cd backend/api && go test ./internal/service/... && go build ./...`
Expected: PASS.

Run: `make seed`
Expected: `seeded 2 users`.

- [ ] **Step 4: Commit**

```bash
git add backend/api Makefile
git commit -m "feat(api): idempotent dev seed and admincli mint/revoke sessions"
```

---
### Task 16: Jenkins CI/CD, deploy.sh, rollback.sh

**Role:** Senior Golang Backend (devops)

**Files:**
- Create: `deploy/jenkins/Jenkinsfile`, `deploy/scripts/deploy.sh`, `deploy/scripts/rollback.sh`, `deploy/scripts/backup.sh`, `deploy/scripts/test/fake-bin/{docker,curl,rclone}`, `deploy/scripts/test/test-deploy.sh`, `deploy/README.md`

**Interfaces:**
- Consumes: compose (Task 14), images ghcr, `scripts/contract-grpc.sh` (Task 11), Playwright smoke (Task 17).
- Produces:
  - `deploy.sh <env: staging|prod> <image_tag>` chạy trên VPS: login ghcr → pull → `up -d` (migrate chạy trước qua `depends_on`) → health check `https://<host>/api/v1/me` = 401 trong 120s → ghi `/srv/alpham/<env>/current_tag`, đẩy tag cũ sang `previous_tag`; health fail → tự gọi `rollback.sh`
  - `backup.sh <env>` → `pg_dump -Fc` qua `docker exec alpham-<env>-postgres-1` vào `$ALPHAM_ROOT/<env>/backups/alpham-<UTC timestamp>.dump`, giữ 14 bản mới nhất, nếu `R2_REMOTE` có giá trị thì `rclone copy` lên R2 (vd `r2:alpham-backups/<env>`). Cron hằng ngày cho prod; `deploy.sh prod` gọi trước khi pull — backup lỗi thì dừng deploy
  - `rollback.sh <env>` → deploy lại `previous_tag` (không chạy down-migration; migration phải tương thích ngược — quy tắc expand/contract)
  - Biến môi trường dùng được để test: `ALPHAM_ROOT` (mặc định `/srv/alpham`), `HEALTH_TIMEOUT` (mặc định 120)
  - Jenkins credentials (ID): `ghcr-token`, `vps-ssh`, `alpham-staging-env`, `alpham-prod-env` (secret file `.env` — chứa `GOOGLE_CLIENT_SECRET`, `INTEGRATIONS_MASTER_KEY`, mật khẩu DB)

- [ ] **Step 1: Test deploy/rollback với docker/curl giả (fail trước)**

`deploy/scripts/test/fake-bin/docker`:
```bash
#!/usr/bin/env bash
echo "docker $*" >> "$FAKE_LOG"
```

`deploy/scripts/test/fake-bin/curl`:
```bash
#!/usr/bin/env bash
# FAKE_HEALTH=ok → in 401; ngược lại in 502
echo "curl $*" >> "$FAKE_LOG"
if [[ "${FAKE_HEALTH:-ok}" == ok ]]; then echo 401; else echo 502; fi
```

`deploy/scripts/test/fake-bin/rclone`:
```bash
#!/usr/bin/env bash
echo "rclone $*" >> "$FAKE_LOG"
```

> `fake-bin/docker` ghi log mọi lệnh; với `exec ... pg_dump` nó không in gì ra stdout nên file dump rỗng — đủ để kiểm tra luồng và việc xoay vòng 14 bản.

`deploy/scripts/test/test-deploy.sh`:
```bash
#!/usr/bin/env bash
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
SCRIPTS=$(cd "$HERE/.." && pwd)
export PATH="$HERE/fake-bin:$PATH" HEALTH_TIMEOUT=2 HEALTH_INTERVAL=1
fail() { echo "FAIL: $*"; exit 1; }

setup() {
  export ALPHAM_ROOT=$(mktemp -d) FAKE_LOG=$(mktemp)
  mkdir -p "$ALPHAM_ROOT/staging" "$ALPHAM_ROOT/repo/deploy/compose"
  printf 'PUBLIC_HOST=staging.example\nGHCR_ORG=org\nGHCR_USER=u\nGHCR_TOKEN=t\n' > "$ALPHAM_ROOT/staging/.env"
}

# 1. deploy thành công ghi current/previous tag
setup
echo v1 > "$ALPHAM_ROOT/staging/current_tag"
"$SCRIPTS/deploy.sh" staging v2
[[ $(cat "$ALPHAM_ROOT/staging/current_tag") == v2 ]] || fail "current_tag"
[[ $(cat "$ALPHAM_ROOT/staging/previous_tag") == v1 ]] || fail "previous_tag"
grep -q "docker compose -p alpham-staging" "$FAKE_LOG" || fail "compose project"
grep -q "pull" "$FAKE_LOG" && grep -q "up -d" "$FAKE_LOG" || fail "pull/up"
grep -q "https://staging.example/api/v1/me" "$FAKE_LOG" || fail "health url"

# 2. health fail → rollback về v1 và exit != 0
setup
echo v1 > "$ALPHAM_ROOT/staging/current_tag"
if FAKE_HEALTH=bad "$SCRIPTS/deploy.sh" staging v2; then fail "should exit non-zero"; fi
[[ $(cat "$ALPHAM_ROOT/staging/current_tag") == v1 ]] || fail "rollback did not restore v1"
grep -q "IMAGE_TAG=v1" "$FAKE_LOG" || fail "rollback did not redeploy v1"

# 3. env không hợp lệ
setup
if "$SCRIPTS/deploy.sh" dev v1 2>/dev/null; then fail "env dev must be rejected"; fi

# 4. prod: backup chạy trước pull; backup giữ 14 bản
setup
mkdir -p "$ALPHAM_ROOT/prod/backups"
printf 'PUBLIC_HOST=prod.example\nGHCR_ORG=org\nGHCR_USER=u\nGHCR_TOKEN=t\nR2_REMOTE=r2:bk/prod\n' > "$ALPHAM_ROOT/prod/.env"
for i in $(seq -w 1 15); do touch "$ALPHAM_ROOT/prod/backups/alpham-20260101T0000${i}Z.dump"; done
"$SCRIPTS/deploy.sh" prod v3
first_dump=$(grep -n "pg_dump" "$FAKE_LOG" | head -1 | cut -d: -f1)
first_pull=$(grep -n " pull" "$FAKE_LOG" | head -1 | cut -d: -f1)
(( first_dump < first_pull )) || fail "backup must run before pull"
[[ $(ls "$ALPHAM_ROOT/prod/backups" | wc -l | tr -d ' ') == 14 ]] || fail "retention 14"
grep -q "rclone copy" "$FAKE_LOG" || fail "upload to R2"

echo "deploy tests OK"
```

Run: `chmod +x deploy/scripts/test/fake-bin/* deploy/scripts/test/test-deploy.sh && deploy/scripts/test/test-deploy.sh`
Expected: FAIL (`deploy.sh: No such file`).

- [ ] **Step 2: deploy.sh / rollback.sh**

`deploy/scripts/deploy.sh`:
```bash
#!/usr/bin/env bash
# deploy.sh <staging|prod> <image_tag>  — chạy trên VPS
set -euo pipefail
ENV=${1:?env}; TAG=${2:?image tag}
[[ "$ENV" == staging || "$ENV" == prod ]] || { echo "env must be staging|prod" >&2; exit 2; }
ROOT=${ALPHAM_ROOT:-/srv/alpham}
DIR="$ROOT/$ENV"; ENVFILE="$DIR/.env"
COMPOSE_FILE="$ROOT/repo/deploy/compose/docker-compose.yml"
TIMEOUT=${HEALTH_TIMEOUT:-120}; INTERVAL=${HEALTH_INTERVAL:-5}
HERE=$(cd "$(dirname "$0")" && pwd)

set -a; . "$ENVFILE"; set +a
compose() { IMAGE_TAG="$TAG" docker compose -p "alpham-$ENV" --env-file "$ENVFILE" -f "$COMPOSE_FILE" "$@"; }

echo "$GHCR_TOKEN" | docker login ghcr.io -u "$GHCR_USER" --password-stdin
echo "IMAGE_TAG=$TAG" >> "${FAKE_LOG:-/dev/null}"
if [[ "$ENV" == prod && "${ALPHAM_NO_ROLLBACK:-}" != 1 ]]; then
  "$HERE/backup.sh" prod   # set -e: backup lỗi → dừng deploy
fi
compose pull
compose up -d --remove-orphans

deadline=$((SECONDS + TIMEOUT))
until [[ "$(curl -s -o /dev/null -w '%{http_code}' "https://$PUBLIC_HOST/api/v1/me")" == 401 ]]; do
  if (( SECONDS >= deadline )); then
    echo "health check failed for $ENV@$TAG" >&2
    if [[ "${ALPHAM_NO_ROLLBACK:-}" != 1 && -f "$DIR/current_tag" ]]; then
      "$HERE/rollback.sh" "$ENV" || true
    fi
    exit 1
  fi
  sleep "$INTERVAL"
done

[[ -f "$DIR/current_tag" ]] && cp "$DIR/current_tag" "$DIR/previous_tag"
echo "$TAG" > "$DIR/current_tag"
echo "deployed $ENV@$TAG"
```

`deploy/scripts/backup.sh`:
```bash
#!/usr/bin/env bash
# backup.sh <staging|prod> — pg_dump, giữ 14 bản, đẩy R2 nếu có R2_REMOTE
set -euo pipefail
ENV=${1:?env}
ROOT=${ALPHAM_ROOT:-/srv/alpham}
DIR="$ROOT/$ENV/backups"; mkdir -p "$DIR"
set -a; . "$ROOT/$ENV/.env"; set +a
OUT="$DIR/alpham-$(date -u +%Y%m%dT%H%M%SZ).dump"
docker exec "alpham-$ENV-postgres-1" pg_dump -U postgres -d alpham -Fc > "$OUT"
ls -1t "$DIR"/alpham-*.dump | tail -n +15 | while read -r old; do rm -f "$old"; done
if [[ -n "${R2_REMOTE:-}" ]]; then
  rclone copy "$OUT" "$R2_REMOTE"
  rclone delete --min-age 15d "$R2_REMOTE"
fi
echo "backup $OUT"
```

`deploy/scripts/rollback.sh`:
```bash
#!/usr/bin/env bash
# rollback.sh <staging|prod> — deploy lại tag đang chạy ổn định gần nhất (current_tag chưa bị ghi đè khi deploy lỗi)
set -euo pipefail
ENV=${1:?env}
ROOT=${ALPHAM_ROOT:-/srv/alpham}
TAG=$(cat "$ROOT/$ENV/current_tag")
echo "rolling back $ENV to $TAG"
ALPHAM_NO_ROLLBACK=1 "$(cd "$(dirname "$0")" && pwd)/deploy.sh" "$ENV" "$TAG"
```

> Thiết kế: `current_tag` chỉ được ghi khi health check qua, nên lúc deploy lỗi nó vẫn trỏ bản tốt trước đó → rollback dùng chính `current_tag`. `previous_tag` dùng cho rollback thủ công sau khi một bản đã "tốt" nhưng phát hiện lỗi muộn: `deploy.sh <env> $(cat previous_tag)`.

Run: `chmod +x deploy/scripts/*.sh && deploy/scripts/test/test-deploy.sh && shellcheck deploy/scripts/*.sh scripts/*.sh`
Expected: `deploy tests OK`; shellcheck sạch.

- [ ] **Step 3: Jenkinsfile**

`deploy/jenkins/Jenkinsfile` (Multibranch Pipeline → Build Configuration → Script Path = `deploy/jenkins/Jenkinsfile`):
```groovy
pipeline {
  agent any
  options { timestamps(); disableConcurrentBuilds(); buildDiscarder(logRotator(numToKeepStr: '30')) }
  environment {
    GHCR_ORG = 'CHANGE_ME_GHCR_ORG'   // điền khi chốt org (câu hỏi mở spec #1)
    REGISTRY = "ghcr.io/${GHCR_ORG}"
    SHA_TAG = "${env.GIT_COMMIT.take(12)}"
    IMAGE_TAG = "${env.TAG_NAME ?: env.GIT_COMMIT.take(12)}"
  }
  stages {
    stage('Changes') {
      steps {
        script {
          def base = env.TAG_NAME ? 'HEAD~1' : (env.GIT_PREVIOUS_SUCCESSFUL_COMMIT ?: 'HEAD~1')
          def changed = sh(script: "git diff --name-only ${base} HEAD || true", returnStdout: true).trim()
          def all = env.TAG_NAME != null || changed.contains('deploy/jenkins/') || changed.contains('proto/') || changed.contains('deploy/')
          env.CH_API      = (all || changed.contains('backend/api/')).toString()
          env.CH_ANALYSIS = (all || changed.contains('backend/analysis/')).toString()
          env.CH_WEB      = (all || changed.contains('frontend/') || changed.contains('backend/api/api/')).toString()
          echo "api=${env.CH_API} analysis=${env.CH_ANALYSIS} web=${env.CH_WEB}"
        }
      }
    }
    stage('Contracts') {
      steps {
        sh 'cd proto && buf lint && buf breaking --against ".git#branch=main,subdir=proto"'
        sh 'make gen-check'
      }
    }
    stage('Test') {
      parallel {
        stage('api')      { when { environment name: 'CH_API', value: 'true' }      steps { sh 'make -C backend/api lint test' } }
        stage('analysis') { when { environment name: 'CH_ANALYSIS', value: 'true' } steps { sh 'make -C backend/analysis install lint test' } }
        stage('web')      { when { environment name: 'CH_WEB', value: 'true' }      steps { sh 'make -C frontend/app install lint test build' } }
        stage('deploy-scripts') { steps { sh 'deploy/scripts/test/test-deploy.sh && shellcheck deploy/scripts/*.sh scripts/*.sh' } }
      }
    }
    stage('gRPC contract') {
      when { anyOf { environment name: 'CH_API', value: 'true'; environment name: 'CH_ANALYSIS', value: 'true' } }
      steps { sh './scripts/contract-grpc.sh' }
    }
    stage('Build & scan') {
      when { not { buildingTag() } }
      steps {
        sh """
          docker build -t ${REGISTRY}/alpham-api:${IMAGE_TAG} backend/api
          docker build -t ${REGISTRY}/alpham-analysis:${IMAGE_TAG} backend/analysis
          docker build -t ${REGISTRY}/alpham-web:${IMAGE_TAG} -f frontend/Dockerfile .
        """
        script {
          for (img in ['alpham-api', 'alpham-analysis', 'alpham-web']) {
            sh "trivy image --exit-code 1 --severity HIGH,CRITICAL --ignore-unfixed ${REGISTRY}/${img}:${IMAGE_TAG}"
          }
        }
      }
    }
    stage('Push') {
      when { branch 'main' }
      steps {
        withCredentials([usernamePassword(credentialsId: 'ghcr-token', usernameVariable: 'U', passwordVariable: 'T')]) {
          sh 'echo "$T" | docker login ghcr.io -u "$U" --password-stdin'
          sh """
            for img in alpham-api alpham-analysis alpham-web; do
              docker tag ${REGISTRY}/\$img:${SHA_TAG} ${REGISTRY}/\$img:staging
              docker push ${REGISTRY}/\$img:${SHA_TAG}
              docker push ${REGISTRY}/\$img:staging
            done
          """
        }
      }
    }
    stage('Promote tag') {
      // Tag vX.Y.Z: không build lại — retag đúng image <sha> đã qua staging (spec #1 §9)
      when { buildingTag() }
      steps {
        withCredentials([usernamePassword(credentialsId: 'ghcr-token', usernameVariable: 'U', passwordVariable: 'T')]) {
          sh 'echo "$T" | docker login ghcr.io -u "$U" --password-stdin'
          sh """
            for img in alpham-api alpham-analysis alpham-web; do
              docker buildx imagetools create -t ${REGISTRY}/\$img:${TAG_NAME} -t ${REGISTRY}/\$img:prod ${REGISTRY}/\$img:${SHA_TAG}
            done
          """
        }
      }
    }
    stage('Deploy staging') {
      when { branch 'main' }
      steps { deployTo('staging') }
    }
    stage('Smoke staging') {
      when { branch 'main' }
      steps { smoke('staging') }
    }
    stage('Approve prod') {
      when { buildingTag() }
      steps { timeout(time: 24, unit: 'HOURS') { input message: "Deploy ${IMAGE_TAG} lên prod?", ok: 'Deploy' } }
    }
    stage('Deploy prod') {
      when { buildingTag() }
      steps { deployTo('prod') }
    }
    stage('Smoke prod') {
      when { buildingTag() }
      steps { smoke('prod') }
    }
  }
  post {
    failure { echo "Build lỗi: ${env.BUILD_URL}" }  // kênh thông báo: câu hỏi mở spec #1
  }
}

def deployTo(String envName) {
  sshagent(['vps-ssh']) {
    sh """
      ssh -o StrictHostKeyChecking=yes deploy@\$VPS_HOST '
        cd /srv/alpham/repo && git fetch --tags && git checkout -f ${env.GIT_COMMIT} &&
        deploy/scripts/deploy.sh ${envName} ${IMAGE_TAG}'
    """
  }
}

def smoke(String envName) {
  sshagent(['vps-ssh']) {
    script {
      def sid = sh(returnStdout: true, script: """
        ssh deploy@\$VPS_HOST 'docker exec alpham-${envName}-api-1 /admincli mint-session --email smoke@alpham.local --role admin'
      """).trim()
      try {
        withEnv(["SMOKE_SID=${sid}", "BASE_URL=https://${envName == 'prod' ? env.PROD_HOST : env.STAGING_HOST}"]) {
          sh 'cd e2e && pnpm install --frozen-lockfile && pnpm exec playwright install --with-deps chromium && pnpm test'
        }
      } finally {
        sh "ssh deploy@\$VPS_HOST 'docker exec alpham-${envName}-api-1 /admincli revoke-sessions --email smoke@alpham.local'"
      }
    }
  }
}
```

> `VPS_HOST`, `PROD_HOST`, `STAGING_HOST` là biến môi trường toàn cục của Jenkins (Manage Jenkins → System). File `.env` của từng môi trường được đặt sẵn tại `/srv/alpham/<env>/.env` trên VPS (chmod 600, chủ sở hữu `deploy`), lấy nội dung từ Jenkins credential `alpham-<env>-env` lúc bootstrap — xem `deploy/README.md`.

- [ ] **Step 4: deploy/README.md (runbook bootstrap VPS)**

`deploy/README.md`:
````markdown
# Triển khai AlphaM lên VPS

## Bootstrap một lần
1. Ubuntu 24.04, ≥16GB RAM, ≥4 vCPU. Cài Docker Engine + compose plugin, `shellcheck`.
2. `adduser deploy && usermod -aG docker deploy`; thêm public key của Jenkins (`vps-ssh`) vào `~deploy/.ssh/authorized_keys`.
3. ufw: chỉ mở 22 (IP Jenkins) và 80/443 cho dải IP Cloudflare:
   ```bash
   for ip in $(curl -s https://www.cloudflare.com/ips-v4) $(curl -s https://www.cloudflare.com/ips-v6); do ufw allow proto tcp from $ip to any port 80,443; done
   ufw allow from <JENKINS_IP> to any port 22 && ufw enable
   ```
4. `mkdir -p /srv/alpham/{staging,prod,certs} && git clone <repo> /srv/alpham/repo && chown -R deploy /srv/alpham`
5. Cloudflare: SSL mode **Full (strict)**; tạo Origin Certificate → lưu `/srv/alpham/certs/origin.pem`, `origin.key` (chmod 600).
6. Mỗi môi trường: tạo `/srv/alpham/<env>/.env` (chmod 600) với các biến: `APP_ENV, PUBLIC_HOST, PUBLIC_BASE_URL, ALLOWED_ORIGINS, GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET, GOOGLE_REDIRECT_URL, ADMIN_EMAILS, INTEGRATIONS_MASTER_KEY, POSTGRES_PASSWORD, ALPHAM_API_DB_PASSWORD, ALPHAM_ANALYSIS_DB_PASSWORD, GHCR_ORG, GHCR_USER, GHCR_TOKEN`. `INTEGRATIONS_MASTER_KEY`: `openssl rand -base64 32`. **Không commit file này; giữ bản gốc trong Jenkins Credentials.**
7. `docker network create edge` rồi `PROD_HOST=... STAGING_HOST=... docker compose -f deploy/compose/docker-compose.edge.yml up -d`.
8. Backup: cài `rclone`, cấu hình remote `r2` (Cloudflare R2, access key riêng chỉ ghi bucket `alpham-backups`), thêm `R2_REMOTE=r2:alpham-backups/prod` vào `/srv/alpham/prod/.env`, và crontab của `deploy`: `15 2 * * * /srv/alpham/repo/deploy/scripts/backup.sh prod >> /srv/alpham/prod/backup.log 2>&1`. Khôi phục: `docker exec -i alpham-prod-postgres-1 pg_restore -U postgres -d alpham --clean < file.dump`.
9. Cloudflare Cache Rules: cache `/app/assets/*` (Edge TTL 1 năm); bypass cache `/api/*`.
10. Google Cloud Console → OAuth client: thêm redirect URI `https://<host>/api/v1/auth/google/callback` cho từng môi trường.

## Thường ngày
- Push `main` → staging tự deploy + smoke.
- Tag `vX.Y.Z` → chờ duyệt → prod.
- Rollback thủ công: `deploy/scripts/deploy.sh prod $(cat /srv/alpham/prod/previous_tag)`.
- Migration phải tương thích ngược (expand → deploy → contract ở bản sau) vì rollback không chạy down-migration.
````

- [ ] **Step 5: Kiểm tra cú pháp Jenkinsfile**

Run (nếu có Jenkins): `curl -s -X POST -u "$JENKINS_USER:$JENKINS_TOKEN" -F "jenkinsfile=<deploy/jenkins/Jenkinsfile" "$JENKINS_URL/pipeline-model-converter/validate"`
Expected: `Jenkinsfile successfully validated.` Nếu chưa có Jenkins, bỏ qua bước này và ghi chú trong PR.

- [ ] **Step 6: Commit**

```bash
git add deploy/jenkins deploy/scripts deploy/README.md
git commit -m "ci: jenkins pipeline with changesets, contracts, trivy, staging/prod deploy with health-check rollback"
```

---

### Task 17: Playwright smoke (staging/prod và local)

**Role:** Senior Frontend

**Files:**
- Create: `e2e/package.json`, `e2e/playwright.config.ts`, `e2e/tests/smoke.spec.ts`, `e2e/tsconfig.json`
- Modify: root `Makefile` (thêm `e2e-local`)

**Interfaces:**
- Consumes: `BASE_URL`, `SMOKE_SID` (cookie từ `admincli mint-session`, Task 15); trang và route Task 12–13; endpoint Task 9, 11.
- Produces: `pnpm test` trong `e2e/` — 5 kiểm tra smoke.

- [ ] **Step 1: Scaffold**

`e2e/package.json`:
```json
{
  "name": "alpham-e2e",
  "private": true,
  "type": "module",
  "scripts": { "test": "playwright test" },
  "devDependencies": { "@playwright/test": "^1.49.0", "typescript": "^5.6.0" }
}
```

`e2e/tsconfig.json`:
```json
{ "compilerOptions": { "target": "ES2022", "module": "ESNext", "moduleResolution": "Bundler", "strict": true, "types": ["node"] } }
```

`e2e/playwright.config.ts`:
```ts
import { defineConfig } from "@playwright/test";

const baseURL = process.env.BASE_URL ?? "http://localhost";

export default defineConfig({
  testDir: "tests",
  timeout: 30_000,
  retries: process.env.CI ? 1 : 0,
  reporter: [["list"], ["html", { open: "never" }]],
  use: {
    baseURL,
    trace: "retain-on-failure",
    storageState: process.env.SMOKE_SID
      ? {
          cookies: [{
            name: "alpham_sid", value: process.env.SMOKE_SID, domain: new URL(baseURL).hostname, path: "/",
            httpOnly: true, secure: baseURL.startsWith("https"), sameSite: "Lax", expires: -1,
          }],
          origins: [],
        }
      : undefined,
  },
  projects: [{ name: "chromium", use: { browserName: "chromium" } }],
});
```

Run: `cd e2e && pnpm install && pnpm exec playwright install chromium`

- [ ] **Step 2: Viết smoke test**

`e2e/tests/smoke.spec.ts`:
```ts
import { expect, test } from "@playwright/test";

test("landing có nút đăng nhập", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("link", { name: "Đăng nhập" })).toHaveAttribute("href", "/app/login");
});

test("API chưa đăng nhập trả 401 problem+json", async ({ playwright, baseURL }) => {
  const anon = await playwright.request.newContext({ baseURL });
  const res = await anon.get("/api/v1/me");
  expect(res.status()).toBe(401);
  expect(res.headers()["content-type"]).toContain("application/problem+json");
  expect((await res.json()).code).toBe("unauthenticated");
});

test("đăng nhập Google chuyển hướng kèm PKCE", async ({ playwright, baseURL }) => {
  const anon = await playwright.request.newContext({ baseURL, maxRedirects: 0 });
  const res = await anon.get("/api/v1/auth/google/login");
  expect(res.status()).toBe(302);
  const loc = res.headers()["location"];
  expect(loc).toMatch(/^https:\/\/accounts\.google\.com\//);
  expect(loc).toContain("code_challenge_method=S256");
});

test.describe("đã đăng nhập (admin smoke)", () => {
  test.skip(!process.env.SMOKE_SID, "cần SMOKE_SID từ admincli mint-session");

  test("trang người dùng hiển thị danh sách", async ({ page }) => {
    await page.goto("/app/admin/users");
    await expect(page.getByRole("heading", { name: "Người dùng" })).toBeVisible();
    await expect(page.getByText("smoke@alpham.local")).toBeVisible();
  });

  test("SSE demo stream qua api → gRPC → analysis", async ({ page }) => {
    await page.goto("/app/system/sse-demo");
    await page.getByRole("button", { name: "Chạy" }).click();
    await expect(page.getByTestId("sse-output")).toContainText("kết nối gRPC hoạt động", { timeout: 15_000 });
  });
});
```

- [ ] **Step 3: Chạy local trên full stack dev**

Thêm vào root `Makefile` (và `.PHONY`):
```makefile
e2e-local: ; cd e2e && SMOKE_SID=$$(cd ../backend/api && set -a && . ../../.env && set +a && \
	go run ./cmd/admincli mint-session --email smoke@alpham.local --role admin) BASE_URL=http://localhost pnpm test
```

Run: `make dev && make e2e-local`
Expected: 5 passed.

- [ ] **Step 4: Commit**

```bash
git add e2e Makefile
git commit -m "test(e2e): playwright smoke for landing, auth redirect, admin users and SSE demo"
```

---

## Hoàn tất sub-project #1 khi

- [ ] `make check-dev`, `make test`, `make lint`, `make gen-check` đều xanh trên máy dev sạch.
- [ ] `./scripts/contract-grpc.sh` → `grpc contract OK`.
- [ ] `make dev && make smoke-compose && make e2e-local` xanh.
- [ ] Đăng nhập Google thật ở `http://localhost` với email trong `ADMIN_EMAILS` → vào được `/app/admin/users`, khóa/mở user, xem nhật ký.
- [ ] Jenkins: push `main` deploy staging + smoke xanh; tag `v0.1.0` → duyệt → prod; thử health fail (đặt image tag sai) thấy tự rollback.
- [ ] Không có secret nào trong git: `git log -p | grep -E 'GOCSPX-|INTEGRATIONS_MASTER_KEY=.+'` không ra kết quả.
