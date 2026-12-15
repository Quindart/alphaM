#!/usr/bin/env bash
# Smoke test of the full dev stack through nginx: landing, SPA (+history fallback), API (401 problem+json), OAuth redirect.
set -euo pipefail
BASE=${BASE:-http://localhost}
for _ in $(seq 1 60); do curl -sf "$BASE/healthz" >/dev/null && break; sleep 2; done
curl -sf "$BASE/healthz" | grep ok >/dev/null    || { echo "FAIL healthz"; exit 1; }
curl -sf "$BASE/readyz" | grep ready >/dev/null || { echo "FAIL readyz"; exit 1; }
curl -sf "$BASE/" | grep "/api/v1/auth/google/login" >/dev/null                              || { echo "FAIL landing"; exit 1; }
curl -sf "$BASE/app/" | grep '<div id="root">' >/dev/null                      || { echo "FAIL spa index"; exit 1; }
curl -sf "$BASE/app/admin/users" | grep '<div id="root">' >/dev/null           || { echo "FAIL spa fallback"; exit 1; }
hdr=$(curl -s -o /dev/null -w '%{http_code} %{content_type}' "$BASE/api/v1/me")
[[ "$hdr" == "401 application/problem+json" ]]                         || { echo "FAIL api: $hdr"; exit 1; }
loc=$(curl -s -o /dev/null -w '%{redirect_url}' "$BASE/api/v1/auth/google/login")
[[ "$loc" == https://accounts.google.com/* && "$loc" == *code_challenge_method=S256* ]] || { echo "FAIL oauth: $loc"; exit 1; }
echo "compose smoke OK"
