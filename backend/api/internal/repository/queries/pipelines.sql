-- name: InsertPipeline :one
INSERT INTO core.pipelines (slug, title, description, enabled_for_chat, graph, updated_by)
VALUES (@slug, @title, @description, @enabled_for_chat, @graph, sqlc.narg(updated_by))
RETURNING *;

-- name: GetPipeline :one
SELECT * FROM core.pipelines WHERE id = @id;

-- name: GetPipelineBySlug :one
SELECT * FROM core.pipelines WHERE slug = @slug;

-- name: ListPipelines :many
SELECT * FROM core.pipelines ORDER BY title, id;

-- name: LastPipelineRuns :many
SELECT DISTINCT ON (pipeline_id) pipeline_id, id, status, started_at
FROM core.pipeline_runs ORDER BY pipeline_id, started_at DESC;

-- name: UpdatePipeline :one
UPDATE core.pipelines
SET slug = @slug, title = @title, description = @description, graph = @graph,
    version = version + 1, updated_by = sqlc.narg(updated_by), updated_at = now()
WHERE id = @id AND version = @version
RETURNING *;

-- name: SetPipelineChat :one
UPDATE core.pipelines SET enabled_for_chat = @enabled_for_chat, updated_at = now() WHERE id = @id RETURNING *;

-- name: DeletePipeline :execrows
DELETE FROM core.pipelines WHERE id = @id;

-- name: InsertPipelineRun :one
INSERT INTO core.pipeline_runs (id, pipeline_id, pipeline_version, trigger, conversation_id, user_id, params)
VALUES (@id, @pipeline_id, @pipeline_version, @trigger, sqlc.narg(conversation_id), sqlc.narg(user_id), @params)
RETURNING *;

-- name: FinishPipelineRun :exec
UPDATE core.pipeline_runs SET status = @status, node_results = @node_results, error = @error, finished_at = now()
WHERE id = @id;

-- name: ListPipelineRuns :many
SELECT * FROM core.pipeline_runs WHERE pipeline_id = @pipeline_id ORDER BY started_at DESC LIMIT @lim;
