-- name: InsertAudit :exec
INSERT INTO core.audit_logs (actor_id, action, target_id, metadata, ip)
VALUES (@actor_id, @action, @target_id, @metadata, @ip);

-- name: ListAudit :many
SELECT * FROM core.audit_logs WHERE id < @before_id ORDER BY id DESC LIMIT @lim;
