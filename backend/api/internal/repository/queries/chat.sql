-- name: CreateConversation :one
INSERT INTO core.conversations (user_id, title) VALUES (@user_id, @title) RETURNING *;

-- name: GetConversation :one
SELECT * FROM core.conversations WHERE id = @id AND user_id = @user_id;

-- name: ListConversations :many
SELECT * FROM core.conversations
WHERE user_id = @user_id AND archived = @archived
  AND (@q::text = '' OR title ILIKE '%' || @q::text || '%')
  AND (updated_at, id) < (@before_updated_at::timestamptz, @before_id::uuid)
ORDER BY updated_at DESC, id DESC
LIMIT @lim;

-- name: UpdateConversation :one
UPDATE core.conversations SET title = @title, archived = @archived, updated_at = now()
WHERE id = @id AND user_id = @user_id RETURNING *;

-- name: TouchConversation :exec
UPDATE core.conversations SET updated_at = now() WHERE id = @id;

-- name: ReplaceConversationTitle :exec
UPDATE core.conversations SET title = @title WHERE id = @id AND title = @expected;

-- name: DeleteConversation :execrows
DELETE FROM core.conversations WHERE id = @id AND user_id = @user_id;

-- name: NextMessageSeq :one
SELECT (COALESCE(MAX(seq), 0) + 1)::int AS next FROM core.messages WHERE conversation_id = @conversation_id;

-- name: InsertMessage :one
INSERT INTO core.messages (conversation_id, seq, role, content, ui, model, usage, key_id, interrupted)
VALUES (@conversation_id, @seq, @role, @content, @ui, @model, @usage, sqlc.narg(key_id), @interrupted)
RETURNING *;

-- name: ListAllMessages :many
SELECT * FROM core.messages WHERE conversation_id = @conversation_id ORDER BY seq;

-- name: ListMessagesPage :many
SELECT * FROM core.messages WHERE conversation_id = @conversation_id AND seq < @before_seq
ORDER BY seq DESC LIMIT @lim;

-- name: GetMessageOwned :one
SELECT m.* FROM core.messages m JOIN core.conversations c ON c.id = m.conversation_id
WHERE m.id = @id AND c.user_id = @user_id;

-- name: CopyMessagesBefore :exec
INSERT INTO core.messages (conversation_id, seq, role, content, ui, model, usage, key_id, interrupted, created_at)
SELECT @new_conversation_id::uuid, m.seq, m.role, m.content, m.ui, m.model, m.usage, m.key_id, m.interrupted, m.created_at
FROM core.messages m WHERE m.conversation_id = @conversation_id::uuid AND m.seq < @before_seq::int;

-- name: UpsertFeedback :exec
INSERT INTO core.message_feedback (message_id, user_id, rating, comment)
VALUES (@message_id, @user_id, @rating, @comment)
ON CONFLICT (message_id, user_id) DO UPDATE SET rating = EXCLUDED.rating, comment = EXCLUDED.comment, created_at = now();

-- name: InsertAttachment :one
INSERT INTO core.chat_attachments (id, user_id, name, mime, size, sha256, path)
VALUES (@id, @user_id, @name, @mime, @size, @sha256, @path) RETURNING *;

-- name: GetAttachmentOwned :one
SELECT * FROM core.chat_attachments WHERE id = @id AND user_id = @user_id;

-- name: BindAttachment :exec
UPDATE core.chat_attachments SET conversation_id = @conversation_id WHERE id = @id AND user_id = @user_id;

-- name: ConversationAttachmentBytes :one
SELECT COALESCE(SUM(size), 0)::bigint AS total FROM core.chat_attachments WHERE conversation_id = @conversation_id;
