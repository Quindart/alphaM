-- name: UpsertProviderSchema :exec
INSERT INTO core.integration_providers (id, label, category, schema)
VALUES (@id, @label, @category, @schema)
ON CONFLICT (id) DO UPDATE SET label = EXCLUDED.label, category = EXCLUDED.category, schema = EXCLUDED.schema;

-- name: ListProviders :many
SELECT * FROM core.integration_providers ORDER BY category, id;

-- name: GetProvider :one
SELECT * FROM core.integration_providers WHERE id = @id;

-- name: GetProviderForUpdate :one
SELECT * FROM core.integration_providers WHERE id = @id FOR UPDATE;

-- name: UpdateProviderConfig :one
UPDATE core.integration_providers
SET config = @config, enabled = @enabled, health = 'untested', last_error = '',
    updated_by = sqlc.narg(updated_by), updated_at = now()
WHERE id = @id RETURNING *;

-- name: SetProviderEnabled :one
UPDATE core.integration_providers SET enabled = @enabled, updated_by = sqlc.narg(updated_by), updated_at = now()
WHERE id = @id RETURNING *;

-- name: RecordProviderHealth :exec
UPDATE core.integration_providers
SET health = @health, last_latency_ms = sqlc.narg(last_latency_ms), last_error = @last_error, last_checked_at = now()
WHERE id = @id;

-- name: ListProviderSecrets :many
SELECT * FROM core.integration_secrets WHERE provider_id = @provider_id ORDER BY field;

-- name: ListAllProviderSecrets :many
SELECT * FROM core.integration_secrets ORDER BY provider_id, field;

-- name: UpsertProviderSecret :exec
INSERT INTO core.integration_secrets (provider_id, field, ciphertext, nonce, last4)
VALUES (@provider_id, @field, @ciphertext, @nonce, @last4)
ON CONFLICT (provider_id, field) DO UPDATE
SET ciphertext = EXCLUDED.ciphertext, nonce = EXCLUDED.nonce, last4 = EXCLUDED.last4, updated_at = now();

-- name: DeleteProviderSecret :exec
DELETE FROM core.integration_secrets WHERE provider_id = @provider_id AND field = @field;
