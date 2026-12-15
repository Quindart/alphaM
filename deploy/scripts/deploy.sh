#!/usr/bin/env bash
# deploy.sh <staging|prod> <image_tag>  - runs on the VPS
set -euo pipefail
ENV=${1:?env}; TAG=${2:?image tag}
[[ "$ENV" == staging || "$ENV" == prod ]] || { echo "env must be staging|prod" >&2; exit 2; }
ROOT=${ALPHAM_ROOT:-/srv/alpham}
DIR="$ROOT/$ENV"; ENVFILE="$DIR/.env"
COMPOSE_FILE="$ROOT/repo/deploy/compose/docker-compose.yml"
TIMEOUT=${HEALTH_TIMEOUT:-120}; INTERVAL=${HEALTH_INTERVAL:-5}
HERE=$(cd "$(dirname "$0")" && pwd)

# Secrets and passwords come from the server-side env file (never from the repo).
set -a
# shellcheck disable=SC1090
. "$ENVFILE"
set +a
compose() { IMAGE_TAG="$TAG" docker compose -p "alpham-$ENV" --env-file "$ENVFILE" -f "$COMPOSE_FILE" "$@"; }

echo "$GHCR_TOKEN" | docker login ghcr.io -u "$GHCR_USER" --password-stdin
if [[ "$ENV" == prod && "${ALPHAM_NO_ROLLBACK:-}" != 1 ]]; then
  "$HERE/backup.sh" prod   # set -e: a failed backup stops the deploy
fi
compose pull
compose up -d --remove-orphans   # migrate-* one-shots run first via depends_on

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

if [[ -f "$DIR/current_tag" && "$(cat "$DIR/current_tag")" != "$TAG" ]]; then
  cp "$DIR/current_tag" "$DIR/previous_tag"
fi
echo "$TAG" > "$DIR/current_tag"
echo "deployed $ENV@$TAG"
