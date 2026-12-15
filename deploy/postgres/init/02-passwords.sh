#!/usr/bin/env bash
# Runs after 01-roles.sql when the volume is initialised. Dev leaves the vars unset and keeps dev passwords.
set -euo pipefail
if [[ -n "${ALPHAM_API_DB_PASSWORD:-}" ]]; then
  psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v pw="$ALPHAM_API_DB_PASSWORD" <<<"ALTER ROLE alpham_api PASSWORD :'pw';"
fi
if [[ -n "${ALPHAM_ANALYSIS_DB_PASSWORD:-}" ]]; then
  psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v pw="$ALPHAM_ANALYSIS_DB_PASSWORD" <<<"ALTER ROLE alpham_analysis PASSWORD :'pw';"
fi
