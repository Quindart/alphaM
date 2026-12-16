#!/usr/bin/env bash
set -euo pipefail
ROOT=$(git rev-parse --show-toplevel)
cd "$ROOT/backend/analysis"
DATABASE_URL_ANALYSIS=sqlite+pysqlite:///:memory: GRPC_ADDR=127.0.0.1:55051 HTTP_PORT=18000 DEMO_TOKEN_DELAY=0 \
  uv run python -m app.main & PY=$!
trap 'kill $PY' EXIT
for _ in $(seq 1 30); do curl -sf localhost:18000/healthz >/dev/null && break; sleep 0.5; done
cd "$ROOT/backend/api"
ANALYSIS_GRPC_ADDR=127.0.0.1:55051 go test -tags contract ./internal/grpc/client/...
echo "grpc contract OK"
