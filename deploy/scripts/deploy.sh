#!/usr/bin/env bash
# deploy.sh <staging|prod> <image_tag>  - runs on the VPS
# ALPHAM_ROLLBACK=1 (set by rollback.sh): redeploy only api/analysis/web, never migrate-*, no backup, tags untouched.
set -euo pipefail
ENV=${1:?env}; TAG=${2:?image tag}
[[ "$ENV" == staging || "$ENV" == prod ]] || { echo "env must be staging|prod" >&2; exit 2; }
ROOT=${ALPHAM_ROOT:-/srv/alpham}
DIR="$ROOT/$ENV"; ENVFILE="$DIR/.env"
COMPOSE_FILE="$ROOT/repo/deploy/compose/docker-compose.yml"
TIMEOUT=${HEALTH_TIMEOUT:-120}; INTERVAL=${HEALTH_INTERVAL:-5}
ROLLBACK=${ALPHAM_ROLLBACK:-0}
HERE=$(cd "$(dirname "$0")" && pwd)

# Secrets and passwords come from the server-side env file (never from the repo).
set -a
# shellcheck disable=SC1090
. "$ENVFILE"
set +a
compose() { IMAGE_TAG="$TAG" docker compose -p "alpham-$ENV" --env-file "$ENVFILE" -f "$COMPOSE_FILE" "$@"; }

# Failure path: auto-rollback to current_tag (normal mode only), then exit 1.
fail_deploy() {
  echo "deploy failed for $ENV@$TAG: $1" >&2
  if [[ "$ROLLBACK" != 1 && -f "$DIR/current_tag" ]]; then
    "$HERE/rollback.sh" "$ENV" || true   # rollback.sh reports "ROLLBACK FAILED" itself
  fi
  exit 1
}

echo "$GHCR_TOKEN" | docker login ghcr.io -u "$GHCR_USER" --password-stdin
if [[ "$ROLLBACK" == 1 ]]; then
  compose pull api analysis web || fail_deploy "pull failed"
  compose up -d --no-deps api analysis web || fail_deploy "up failed"
else
  if [[ "$ENV" == prod ]]; then
    "$HERE/backup.sh" prod   # set -e: a failed backup stops the deploy
  fi
  compose pull || fail_deploy "pull failed"
  compose up -d --remove-orphans || fail_deploy "up failed"   # migrate-* one-shots run first via depends_on
fi

deadline=$((SECONDS + TIMEOUT))
until [[ "$(curl -s --max-time 5 -o /dev/null -w '%{http_code}' "https://$PUBLIC_HOST/api/v1/me" || true)" == 401 ]]; do
  if (( SECONDS >= deadline )); then
    fail_deploy "health check timed out"
  fi
  sleep "$INTERVAL"
done

if [[ "$ROLLBACK" != 1 ]]; then
  if [[ -f "$DIR/current_tag" && "$(cat "$DIR/current_tag")" != "$TAG" ]]; then
    cp "$DIR/current_tag" "$DIR/previous_tag"
  fi
  echo "$TAG" > "$DIR/current_tag"
fi
echo "deployed $ENV@$TAG"
