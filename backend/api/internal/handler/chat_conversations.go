package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/middleware"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func toAPIConversation(c db.Conversation) gen.Conversation {
	return gen.Conversation{Id: uuid.UUID(c.ID.Bytes), Title: c.Title, Archived: c.Archived,
		CreatedAt: c.CreatedAt.Time, UpdatedAt: c.UpdatedAt.Time}
}

func toAPIMessage(m db.Message) gen.ChatMessage {
	parts := []map[string]interface{}{}
	_ = json.Unmarshal(m.Ui, &parts)
	return gen.ChatMessage{Id: uuid.UUID(m.ID.Bytes), Seq: m.Seq, Role: gen.ChatMessageRole(m.Role), Parts: parts,
		Model: m.Model, Interrupted: m.Interrupted, CreatedAt: m.CreatedAt.Time}
}

func sessionUser(c *gin.Context) pgtype.UUID {
	sess, _ := middleware.CurrentSession(c)
	id, _ := pgUUID(sess.UserID)
	return id
}

// ownedConversation loads a conversation of the current user; ok=false means 404.
func (s *Server) ownedConversation(c *gin.Context, id uuid.UUID) (db.Conversation, pgtype.UUID, bool) {
	uid := sessionUser(c)
	conv, err := s.Repo.Q.GetConversation(c, db.GetConversationParams{ID: pgID(id), UserID: uid})
	return conv, uid, err == nil
}

func notFound(c *gin.Context) problemResp {
	return newProblem(reqID(c), http.StatusNotFound, "not_found", "conversation not found")
}

func (s *Server) ChatListConversations(ctx context.Context, req gen.ChatListConversationsRequestObject) (gen.ChatListConversationsResponseObject, error) {
	c := ctx.(*gin.Context)
	archived := req.Params.Archived != nil && *req.Params.Archived
	q := strings.TrimSpace(strOf(req.Params.Q))
	page, err := s.Repo.ListConversationsPage(c, sessionUser(c), archived, q, strOf(req.Params.Cursor), limitOf(req.Params.Limit))
	if errors.Is(err, repository.ErrBadCursor) {
		return newProblem(reqID(c), http.StatusBadRequest, "bad_cursor", "invalid cursor"), nil
	}
	if err != nil {
		return s.internal(c, "query_failed", err), nil
	}
	out := gen.ConversationPage{Items: make([]gen.Conversation, 0, len(page.Items))}
	for _, cv := range page.Items {
		out.Items = append(out.Items, toAPIConversation(cv))
	}
	if page.NextCursor != "" {
		out.NextCursor = &page.NextCursor
	}
	return gen.ChatListConversations200JSONResponse(out), nil
}

func (s *Server) ChatCreateConversation(ctx context.Context, req gen.ChatCreateConversationRequestObject) (gen.ChatCreateConversationResponseObject, error) {
	c := ctx.(*gin.Context)
	title := ""
	if req.Body != nil {
		title = strings.TrimSpace(strOf(req.Body.Title))
	}
	conv, err := s.Repo.Q.CreateConversation(c, db.CreateConversationParams{UserID: sessionUser(c), Title: title})
	if err != nil {
		return s.internal(c, "create_failed", err), nil
	}
	return gen.ChatCreateConversation201JSONResponse(toAPIConversation(conv)), nil
}

func (s *Server) ChatGetConversation(ctx context.Context, req gen.ChatGetConversationRequestObject) (gen.ChatGetConversationResponseObject, error) {
	c := ctx.(*gin.Context)
	conv, _, ok := s.ownedConversation(c, req.Id)
	if !ok {
		return notFound(c), nil
	}
	return gen.ChatGetConversation200JSONResponse(toAPIConversation(conv)), nil
}

func (s *Server) ChatUpdateConversation(ctx context.Context, req gen.ChatUpdateConversationRequestObject) (gen.ChatUpdateConversationResponseObject, error) {
	c := ctx.(*gin.Context)
	conv, uid, ok := s.ownedConversation(c, req.Id)
	if !ok {
		return notFound(c), nil
	}
	title, archived := conv.Title, conv.Archived
	if req.Body.Title != nil {
		title = strings.TrimSpace(*req.Body.Title)
	}
	if req.Body.Archived != nil {
		archived = *req.Body.Archived
	}
	if title == "" && req.Body.Title != nil {
		return newProblem(reqID(c), http.StatusBadRequest, "invalid_value", "tiêu đề không được rỗng"), nil
	}
	upd, err := s.Repo.Q.UpdateConversation(c, db.UpdateConversationParams{ID: conv.ID, UserID: uid, Title: title, Archived: archived})
	if err != nil {
		return s.internal(c, "update_failed", err), nil
	}
	return gen.ChatUpdateConversation200JSONResponse(toAPIConversation(upd)), nil
}

func (s *Server) ChatDeleteConversation(ctx context.Context, req gen.ChatDeleteConversationRequestObject) (gen.ChatDeleteConversationResponseObject, error) {
	c := ctx.(*gin.Context)
	n, err := s.Repo.Q.DeleteConversation(c, db.DeleteConversationParams{ID: pgID(req.Id), UserID: sessionUser(c)})
	if err != nil {
		return s.internal(c, "delete_failed", err), nil
	}
	if n == 0 {
		return notFound(c), nil
	}
	return gen.ChatDeleteConversation204Response{}, nil
}

func (s *Server) ChatListMessages(ctx context.Context, req gen.ChatListMessagesRequestObject) (gen.ChatListMessagesResponseObject, error) {
	c := ctx.(*gin.Context)
	conv, _, ok := s.ownedConversation(c, req.Id)
	if !ok {
		return notFound(c), nil
	}
	before := int64(1) << 30
	if cur := strOf(req.Params.Cursor); cur != "" {
		b, err := base64.RawURLEncoding.DecodeString(cur)
		n, err2 := strconv.ParseInt(string(b), 10, 32)
		if err != nil || err2 != nil {
			return newProblem(reqID(c), http.StatusBadRequest, "bad_cursor", "invalid cursor"), nil
		}
		before = n
	}
	lim := limitOf(req.Params.Limit)
	rows, err := s.Repo.Q.ListMessagesPage(c, db.ListMessagesPageParams{ConversationID: conv.ID, BeforeSeq: int32(before), Lim: lim + 1})
	if err != nil {
		return s.internal(c, "query_failed", err), nil
	}
	out := gen.MessagePage{Items: []gen.ChatMessage{}}
	if int32(len(rows)) > lim {
		rows = rows[:lim]
		next := base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(int(rows[len(rows)-1].Seq))))
		out.NextCursor = &next
	}
	for i := len(rows) - 1; i >= 0; i-- { // DESC from DB → ascending for the client
		out.Items = append(out.Items, toAPIMessage(rows[i]))
	}
	return gen.ChatListMessages200JSONResponse(out), nil
}

func (s *Server) ChatForkConversation(ctx context.Context, req gen.ChatForkConversationRequestObject) (gen.ChatForkConversationResponseObject, error) {
	c := ctx.(*gin.Context)
	conv, uid, ok := s.ownedConversation(c, req.Id)
	if !ok {
		return notFound(c), nil
	}
	m, err := s.Repo.Q.GetMessageOwned(c, db.GetMessageOwnedParams{ID: pgID(req.Body.BeforeMessageId), UserID: uid})
	if err != nil || m.ConversationID != conv.ID {
		return newProblem(reqID(c), http.StatusNotFound, "not_found", "message not found"), nil
	}
	if m.Role != db.MessageRoleUser {
		return newProblem(reqID(c), http.StatusBadRequest, "fork_needs_user_message", "chỉ tách nhánh trước một tin của người dùng"), nil
	}
	tx, err := s.Repo.Pool.Begin(c)
	if err != nil {
		return s.internal(c, "fork_failed", err), nil
	}
	defer func() { _ = tx.Rollback(c) }()
	q := s.Repo.Q.WithTx(tx)
	title := conv.Title
	if title != "" {
		title += " (nhánh)"
	}
	nc, err := q.CreateConversation(c, db.CreateConversationParams{UserID: uid, Title: title})
	if err != nil {
		return s.internal(c, "fork_failed", err), nil
	}
	if err := q.CopyMessagesBefore(c, db.CopyMessagesBeforeParams{NewConversationID: nc.ID, ConversationID: conv.ID, BeforeSeq: m.Seq}); err != nil {
		return s.internal(c, "fork_failed", err), nil
	}
	if err := tx.Commit(c); err != nil {
		return s.internal(c, "fork_failed", err), nil
	}
	return gen.ChatForkConversation201JSONResponse(toAPIConversation(nc)), nil
}

func (s *Server) ChatMessageFeedback(ctx context.Context, req gen.ChatMessageFeedbackRequestObject) (gen.ChatMessageFeedbackResponseObject, error) {
	c := ctx.(*gin.Context)
	uid := sessionUser(c)
	m, err := s.Repo.Q.GetMessageOwned(c, db.GetMessageOwnedParams{ID: pgID(req.Id), UserID: uid})
	if err != nil {
		return newProblem(reqID(c), http.StatusNotFound, "not_found", "message not found"), nil
	}
	if err := s.Repo.Q.UpsertFeedback(c, db.UpsertFeedbackParams{MessageID: m.ID, UserID: uid,
		Rating: int16(req.Body.Rating), Comment: strings.TrimSpace(strOf(req.Body.Comment))}); err != nil {
		return s.internal(c, "feedback_failed", err), nil
	}
	return gen.ChatMessageFeedback204Response{}, nil
}
