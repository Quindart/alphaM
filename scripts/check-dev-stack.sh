#!/usr/bin/env bash
set -euo pipefail
PG="docker compose -f deploy/compose/docker-compose.dev.yml exec -T postgres"
$PG psql -U postgres -d alpham -tAc "select string_agg(nspname, ',' order by nspname) from pg_namespace where nspname in ('core','analysis')" | grep -x "analysis,core" >/dev/null
$PG psql -U postgres -d alpham -tAc "select 1 from pg_extension where extname='vector'" | grep -x 1 >/dev/null
# alpham_api không được đọc schema analysis
if $PG psql "postgresql://alpham_api:alpham_api@localhost/alpham" -tAc "create table analysis.x(i int)" 2>/dev/null; then echo "FAIL: api wrote analysis"; exit 1; fi
$PG psql "postgresql://alpham_api:alpham_api@localhost/alpham" -tAc "create table core._probe(i int); drop table core._probe;"
docker compose -f deploy/compose/docker-compose.dev.yml exec -T redis redis-cli ping | grep -x PONG >/dev/null
echo "dev stack OK"
