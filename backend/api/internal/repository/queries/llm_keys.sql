-- name: ListLLMKeys :many
SELECT * FROM core.llm_keys WHERE provider = @provider ORDER BY priority, created_at;

-- name: GetLLMKey :one
SELECT * FROM core.llm_keys WHERE id = @id;

-- name: NextLLMKeyPriority :one
SELECT (COALESCE(MAX(priority), 0) + 1)::int AS next FROM core.llm_keys WHERE provider = @provider;

-- name: InsertLLMKey :one
INSERT INTO core.llm_keys (id, provider, label, ciphertext, nonce, last4, priority, status, created_by)
VALUES (@id, @provider, @label, @ciphertext, @nonce, @last4, @priority, @status, sqlc.narg(created_by))
RETURNING *;

-- name: UpdateLLMKeyMeta :one
UPDATE core.llm_keys SET label = @label, enabled = @enabled, updated_at = now() WHERE id = @id RETURNING *;

-- name: SetLLMKeyPriority :exec
UPDATE core.llm_keys SET priority = @priority, updated_at = now() WHERE id = @id;

-- name: DeleteLLMKey :execrows
DELETE FROM core.llm_keys WHERE id = @id;

-- name: SetLLMKeyStatus :exec
UPDATE core.llm_keys
SET status = @status, cooldown_until = sqlc.narg(cooldown_until), last_error = @last_error,
    enabled = CASE WHEN @status = 'invalid'::core.llm_key_status THEN false ELSE enabled END,
    updated_at = now()
WHERE id = @id;

-- name: TouchLLMKey :exec
UPDATE core.llm_keys SET last_used_at = now() WHERE id = @id;

-- name: LLMKeyUsageToday :many
SELECT key_id, count(*)::bigint AS requests,
       COALESCE(sum(input_tokens + output_tokens + cache_read_tokens + cache_write_tokens), 0)::bigint AS tokens
FROM core.llm_usage
WHERE key_id IS NOT NULL
  AND created_at >= (date_trunc('day', now() AT TIME ZONE 'Asia/Ho_Chi_Minh') AT TIME ZONE 'Asia/Ho_Chi_Minh')
GROUP BY key_id;

-- name: InsertLLMUsage :exec
INSERT INTO core.llm_usage (key_id, user_id, feature, model, input_tokens, output_tokens, cache_read_tokens, cache_write_tokens)
VALUES (sqlc.narg(key_id), sqlc.narg(user_id), @feature, @model, @input_tokens, @output_tokens, @cache_read_tokens, @cache_write_tokens);
