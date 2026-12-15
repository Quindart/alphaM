#!/usr/bin/env bash
# rollback.sh <staging|prod> - redeploy the last known-good tag (current_tag is only written after a passing health check)
# No down-migrations are run: migrations must stay backward compatible (expand/contract).
set -euo pipefail
ENV=${1:?env}
ROOT=${ALPHAM_ROOT:-/srv/alpham}
TAG=$(cat "$ROOT/$ENV/current_tag")
echo "rolling back $ENV to $TAG"
ALPHAM_NO_ROLLBACK=1 "$(cd "$(dirname "$0")" && pwd)/deploy.sh" "$ENV" "$TAG"
