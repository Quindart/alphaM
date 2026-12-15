#!/usr/bin/env bash
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
SCRIPTS=$(cd "$HERE/.." && pwd)
export PATH="$HERE/fake-bin:$PATH" HEALTH_TIMEOUT=2 HEALTH_INTERVAL=1
fail() { echo "FAIL: $*"; exit 1; }

setup() {
  ALPHAM_ROOT=$(mktemp -d); FAKE_LOG=$(mktemp); export ALPHAM_ROOT FAKE_LOG
  mkdir -p "$ALPHAM_ROOT/staging" "$ALPHAM_ROOT/repo/deploy/compose"
  printf 'PUBLIC_HOST=staging.example\nGHCR_ORG=org\nGHCR_USER=u\nGHCR_TOKEN=t\n' > "$ALPHAM_ROOT/staging/.env"
}

# 1. successful deploy writes current/previous tag
setup
echo v1 > "$ALPHAM_ROOT/staging/current_tag"
"$SCRIPTS/deploy.sh" staging v2
[[ $(cat "$ALPHAM_ROOT/staging/current_tag") == v2 ]] || fail "current_tag"
[[ $(cat "$ALPHAM_ROOT/staging/previous_tag") == v1 ]] || fail "previous_tag"
grep -q "docker compose -p alpham-staging" "$FAKE_LOG" || fail "compose project"
grep -q "pull" "$FAKE_LOG" && grep -q "up -d" "$FAKE_LOG" || fail "pull/up"
grep -q "https://staging.example/api/v1/me" "$FAKE_LOG" || fail "health url"

# 2. health fail -> rollback to v1 and exit != 0
setup
echo v1 > "$ALPHAM_ROOT/staging/current_tag"
if FAKE_HEALTH=bad "$SCRIPTS/deploy.sh" staging v2; then fail "should exit non-zero"; fi
[[ $(cat "$ALPHAM_ROOT/staging/current_tag") == v1 ]] || fail "rollback did not restore v1"
grep -q "IMAGE_TAG=v1" "$FAKE_LOG" || fail "rollback did not redeploy v1"

# 3. invalid env
setup
if "$SCRIPTS/deploy.sh" dev v1 2>/dev/null; then fail "env dev must be rejected"; fi

# 4. prod: backup runs before pull; backup keeps 14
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

# 5. backup failure aborts prod deploy before pull
setup
mkdir -p "$ALPHAM_ROOT/prod"
printf 'PUBLIC_HOST=prod.example\nGHCR_ORG=org\nGHCR_USER=u\nGHCR_TOKEN=t\n' > "$ALPHAM_ROOT/prod/.env"
mkdir -p "$HERE/failbin"
printf '#!/usr/bin/env bash\necho "docker $*" >> "$FAKE_LOG"\n[[ "$*" == *pg_dump* ]] && exit 1\nexit 0\n' > "$HERE/failbin/docker"
chmod +x "$HERE/failbin/docker"
if PATH="$HERE/failbin:$PATH" "$SCRIPTS/deploy.sh" prod v4; then rm -rf "$HERE/failbin"; fail "backup failure must abort"; fi
rm -rf "$HERE/failbin"
! grep -q " pull" "$FAKE_LOG" || fail "pull ran after backup failure"

echo "deploy tests OK"
