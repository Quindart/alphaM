<div align="center">

<img src="logo.png" alt="AlphaM" width="160" />

# AlphaM

**A swing-trading analysis platform for the Vietnamese stock market**

Market data · Quant engine · AI assistant (LangChain + RAG) · Trading workspace

![Status](https://img.shields.io/badge/status-design%20phase-orange)
![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white)
![Python](https://img.shields.io/badge/Python-3.12-3776AB?logo=python&logoColor=white)
![Node](https://img.shields.io/badge/Node-22-339933?logo=node.js&logoColor=white)
![Postgres](https://img.shields.io/badge/Postgres-16%20%2B%20pgvector-4169E1?logo=postgresql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white)

</div>

---

> [!IMPORTANT]
> **This project is in the design phase.** The repository currently contains design specs only, no source code.
> The commands, folders and services described below are the **agreed plan** from the
> [Foundation spec](docs/superpowers/specs/2026-12-15-alpham-01-foundation-design.md) and do not run yet.

## Table of contents

- [Overview](#overview)
- [Roadmap](#roadmap)
- [Architecture](#architecture)
- [Tech stack](#tech-stack)
- [Repository layout](#repository-layout)
- [Getting started](#getting-started)
- [Make targets](#make-targets)
- [API contracts and code generation](#api-contracts-and-code-generation)
- [Authentication and authorization](#authentication-and-authorization)
- [Deployment and CI/CD](#deployment-and-cicd)
- [Testing](#testing)
- [Contributing](#contributing)
- [Documentation](#documentation)

## Overview

AlphaM helps swing traders on the Vietnamese stock market (HOSE, HNX, UPCoM) follow the price board,
run quantitative analysis and talk to an AI assistant, all in one workspace.

## Roadmap

The project is split into six sub-projects. All six designs are finished before any code is written.

| # | Sub-project | Scope | Depends on | Status |
|---|---|---|---|---|
| 1 | **Foundation** | Repo skeleton, auth, roles, API contracts, gRPC, infrastructure, CI/CD | — | ✅ [Spec](docs/superpowers/specs/2026-12-15-alpham-01-foundation-design.md) |
| 2 | **Design system** | Color, typography, components, Storybook | 1 | 🟡 In design |
| 3 | **Market data** | Price board, OHLCV, realtime | 1, 2 | ⚪ Not started |
| 4 | **Quant engine** | Indicators, strategies, backtesting | 3 | ⚪ Not started |
| 5 | **AI service** | LangChain + RAG chatbot | 1, 3, 4 | ⚪ Not started |
| 6 | **Workspace** | Integrated trading workspace | 1–5 | ⚪ Not started |

## Architecture

```mermaid
flowchart LR
    U[Browser] -->|HTTPS| CF[Cloudflare]
    CF --> NG[NGINX]
    NG -->|/| LD[Landing<br/>Astro]
    NG -->|/app/*| SPA[App<br/>Vite + React]
    NG -->|/api/*| API[backend/api<br/>Go + Gin]
    API <-->|gRPC| AN[backend/analysis<br/>Python + Flask]
    API --> PG[(Postgres 16<br/>pgvector)]
    API --> RD[(Redis 7<br/>sessions)]
    AN --> PG
```

- **Frontend → Go:** REST over HTTP, defined by OpenAPI 3.x; chat streams over SSE.
- **Go ↔ Python:** bidirectional gRPC on the internal network (`AnalysisService` at `analysis:50051`, `MarketDataService` at `api:50052`).
- **Database:** one Postgres instance with separate `core` (Go) and `analysis` (Python) schemas, each service using its own DB user.

## Tech stack

| Layer | Technology |
|---|---|
| Frontend app | Vite, React, TypeScript, TanStack Router, TanStack Query v5, zustand, zod, react-hook-form, Tailwind CSS, shadcn/ui, framer-motion, lucide-react |
| Landing page | Astro |
| Backend API | Go 1.23, Gin, oapi-codegen, sqlc, golang-migrate |
| Analysis | Python 3.12, Flask, SQLAlchemy, Alembic, pydantic, LangChain |
| Communication | gRPC + buf, OpenAPI 3.x + Redocly, SSE |
| Data | Postgres 16 + pgvector, Redis 7 |
| Infrastructure | Docker Compose, NGINX, Cloudflare, Jenkins, ghcr.io |

## Repository layout

```text
alphaM/
├── Makefile                    # repo-wide orchestration
├── proto/alpham/v1/            # gRPC contracts (Go ↔ Python)
├── docs/
│   ├── superpowers/specs/      # design specs
│   └── grpc/                   # generated gRPC docs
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

## Getting started

> These steps apply once sub-project #1 is implemented.

### Prerequisites

- Docker and Docker Compose
- Go 1.23, Python 3.12, Node 22 + pnpm
- `make`
- A Google OAuth client (dev redirect URI: `http://localhost/api/v1/auth/google/callback`)

### Run locally

```bash
git clone https://github.com/Quindart/alphaM.git && cd alphaM
cp .env.example .env        # fill in GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET, ADMIN_EMAILS, ...
make dev                    # postgres, redis, api (air), analysis, Vite dev server
make migrate                # core, then analysis
make seed                   # admin, sample users, ~50 mock tickers, 1 year of mock OHLCV
```

### Environment variables

| Variable | Description |
|---|---|
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GOOGLE_REDIRECT_URL` | Google OAuth2 |
| `ADMIN_EMAILS` | Comma-separated emails that are granted the admin role on login |
| `SESSION_SECRET` | Session signing key |
| `DATABASE_URL_API`, `DATABASE_URL_ANALYSIS` | Postgres connection for each service |
| `REDIS_URL` | Redis connection |
| `ALLOWED_ORIGINS` | `Origin` allowlist for write requests |
| `LLM_API_KEY` | LLM key (sub-project #5) |

> [!CAUTION]
> Never commit `.env`. Secrets live only in your local `.env` and in Jenkins Credentials.

## Make targets

| Target | Description |
|---|---|
| `make dev` | Start the full local stack |
| `make gen` | Generate code from OpenAPI, proto and SQL |
| `make migrate` | Run `core` migrations, then `analysis` |
| `make seed` | Load sample data (dev/staging, idempotent) |
| `make db-reset` | Drop and recreate the database (dev only) |

## API contracts and code generation

Generated code is committed; CI runs `make gen && git diff --exit-code` to catch drift from the specs.

| Source | Tool | Output |
|---|---|---|
| `backend/api/api/{paths,schemas}/` | redocly bundle | `backend/api/api/openapi.yml` |
| `openapi.yml` | oapi-codegen | `backend/api/internal/handler/gen/` |
| `openapi.yml` | orval (react-query + zod) | `frontend/app/src/api/generated/` |
| `proto/` | buf generate | Go, Python, `docs/grpc/` |
| `backend/api/internal/repository/queries/*.sql` | sqlc | `backend/api/internal/repository/db/` |

Conventions: `/api/v1` prefix, camelCase `operationId`, errors as RFC 7807 (`application/problem+json`),
cursor pagination (`?cursor=&limit=` → `{items, next_cursor}`).

## Authentication and authorization

- Google OAuth2 Authorization Code flow with PKCE.
- Server-side sessions in Redis; `alpham_sid` cookie (`HttpOnly; Secure; SameSite=Lax`).
- 30-day sliding TTL with a 90-day absolute maximum. Google tokens are never stored.
- Two roles: `user` and `admin`. Admins list users, change roles, disable users and view the audit log.
- CSRF: `SameSite=Lax` plus an `Origin` check on POST/PUT/PATCH/DELETE.

## Deployment and CI/CD

Three environments: **dev** (local), **staging** and **prod** (same VPS, separate Compose projects).

| Trigger | Jenkins pipeline |
|---|---|
| PR / any branch | Contract checks → Go/Python/FE lint and tests in parallel → build images → `trivy` scan |
| Merge to `main` | Push `ghcr.io/…:<sha>` → deploy to staging → Playwright smoke tests |
| Tag `v*` | Retag the staging-verified image → manual approval → DB backup → deploy to prod → roll back on failed health check |

Infrastructure: Cloudflare (proxied DNS, SSL Full strict) → NGINX → containers. Production is backed up daily with `pg_dump`, keeping 14 copies on Cloudflare R2.

## Testing

| Level | Go | Python | Frontend |
|---|---|---|---|
| Unit | Services with mocked repositories | Services, controllers | Stores, hooks, components |
| Integration | Real Postgres and Redis (testcontainers) | Alembic + pgvector | — |
| Contract | gRPC Go ↔ Python | | MSW mocks from orval schemas |
| E2E | | | Playwright smoke tests on staging |

## Contributing

1. Branch off `main`.
2. Change the contracts first (`proto/`, OpenAPI), run `make gen`, then write the code.
3. Use [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, …).
4. Open a pull request; CI must pass before merging.

## Documentation

- [#1 Foundation — Design Spec](docs/superpowers/specs/2026-12-15-alpham-01-foundation-design.md) (Vietnamese)
