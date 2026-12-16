#!/usr/bin/env bash
set -euo pipefail
GEN=backend/analysis/app/grpc/gen
cd "$(git rev-parse --show-toplevel)"
find "$GEN" -name '*.py' -exec sed -i.bak -E 's/^from alpham\.v1 import/from app.grpc.gen.alpham.v1 import/' {} \;
find "$GEN" -name '*.bak' -delete
for d in "$GEN" "$GEN/alpham" "$GEN/alpham/v1"; do touch "$d/__init__.py"; done
