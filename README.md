<div align="center">

<img src="logo.png" alt="AlphaM" width="160" />

# AlphaM

**Nền tảng phân tích chứng khoán Việt Nam theo hướng lướt sóng**

Dữ liệu thị trường · Quant engine · Trợ lý AI (LangChain + RAG) · Workspace giao dịch

![Status](https://img.shields.io/badge/status-design%20phase-orange)
![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white)
![Python](https://img.shields.io/badge/Python-3.12-3776AB?logo=python&logoColor=white)
![Node](https://img.shields.io/badge/Node-22-339933?logo=node.js&logoColor=white)
![Postgres](https://img.shields.io/badge/Postgres-16%20%2B%20pgvector-4169E1?logo=postgresql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white)

</div>

---

> [!IMPORTANT]
> **Dự án đang ở giai đoạn thiết kế.** Repo hiện mới có tài liệu đặc tả, chưa có mã nguồn.
> Các lệnh, thư mục và service mô tả bên dưới là **kế hoạch đã chốt** trong
> [spec Nền tảng](docs/superpowers/specs/2026-12-15-alpham-01-foundation-design.md), chưa chạy được.

## Mục lục

- [Giới thiệu](#giới-thiệu)
- [Lộ trình](#lộ-trình)
- [Kiến trúc](#kiến-trúc)
- [Công nghệ](#công-nghệ)
- [Cấu trúc repo](#cấu-trúc-repo)
- [Bắt đầu](#bắt-đầu)
- [Lệnh Make](#lệnh-make)
- [Hợp đồng API và sinh code](#hợp-đồng-api-và-sinh-code)
- [Xác thực và phân quyền](#xác-thực-và-phân-quyền)
- [Triển khai và CI/CD](#triển-khai-và-cicd)
- [Kiểm thử](#kiểm-thử)
- [Đóng góp](#đóng-góp)
- [Tài liệu](#tài-liệu)

## Giới thiệu

AlphaM giúp nhà đầu tư lướt sóng trên thị trường chứng khoán Việt Nam (HOSE, HNX, UPCoM)
theo dõi bảng giá, chạy phân tích định lượng và hỏi đáp với trợ lý AI trong cùng một workspace.

## Lộ trình

Dự án chia thành 6 dự án con. Toàn bộ 6 bản thiết kế được hoàn tất trước khi bắt đầu viết code.

| # | Dự án con | Nội dung chính | Phụ thuộc | Trạng thái |
|---|---|---|---|---|
| 1 | **Nền tảng** | Khung repo, auth, phân quyền, hợp đồng API, gRPC, hạ tầng, CI/CD | — | ✅ [Spec](docs/superpowers/specs/2026-12-15-alpham-01-foundation-design.md) |
| 2 | **Design system** | Màu, typography, component, Storybook | 1 | 🟡 Đang thiết kế |
| 3 | **Dữ liệu thị trường** | Bảng giá, OHLCV, realtime | 1, 2 | ⚪ Chưa bắt đầu |
| 4 | **Quant engine** | Chỉ báo, chiến lược, backtest | 3 | ⚪ Chưa bắt đầu |
| 5 | **AI service** | Chatbot LangChain + RAG | 1, 3, 4 | ⚪ Chưa bắt đầu |
| 6 | **Workspace** | Không gian làm việc tích hợp | 1–5 | ⚪ Chưa bắt đầu |

## Kiến trúc

```mermaid
flowchart LR
    U[Trình duyệt] -->|HTTPS| CF[Cloudflare]
    CF --> NG[NGINX]
    NG -->|/| LD[Landing<br/>Astro]
    NG -->|/app/*| SPA[App<br/>Vite + React]
    NG -->|/api/*| API[backend/api<br/>Go + Gin]
    API <-->|gRPC| AN[backend/analysis<br/>Python + Flask]
    API --> PG[(Postgres 16<br/>pgvector)]
    API --> RD[(Redis 7<br/>session)]
    AN --> PG
```

- **Frontend → Go:** HTTP REST theo OpenAPI 3.x, chat stream qua SSE.
- **Go ↔ Python:** gRPC hai chiều trong mạng nội bộ (`AnalysisService` tại `analysis:50051`, `MarketDataService` tại `api:50052`).
- **Database:** một Postgres, tách schema `core` (Go) và `analysis` (Python), mỗi service một DB user riêng.

## Công nghệ

| Tầng | Công nghệ |
|---|---|
| Frontend app | Vite, React, TypeScript, TanStack Router, TanStack Query v5, zustand, zod, react-hook-form, Tailwind CSS, shadcn/ui, framer-motion, lucide-react |
| Landing | Astro |
| Backend API | Go 1.23, Gin, oapi-codegen, sqlc, golang-migrate |
| Analysis | Python 3.12, Flask, SQLAlchemy, Alembic, pydantic, LangChain |
| Giao tiếp | gRPC + buf, OpenAPI 3.x + redocly, SSE |
| Dữ liệu | Postgres 16 + pgvector, Redis 7 |
| Hạ tầng | Docker Compose, NGINX, Cloudflare, Jenkins, ghcr.io |

## Cấu trúc repo

```text
alphaM/
├── Makefile                    # điều phối toàn repo
├── proto/alpham/v1/            # hợp đồng gRPC (Go ↔ Python)
├── docs/
│   ├── superpowers/specs/      # đặc tả thiết kế
│   └── grpc/                   # tài liệu gRPC sinh tự động
├── deploy/
│   ├── compose/                # docker-compose.{dev,staging,prod}.yml
│   ├── nginx/
│   └── jenkins/                # Jenkinsfile, deploy.sh, rollback.sh
├── frontend/
│   ├── app/                    # Vite SPA (feature-based)
│   └── landing/                # Astro
└── backend/
    ├── api/                    # Go + Gin
    └── analysis/               # Python + Flask (MVC)
```

## Bắt đầu

> Phần này áp dụng khi dự án con #1 được triển khai xong.

### Yêu cầu

- Docker và Docker Compose
- Go 1.23, Python 3.12, Node 22 + pnpm
- `make`
- Google OAuth Client (redirect URI dev: `http://localhost/api/v1/auth/google/callback`)

### Chạy local

```bash
git clone <repo-url> alphaM && cd alphaM
cp .env.example .env        # điền GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET, ADMIN_EMAILS, ...
make dev                    # postgres, redis, api (air), analysis, Vite dev server
make migrate                # core → analysis
make seed                   # admin, user mẫu, ~50 mã giả lập, OHLCV giả 1 năm
```

### Biến môi trường

| Biến | Mô tả |
|---|---|
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GOOGLE_REDIRECT_URL` | Google OAuth2 |
| `ADMIN_EMAILS` | Danh sách email (phân tách bằng dấu phẩy) tự nhận quyền admin |
| `SESSION_SECRET` | Khóa ký session |
| `DATABASE_URL_API`, `DATABASE_URL_ANALYSIS` | Kết nối Postgres cho từng service |
| `REDIS_URL` | Kết nối Redis |
| `ALLOWED_ORIGINS` | Allowlist `Origin` cho request ghi |
| `LLM_API_KEY` | Khóa LLM (dự án con #5) |

> [!CAUTION]
> Không commit `.env`. Secret chỉ nằm trong `.env` local và Jenkins Credentials.

## Lệnh Make

| Lệnh | Mô tả |
|---|---|
| `make dev` | Dựng toàn bộ stack local |
| `make gen` | Sinh code từ OpenAPI, proto và SQL |
| `make migrate` | Chạy migration `core` rồi `analysis` |
| `make seed` | Nạp dữ liệu mẫu (dev/staging, idempotent) |
| `make db-reset` | Xóa và tạo lại DB (chỉ dev) |

## Hợp đồng API và sinh code

Code sinh ra được commit; CI chạy `make gen && git diff --exit-code` để chặn lệch spec.

| Nguồn | Công cụ | Đích |
|---|---|---|
| `backend/api/api/{paths,schemas}/` | redocly bundle | `backend/api/api/openapi.yml` |
| `openapi.yml` | oapi-codegen | `backend/api/internal/handler/gen/` |
| `openapi.yml` | orval (react-query + zod) | `frontend/app/src/api/generated/` |
| `proto/` | buf generate | Go, Python, `docs/grpc/` |
| `backend/api/internal/repository/queries/*.sql` | sqlc | `backend/api/internal/repository/db/` |

Quy ước: prefix `/api/v1`, `operationId` camelCase, lỗi theo RFC 7807 (`application/problem+json`),
phân trang cursor (`?cursor=&limit=` → `{items, next_cursor}`).

## Xác thực và phân quyền

- Google OAuth2 Authorization Code + PKCE.
- Session lưu server-side trong Redis, cookie `alpham_sid` (`HttpOnly; Secure; SameSite=Lax`).
- TTL 30 ngày trượt, tối đa tuyệt đối 90 ngày. Không lưu token Google.
- Hai vai trò: `user` và `admin`. Admin quản lý user, đổi role, khóa user, xem audit log.
- CSRF: `SameSite=Lax` kết hợp kiểm tra `Origin` cho POST/PUT/PATCH/DELETE.

## Triển khai và CI/CD

Ba môi trường: **dev** (local), **staging** và **prod** (cùng một VPS, compose project riêng).

| Sự kiện | Pipeline Jenkins |
|---|---|
| PR / mọi nhánh | Kiểm tra contract → lint + test Go/Python/FE song song → build image → quét `trivy` |
| Merge `main` | Push `ghcr.io/…:<sha>` → deploy staging → Playwright smoke |
| Tag `v*` | Retag image đã qua staging → duyệt thủ công → backup DB → deploy prod → rollback nếu health check lỗi |

Hạ tầng: Cloudflare (DNS proxied, SSL Full strict) → NGINX → container. Backup prod bằng `pg_dump` hằng ngày, giữ 14 bản trên Cloudflare R2.

## Kiểm thử

| Tầng | Go | Python | Frontend |
|---|---|---|---|
| Unit | service với mock repository | services, controllers | store, hook, component |
| Integration | Postgres, Redis thật (testcontainers) | Alembic + pgvector | — |
| Contract | gRPC Go ↔ Python | | MSW theo schema orval |
| E2E | | | Playwright smoke trên staging |

## Đóng góp

1. Tạo nhánh từ `main`.
2. Thay đổi hợp đồng (`proto/`, OpenAPI) trước, chạy `make gen`, rồi mới viết code.
3. Dùng [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, …).
4. Mở pull request; CI phải xanh trước khi merge.

## Tài liệu

- [#1 Nền tảng — Design Spec](docs/superpowers/specs/2026-12-15-alpham-01-foundation-design.md)
