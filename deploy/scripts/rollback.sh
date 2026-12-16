#!/usr/bin/env bash
# rollback.sh <staging|prod> - redeploy api/analysis/web at current_tag (only written after a passing health check).
# Never runs migrations (neither up nor down): migrations must be backward compatible (expand/contract).
# Uses the compose file of the currently checked-out commit.
set -euo pipefail
ENV=${1:?env}
ROOT=${ALPHAM_ROOT:-/srv/alpham}
TAG=$(cat "$ROOT/$ENV/current_tag")
echo "rolling back $ENV to $TAG"
if ! ALPHAM_ROLLBACK=1 "$(cd "$(dirname "$0")" && pwd)/deploy.sh" "$ENV" "$TAG"; then
  echo "ROLLBACK FAILED for $ENV@$TAG - manual intervention required" >&2
  exit 1
fi
