#!/usr/bin/env bash
# Real end-to-end check against the dev stack with a real Anthropic key.
# Usage: ANTHROPIC_TEST_KEY=sk-ant-... ./scripts/chat-smoke.sh   (needs: make dev, jq)
set -euo pipefail
: "${ANTHROPIC_TEST_KEY:?set ANTHROPIC_TEST_KEY}"
BASE=${BASE_URL:-http://localhost}
SID=$(cd backend/api && set -a && . ../../.env && set +a && go run ./cmd/admincli mint-session --email smoke@alpham.local --role admin)
H=(-H "Cookie: alpham_sid=$SID" -H "Origin: $BASE" -H "Content-Type: application/json")

echo "== add key"
curl -fsS "${H[@]}" -X POST "$BASE/api/v1/admin/llm-keys" -d "{\"keys\":[{\"label\":\"smoke\",\"key\":\"$ANTHROPIC_TEST_KEY\"}]}" \
  | jq -e '.items[0].last4' >/dev/null
KEY_ID=$(curl -fsS "${H[@]}" "$BASE/api/v1/admin/llm-keys" | jq -r '.items[] | select(.label=="smoke") | .id' | head -1)
echo "== test key"
curl -fsS "${H[@]}" -X POST "$BASE/api/v1/admin/llm-keys/test" -d "{\"id\":\"$KEY_ID\"}" | jq -e '.ok == true' >/dev/null
sleep 2
echo "== chat"
CONV=$(curl -fsS "${H[@]}" -X POST "$BASE/api/v1/chat/conversations" -d '{}' | jq -r .id)
OUT=$(curl -fsSN "${H[@]}" -X POST "$BASE/api/v1/chat/conversations/$CONV/messages" \
  -d '{"text":"Tính 1200*1.1 và 900*1.25 rồi vẽ biểu đồ cột hai giá trị đó."}')
echo "$OUT" | grep -q '^event: token' || { echo "no token event"; exit 1; }
echo "$OUT" | grep -q '^event: block' || echo "WARN: model did not call show_chart (check prompt/tools)"
echo "$OUT" | grep -q '^event: done' || { echo "no done event"; echo "$OUT" | tail -5; exit 1; }
curl -fsS "${H[@]}" "$BASE/api/v1/chat/conversations/$CONV/messages" | jq -e '.items | length == 2' >/dev/null
echo "== cleanup key"
curl -fsS "${H[@]}" -X DELETE "$BASE/api/v1/admin/llm-keys/$KEY_ID" -o /dev/null
echo "chat smoke OK"
