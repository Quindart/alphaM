# AlphaM — Dự án con #1: Nền tảng (Foundation) — Design Spec

- **Ngày:** 2026-12-15
- **Trạng thái:** Đã duyệt thiết kế, chờ review spec
- **Phạm vi:** Khung toàn repo, auth, phân quyền, hợp đồng API, gRPC, hạ tầng, CI/CD
- **Không thuộc phạm vi:** design system (#2), dữ liệu thị trường (#3), quant engine (#4), AI/RAG (#5), workspace (#6)

## 0. Bối cảnh

AlphaM là nền tảng phân tích chứng khoán Việt Nam theo hướng lướt sóng, được chia thành 6 dự án con:

| # | Dự án con | Phụ thuộc |
|---|---|---|
| 1 | Nền tảng (spec này) | — |
| 2 | Design system | 1 |
| 3 | Dữ liệu thị trường | 1, 2 |
| 4 | Quant engine | 3 |
| 5 | AI service (LangChain + RAG) | 1, 3, 4 |
| 6 | Workspace | 1–5 |

Code được xây bởi 5 vai trò (subagent): Senior Python Finance, Senior Golang Backend Finance, Senior Frontend, Senior UI/UX, Senior Quant Trader. Ở #1, vai trò chính là Go Backend, Python Finance (khung service) và Frontend.

## 1. Quyết định đã chốt

| Chủ đề | Quyết định |
|---|---|
| Triển khai | Một VPS, docker-compose |
| Môi trường | dev (local), staging, prod — staging & prod cùng VPS |
| HTTP API | Spec-first OpenAPI 3.x; `oapi-codegen` (Go), `orval` (FE) |
| Auth | Google OAuth2 Authorization Code + PKCE, session cookie server-side trong Redis |
| Session TTL | 30 ngày trượt, tối đa tuyệt đối 90 ngày |
| Giao tiếp service | gRPC 2 chiều; chatbot server-streaming gRPC → SSE |
| Database | 1 Postgres (pgvector), schema `core` (Go) và `analysis` (Python) |
| Frontend | Vite SPA (`frontend/app`) + Astro landing (`frontend/landing`) |
| Điều phối repo | Makefile gốc + Makefile từng service |
| Registry | ghcr.io |
| Phiên bản | Go 1.23, Python 3.12, Node 22 + pnpm, Postgres 16, Redis 7 |

## 2. Cấu trúc repo

```
alphaM/
├── Makefile
├── proto/alpham/v1/{common,analysis,marketdata}.proto   (+ buf.yaml, buf.gen.yaml)
├── docs/{superpowers/specs, grpc}/
├── deploy/
│   ├── compose/docker-compose.{dev,staging,prod}.yml
│   ├── nginx/
│   └── jenkins/{Jenkinsfile, deploy.sh, rollback.sh}
├── .env.example
├── frontend/
│   ├── app/src/
│   │   ├── app/                 # router, providers, layout
│   │   ├── features/<feature>/{components,hooks,store,schemas,api}/
│   │   ├── shared/{ui,lib,hooks}/
│   │   └── api/generated/       # orval — không sửa tay
│   └── landing/                 # Astro
└── backend/
    ├── api/                     # Go + Gin
    │   ├── api/openapi.yml      # bundle từ api/paths/, api/schemas/
    │   ├── cmd/server/main.go
    │   ├── internal/{config,handler,service,repository,middleware,auth,grpc/{server,client,gen}}/
    │   ├── pkg/{logger,errors}/
    │   ├── migrations/          # golang-migrate (core)
    │   └── seeds/
    └── analysis/                # Python + Flask, MVC
        ├── app/
        │   ├── models/          # SQLAlchemy (analysis)
        │   ├── views/           # pydantic response/serializer
        │   ├── controllers/     # Flask routes nội bộ + gRPC servicers
        │   ├── services/        # nghiệp vụ, LangChain/RAG (#5)
        │   └── grpc/{gen,client}/
        ├── migrations/          # alembic (analysis)
        └── tests/
```

Hợp đồng giữa các service:
- **`backend/api/api/openapi.yml`** — API public, FE → Go.
- **`proto/`** — API nội bộ, Go ↔ Python. Analysis không có OpenAPI; tài liệu sinh bằng `protoc-gen-doc` vào `docs/grpc/`.
- Python chỉ mở HTTP nội bộ: `/healthz`, `/readyz`, `/metrics`.

## 3. Auth và phân quyền

### 3.1 Luồng đăng nhập
1. FE điều hướng tới `GET /api/v1/auth/google/login`.
2. Go tạo `state` + PKCE verifier, lưu `oauth:state:<state>` (TTL 10 phút), redirect 302 sang Google.
3. Google gọi `GET /api/v1/auth/google/callback?code&state`.
4. Go xác thực state (xóa key ngay khi dùng), đổi code lấy token, xác minh `id_token` (chữ ký, `aud`, `iss`, `email_verified`), upsert `users` theo `google_sub`, tạo session, set cookie, redirect `/app`.
5. FE gọi `GET /api/v1/me`, lưu user + role vào zustand.

Cookie: `alpham_sid=<32 byte ngẫu nhiên, base64url>; HttpOnly; Secure; SameSite=Lax; Path=/`.

Redirect URI cần đăng ký trên Google Console:
- dev: `http://localhost/api/v1/auth/google/callback`
- staging/prod: `https://<domain>/api/v1/auth/google/callback`

### 3.2 Redis
| Key | Giá trị | TTL |
|---|---|---|
| `oauth:state:<state>` | `{verifier, redirect_to}` | 10 phút |
| `session:<sid>` | `{user_id, role, created_at, ip, ua}` | 30 ngày, gia hạn trượt; từ chối nếu `now - created_at > 90 ngày` |
| `user_sessions:<user_id>` | set các sid | đồng bộ với session dài nhất |

Không lưu token Google. Đăng xuất: xóa `session:<sid>`, gỡ khỏi set, gửi cookie hết hạn. "Đăng xuất mọi thiết bị" và khóa user: xóa mọi sid trong set.

### 3.3 Postgres (`core`)
- `users(id uuid pk, google_sub text unique, email text unique, name, avatar_url, role enum('admin','user'), status enum('active','disabled'), created_at, last_login_at)`
- `audit_logs(id, actor_id, action, target_id, metadata jsonb, ip, created_at)` — login, logout, đổi role, khóa user.

### 3.4 Middleware Gin (theo thứ tự)
`RequestID` → `Logger` → `Recover` → `OriginCheck` (method ghi) → `Session` (tùy chọn) → `RequireAuth` → `RequireRole("admin")` (cho `/api/v1/admin/*`).

### 3.5 Quy tắc
- CSRF: `SameSite=Lax` + `Origin` phải nằm trong allowlist cho POST/PUT/PATCH/DELETE.
- User `disabled` → 403 và xóa toàn bộ session.
- `ADMIN_EMAILS` (env, phân tách bởi dấu phẩy) → tự gán `admin` khi đăng nhập.
- Quyền #1: `user` — hồ sơ của mình; `admin` — thêm danh sách user, đổi role, khóa/mở user, xem audit log.

### 3.6 Endpoint #1
| Method | Path | Quyền |
|---|---|---|
| GET | `/api/v1/auth/google/login` | public |
| GET | `/api/v1/auth/google/callback` | public |
| POST | `/api/v1/auth/logout` | user |
| POST | `/api/v1/auth/logout-all` | user |
| GET | `/api/v1/me` | user |
| GET | `/api/v1/admin/users` | admin |
| PATCH | `/api/v1/admin/users/{id}` (role, status) | admin |
| GET | `/api/v1/admin/audit-logs` | admin |
| GET | `/api/v1/system/ping-analysis` | admin — kiểm tra gRPC Go → Python |
| GET | `/api/v1/chat/demo/stream` | user — SSE demo stream từ Python |
| GET | `/healthz`, `/readyz` | nội bộ |

## 4. gRPC

- Python mở `AnalysisService` tại `analysis:50051`; Go mở `MarketDataService` tại `api:50052`. Chỉ trong mạng `internal`.
- #1 chỉ định nghĩa:
  - `common.proto`: `PingRequest/PingResponse`, kiểu lỗi chung.
  - `AnalysisService.Ping`, `AnalysisService.StreamDemo (server-streaming)`.
  - `MarketDataService.Ping`.
- Metadata Go → Python: `x-user-id`, `x-user-role`, `x-request-id`.
- Mỗi lời gọi có deadline (mặc định 5s, stream 120s), retry tối đa 2 lần chỉ cho RPC idempotent và mã `UNAVAILABLE`. Gọi ngược trong khi đang xử lý được phép (ví dụ #5: Go gọi `ChatStream`, tool của Python gọi lại Go để đọc dữ liệu), với điều kiện: gọi ngược chỉ là RPC **đọc, không giữ khóa**; mỗi phía có server pool và client pool riêng; deadline của lời gọi ngược nhỏ hơn deadline còn lại của lời gọi gốc. Như vậy không thể tạo deadlock vòng.
- `buf lint` + `buf breaking` (so với `main`) trong CI.

## 5. Hợp đồng HTTP và sinh code

`make gen` chạy:

| Nguồn | Công cụ | Đích |
|---|---|---|
| `backend/api/api/{paths,schemas}/` | `redocly bundle` | `backend/api/api/openapi.yml` |
| `openapi.yml` | `oapi-codegen` (gin-server, types, strict) | `backend/api/internal/handler/gen/` |
| `openapi.yml` | `orval` (react-query + zod) | `frontend/app/src/api/generated/` |
| `proto/` | `buf generate` | Go, Python, `docs/grpc/` |
| `backend/api/internal/repository/queries/*.sql` | `sqlc` | `backend/api/internal/repository/db/` |

Quy ước OpenAPI:
- Prefix `/api/v1`; `operationId` dạng camelCase → tên hàm Go và hook FE.
- Lỗi: RFC 7807 `application/problem+json` với `{type, title, status, detail, code, request_id}`.
- Phân trang cursor: `?cursor=&limit=` → `{items, next_cursor}`.
- SSE: khai báo `text/event-stream` trong spec; FE dùng client SSE viết tay.

Code sinh ra được commit; CI chạy `make gen && git diff --exit-code`.

## 6. Frontend

- Vite + React + TypeScript, TanStack Router, TanStack Query v5, zustand, zod, react-hook-form, tailwindcss, shadcn-ui, framer-motion, react-spring, lucide-react.
- Kiến trúc feature-based: `features/<feature>` không import nội bộ của feature khác; dùng chung qua `shared/`.
- **Phân chia state:** TanStack Query = dữ liệu server; zustand = state thuần client. Không chép dữ liệu server vào zustand.
- **QueryClient mặc định:** `staleTime` 30s; `retry` 2 cho lỗi mạng/5xx, không retry 4xx; feature ghi đè khi cần.
- **401 toàn cục:** `onError` của `QueryCache`/`MutationCache` → xóa cache, reset auth store, chuyển tới trang đăng nhập.
- **Router:** loader dùng `queryClient.ensureQueryData`; route `/app/admin/*` chặn nếu không phải admin.
- **Form:** `react-hook-form` + `zodResolver` với schema zod do orval sinh.
- **Zod runtime validation** response chỉ bật ở dev/staging.
- **Realtime (#3) / chat stream (#5):** đẩy vào cache bằng `setQueryData` hoặc vào zustand (bản nháp stream), invalidate khi kết thúc.
- Devtools TanStack Query chỉ ở dev.
- Màn hình #1: trang đăng nhập, layout app trống, trang hồ sơ, trang admin users, trang audit log, trang demo SSE. Giao diện chi tiết thuộc #2.

## 7. Hạ tầng

### 7.1 Container
| Service | Image | Cổng | Mạng |
|---|---|---|---|
| nginx | nginx:alpine (dùng chung staging/prod) | 80, 443 | edge |
| api | ghcr.io/<org>/alpham-api | 8080, 50052 | edge, internal |
| analysis | ghcr.io/<org>/alpham-analysis | 50051, 8000 | internal |
| analysis-worker | cùng image analysis, lệnh worker (APScheduler, thêm ở #3) | — | internal |
| embedder | bge-m3 + bge-reranker-v2-m3 trên CPU, HTTP nội bộ `/embed`, `/rerank` (thêm ở #5, ~2–3GB RAM) | 8100 | internal |
| postgres | pgvector/pgvector:pg16 | 5432 | internal |
| redis | redis:7-alpine (AOF) | 6379 | internal |
| migrate | job một lần: golang-migrate → alembic | — | internal |

- Staging/prod: compose project `alpham-staging` / `alpham-prod`, volume và DB riêng.
- Mọi container có `healthcheck`, `restart: unless-stopped`, `mem_limit`.
- **Dung lượng VPS:** staging + prod mỗi bên có Postgres, Redis, api, analysis, analysis-worker, embedder (~2–3GB). Khuyến nghị **≥ 16GB RAM, ≥ 4 vCPU**. Nếu VPS 8GB: staging dùng chung `embedder` của prod (chỉ đọc, mô hình không chứa dữ liệu) hoặc tắt rerank ở staging.
- Postgres dùng 2 user DB: `alpham_api` (ghi `core`, không truy cập `analysis`) và `alpham_analysis` (ghi `analysis`, không truy cập `core`).

### 7.2 NGINX
- `/` → landing; `/app/*` → SPA (`try_files $uri /app/index.html`); `/api/*` → `api:8080`.
- SSE: `proxy_buffering off`, `proxy_read_timeout 300s`.
- `limit_req` cho `/api/v1/auth/*` và chat.
- `set_real_ip_from` dải Cloudflare + `real_ip_header CF-Connecting-IP`.
- Staging: thêm basic auth.

### 7.3 Cloudflare
- DNS proxied; SSL Full (strict) với Cloudflare Origin Certificate.
- ufw: 80/443 chỉ cho dải IP Cloudflare; 22 cho SSH.
- Cache asset có hash `/app/assets/*`; bỏ qua cache `/api/*`.

### 7.4 Migrate và seed
- `make migrate`: core rồi analysis. Deploy chạy migrate trước khi `up` api/analysis; lỗi → dừng deploy.
- Prod không tự chạy migration `down`.
- `make seed` (dev/staging, idempotent): admin mẫu, user mẫu, ~50 mã HOSE/HNX/UPCoM giả lập, OHLCV giả 1 năm. (Bảng mã và giá tạm cho #1; schema chính thức do #3 quyết định.)
- `make db-reset` (chỉ dev).
- Backup prod: `pg_dump` hằng ngày, giữ 14 bản, đẩy lên Cloudflare R2.

### 7.5 Dev local
`make dev`: postgres, redis, api (`air`), analysis (Flask debug + gRPC reload), Vite dev server proxy `/api` → Go.

## 8. Secret

- Chỉ nằm trong `.env` (gitignore) và Jenkins Credentials. Repo chỉ có `.env.example` để trống.
- Biến: `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GOOGLE_REDIRECT_URL`, `ADMIN_EMAILS`, `SESSION_SECRET`, `DATABASE_URL_API`, `DATABASE_URL_ANALYSIS`, `REDIS_URL`, `ALLOWED_ORIGINS`, `INTEGRATIONS_MASTER_KEY` (32 byte, mã hóa key bên thứ 3 — dùng ở #3). Key LLM và nhà cung cấp dữ liệu do admin nhập qua trang Integrations (#2/#3), không nằm trong `.env`.
- Google client secret đã xuất hiện trong lịch sử chat — phải tạo secret mới trước khi lên production.

## 9. CI/CD (Jenkins)

Multibranch pipeline, `deploy/jenkins/Jenkinsfile`.

**PR / mọi nhánh**
1. Checkout, xác định service thay đổi theo đường dẫn (`proto/` hoặc `openapi` đổi → chạy cả ba).
2. Contract: `buf lint`, `buf breaking`, `redocly lint`, `make gen && git diff --exit-code`.
3. Song song:
   - Go: `golangci-lint`, `go test -race` (testcontainers Postgres/Redis).
   - Python: `ruff`, `mypy`, `pytest` (testcontainers).
   - FE: `eslint`, `tsc`, `vitest`, `vite build`.
4. Build image, `trivy` (HIGH/CRITICAL → fail).

**main**
1. Toàn bộ bước PR.
2. Push `ghcr.io/…:<sha>` + `:staging`.
3. Deploy staging qua SSH: `deploy.sh staging <sha>` (pull → migrate → up -d → health check).
4. Playwright smoke trên staging.

**tag `v*`**
1. Retag image đã qua staging: `<sha>` → `:vX.Y.Z` + `:prod` (không build lại).
2. Duyệt thủ công.
3. Deploy prod: backup DB → pull → migrate → up -d → health check.
4. Health check fail → `rollback.sh` về image prod trước; backup giữ để khôi phục thủ công.

Thông báo: kênh (Slack/Telegram) — chưa chốt, mặc định tắt.

## 10. Kiểm thử

| Tầng | Go | Python | Frontend |
|---|---|---|---|
| Unit | service/ với mock repository | services/, controllers/ | store, hook, component (Testing Library) |
| Integration | repository + Postgres thật; auth + Redis thật; Google giả bằng `httptest` | alembic + pgvector | — |
| Contract | gRPC Go ↔ Python trong một job CI | | MSW mock theo schema orval |
| E2E | | | Playwright smoke trên staging |

## 11. Tiêu chí hoàn thành

1. `make dev` dựng được toàn bộ stack local.
2. Đăng nhập Google tạo session trong Redis; cookie đúng thuộc tính; TTL 30 ngày trượt, chặn sau 90 ngày.
3. `GET /me` trả đúng user và role; email trong `ADMIN_EMAILS` thành admin.
4. Admin xem danh sách user, đổi role, khóa user (session bị xóa ngay), xem audit log.
5. `Ping` gRPC chạy được cả hai chiều.
6. Demo stream: Python → gRPC stream → Go → SSE → FE hiển thị từng token.
7. `make gen` sinh đủ code; CI fail nếu code sinh lệch spec.
8. Merge `main` tự deploy staging; tag `v*` deploy prod sau khi duyệt; health check fail thì rollback.

## 12. Câu hỏi còn mở

- Domain thật (spec dùng `alpham.vn` làm ví dụ).
- Kênh thông báo CI/CD.
- Org/namespace trên ghcr.io.
- Cấu hình VPS (RAM/CPU) — xem 7.1.
