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
grep -q "pull" "$FAKE_LOG" || fail "pull"
grep -q "up -d" "$FAKE_LOG" || fail "up"
grep -q "https://staging.example/api/v1/me" "$FAKE_LOG" || fail "health url"

# 2. health fail -> rollback to v1 (api/analysis/web only, no migrate), exit != 0
setup
echo v1 > "$ALPHAM_ROOT/staging/current_tag"; echo v0 > "$ALPHAM_ROOT/staging/previous_tag"
if FAKE_HEALTH=bad "$SCRIPTS/deploy.sh" staging v2 2>/dev/null; then fail "should exit non-zero"; fi
[[ $(cat "$ALPHAM_ROOT/staging/current_tag") == v1 ]] || fail "current_tag changed"
[[ $(cat "$ALPHAM_ROOT/staging/previous_tag") == v0 ]] || fail "rollback touched previous_tag"
grep -q "up -d --remove-orphans \[IMAGE_TAG=v2\]" "$FAKE_LOG" || fail "v2 was not deployed first"
grep -q "up -d --no-deps api analysis web \[IMAGE_TAG=v1\]" "$FAKE_LOG" || fail "rollback did not redeploy v1 without deps"
grep -q "pull api analysis web \[IMAGE_TAG=v1\]" "$FAKE_LOG" || fail "rollback pull scope"

# 3. invalid env
setup
if "$SCRIPTS/deploy.sh" dev v1 2>/dev/null; then fail "env dev must be rejected"; fi

# 4. prod: backup runs before pull; backup keeps 14
setup_prod() {
  setup
  mkdir -p "$ALPHAM_ROOT/prod/backups"
  printf 'PUBLIC_HOST=prod.example\nGHCR_ORG=org\nGHCR_USER=u\nGHCR_TOKEN=t\n%s' "${1:-}" > "$ALPHAM_ROOT/prod/.env"
}
setup_prod 'R2_REMOTE=r2:bk/prod
'
for i in $(seq -w 1 15); do touch "$ALPHAM_ROOT/prod/backups/alpham-20260101T0000${i}Z.dump"; done
"$SCRIPTS/deploy.sh" prod v3 >/dev/null
first_dump=$(grep -n "pg_dump" "$FAKE_LOG" | head -1 | cut -d: -f1)
first_pull=$(grep -n " pull" "$FAKE_LOG" | head -1 | cut -d: -f1)
(( first_dump < first_pull )) || fail "backup must run before pull"
[[ $(find "$ALPHAM_ROOT/prod/backups" -name "*.dump" | wc -l | tr -d ' ') == 14 ]] || fail "retention 14"
grep -q "rclone copy" "$FAKE_LOG" || fail "upload to R2"

# 5. pg_dump failure aborts prod deploy before pull
setup_prod
if FAKE_FAIL_ON=pg_dump "$SCRIPTS/deploy.sh" prod v4 >/dev/null 2>&1; then fail "backup failure must abort"; fi
! grep -q " pull" "$FAKE_LOG" || fail "pull ran after backup failure"

# 6. rollback never touches migrate-*, even if docker would fail on it; succeeds
setup
echo v1 > "$ALPHAM_ROOT/staging/current_tag"; echo v0 > "$ALPHAM_ROOT/staging/previous_tag"
FAKE_FAIL_ON=migrate "$SCRIPTS/rollback.sh" staging >/dev/null
! grep -q migrate "$FAKE_LOG" || fail "rollback referenced migrate"
[[ $(cat "$ALPHAM_ROOT/staging/previous_tag") == v0 ]] || fail "rollback touched previous_tag"
# prod rollback also skips backup
setup_prod; echo v1 > "$ALPHAM_ROOT/prod/current_tag"
"$SCRIPTS/rollback.sh" prod >/dev/null
! grep -q pg_dump "$FAKE_LOG" || fail "rollback ran backup"

# 7. rollback failure is loud and non-zero
setup
echo v1 > "$ALPHAM_ROOT/staging/current_tag"
out=$(FAKE_HEALTH=bad "$SCRIPTS/rollback.sh" staging 2>&1) && fail "rollback must exit non-zero"
[[ "$out" == *"ROLLBACK FAILED"* ]] || fail "missing ROLLBACK FAILED"

# 8. compose up failure triggers rollback and exits 1
setup
echo v1 > "$ALPHAM_ROOT/staging/current_tag"
if FAKE_FAIL_ON="up -d --remove-orphans" FAKE_FAIL_TAG=v2 "$SCRIPTS/deploy.sh" staging v2 >/dev/null 2>&1; then fail "up failure must exit non-zero"; fi
grep -q "up -d --no-deps api analysis web \[IMAGE_TAG=v1\]" "$FAKE_LOG" || fail "no rollback after up failure"
[[ $(cat "$ALPHAM_ROOT/staging/current_tag") == v1 ]] || fail "current_tag after up failure"
# compose pull failure likewise
setup
echo v1 > "$ALPHAM_ROOT/staging/current_tag"
if FAKE_FAIL_ON=" pull" FAKE_FAIL_TAG=v2 "$SCRIPTS/deploy.sh" staging v2 >/dev/null 2>&1; then fail "pull failure must exit non-zero"; fi
grep -q "up -d --no-deps api analysis web \[IMAGE_TAG=v1\]" "$FAKE_LOG" || fail "no rollback after pull failure"

# 9. backup with no postgres container: loud skip, exit 0, no dump; failed rclone still aborts
setup_prod 'R2_REMOTE=r2:bk/prod
'
# (a) never deployed (no current_tag) + container missing -> skip
err=$(FAKE_INSPECT=missing "$SCRIPTS/backup.sh" prod 2>&1 >/dev/null) || fail "bootstrap skip must exit 0"
[[ "$err" == *"no database container yet"* ]] || fail "missing bootstrap warning"
! grep -q pg_dump "$FAKE_LOG" || fail "pg_dump ran without container"
# (b) deployed before (current_tag) + container stopped -> abort
echo v1 > "$ALPHAM_ROOT/prod/current_tag"
if FAKE_INSPECT=stopped "$SCRIPTS/backup.sh" prod >/dev/null 2>&1; then fail "stopped container must abort"; fi
# deployed before + container missing -> abort too
if FAKE_INSPECT=missing "$SCRIPTS/backup.sh" prod >/dev/null 2>&1; then fail "missing container after first deploy must abort"; fi
# (c) other inspect error, even without current_tag -> abort
rm "$ALPHAM_ROOT/prod/current_tag"
if FAKE_INSPECT=error "$SCRIPTS/backup.sh" prod >/dev/null 2>&1; then fail "docker error must abort"; fi
# stopped container without current_tag -> abort
if FAKE_INSPECT=stopped "$SCRIPTS/backup.sh" prod >/dev/null 2>&1; then fail "stopped container must abort (bootstrap)"; fi
# failed rclone still aborts
RC=$(mktemp -d); trap 'rm -rf "$RC"' EXIT
printf '#!/usr/bin/env bash\nexit 1\n' > "$RC/rclone"; chmod +x "$RC/rclone"
if PATH="$RC:$PATH" "$SCRIPTS/backup.sh" prod >/dev/null 2>&1; then fail "rclone failure must abort"; fi

echo "deploy tests OK"
