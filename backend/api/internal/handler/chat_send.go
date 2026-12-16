package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/alpham/api/internal/chat"
	"github.com/alpham/api/internal/grpc/client"
	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/httpx"
	"github.com/alpham/api/internal/middleware"
	"github.com/alpham/api/internal/repository/db"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	chatTurnTimeout = 10 * time.Minute
	sseHeartbeat    = 15 * time.Second
)

type usageJSON struct {
	Input      int32 `json:"input_tokens"`
	Output     int32 `json:"output_tokens"`
	CacheRead  int32 `json:"cache_read_input_tokens"`
	CacheWrite int32 `json:"cache_creation_input_tokens"`
}

func (s *Server) ChatSendMessage(ctx context.Context, req gen.ChatSendMessageRequestObject) (gen.ChatSendMessageResponseObject, error) {
	c := ctx.(*gin.Context)
	if s.Chat == nil {
		return s.unavailable(c, errAnalysisNotConfigured), nil
	}
	conv, uid, ok := s.ownedConversation(c, req.Id)
	if !ok {
		return notFound(c), nil
	}
	text := strings.TrimSpace(req.Body.Text)
	var ids []uuid.UUID
	if req.Body.AttachmentIds != nil {
		ids = *req.Body.AttachmentIds
	}
	if text == "" && len(ids) == 0 {
		return newProblem(reqID(c), http.StatusBadRequest, "empty_message", "tin nhắn rỗng"), nil
	}
	if len(ids) > chat.MaxAttachmentsPerMessage {
		return newProblem(reqID(c), http.StatusBadRequest, "too_many_attachments", "tối đa 5 tệp mỗi tin"), nil
	}
	effort := "low"
	if req.Body.Effort != nil {
		effort = string(*req.Body.Effort)
	}
	sctx, release, started := s.Streams.Start(c.Request.Context(), req.Id.String())
	if !started {
		return newProblem(reqID(c), http.StatusConflict, "busy", "hội thoại đang trả lời"), nil
	}
	fail := func(p problemResp) (gen.ChatSendMessageResponseObject, error) { release(); return p, nil }

	atts := make([]db.ChatAttachment, 0, len(ids))
	var newBytes int64
	for _, id := range ids {
		a, err := s.Repo.Q.GetAttachmentOwned(c, db.GetAttachmentOwnedParams{ID: pgID(id), UserID: uid})
		if err != nil {
			return fail(newProblem(reqID(c), http.StatusNotFound, "attachment_not_found", "không tìm thấy tệp đính kèm"))
		}
		if a.ConversationID.Valid && a.ConversationID != conv.ID {
			return fail(newProblem(reqID(c), http.StatusBadRequest, "attachment_in_use", "tệp đã thuộc hội thoại khác"))
		}
		if !a.ConversationID.Valid {
			newBytes += a.Size
		}
		atts = append(atts, a)
	}
	used, err := s.Repo.Q.ConversationAttachmentBytes(c, conv.ID)
	if err != nil {
		return fail(s.internal(c, "query_failed", err))
	}
	if used+newBytes > chat.MaxConversationAttachmentBytes {
		return fail(newProblem(reqID(c), http.StatusRequestEntityTooLarge, "attachment_budget", "hội thoại đã quá 20MB tệp đính kèm, hãy mở hội thoại mới"))
	}
	rows, err := s.Repo.Q.ListAllMessages(c, conv.ID)
	if err != nil {
		return fail(s.internal(c, "query_failed", err))
	}
	load := s.loadAttachment(c, uid)
	history, err := chat.BuildHistory(rows, load)
	if err != nil {
		return fail(s.internal(c, "history_failed", err))
	}
	stored := chat.StoredUserContent(text, atts)
	userContent, err := chat.HydrateUserContent(stored, load)
	if err != nil {
		return fail(s.internal(c, "history_failed", err))
	}
	seq, err := s.Repo.Q.NextMessageSeq(c, conv.ID)
	if err != nil {
		return fail(s.internal(c, "query_failed", err))
	}
	if _, err := s.Repo.Q.InsertMessage(c, db.InsertMessageParams{ConversationID: conv.ID, Seq: seq, Role: db.MessageRoleUser,
		Content: stored, Ui: chat.UserParts(text, atts), Usage: []byte("{}")}); err != nil {
		return fail(s.internal(c, "insert_failed", err))
	}
	for _, a := range atts {
		_ = s.Repo.Q.BindAttachment(c, db.BindAttachmentParams{ID: a.ID, UserID: uid, ConversationID: conv.ID})
	}
	fallback := chat.FallbackTitle(text, atts)
	needTitle := conv.Title == "" && fallback != ""
	if needTitle {
		_ = s.Repo.Q.ReplaceConversationTitle(c, db.ReplaceConversationTitleParams{ID: conv.ID, Expected: "", Title: fallback})
	}
	_ = s.Repo.Q.TouchConversation(c, conv.ID)

	sess, _ := middleware.CurrentSession(c)
	octx, cancel := context.WithTimeout(sctx, chatTurnTimeout)
	octx = client.WithIdentity(octx, sess.UserID, sess.Role, reqID(c))
	r := &chatSSE{s: s, ctx: octx, convID: conv.ID, userID: uid, reqID: reqID(c),
		needTitle: needTitle, fallbackTitle: fallback, titleSeed: text,
		release: func() { cancel(); release() }}
	stream, err := s.Chat.ChatStream(octx, &alphamv1.ChatStreamRequest{ConversationId: req.Id.String(),
		HistoryJson: string(history), UserContentJson: string(userContent), Effort: effort})
	if err != nil {
		r.persistInterrupted(&chat.Parts{}, true)
		r.release()
		return s.unavailable(c, err), nil
	}
	r.stream = stream
	return r, nil
}

func (s *Server) ChatCancel(ctx context.Context, req gen.ChatCancelRequestObject) (gen.ChatCancelResponseObject, error) {
	c := ctx.(*gin.Context)
	if _, _, ok := s.ownedConversation(c, req.Id); !ok {
		return notFound(c), nil
	}
	s.Streams.Cancel(req.Id.String())
	return gen.ChatCancel204Response{}, nil
}

type chatSSE struct {
	s             *Server
	ctx           context.Context
	stream        grpc.ServerStreamingClient[alphamv1.ChatEvent]
	release       func()
	convID        pgtype.UUID
	userID        pgtype.UUID
	reqID         string
	needTitle     bool
	fallbackTitle string
	titleSeed     string
}

type recvResult struct {
	ev  *alphamv1.ChatEvent
	err error
}

func (r *chatSSE) VisitChatSendMessageResponse(w http.ResponseWriter) error {
	defer r.release()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	ch := make(chan recvResult)
	go func() {
		for {
			ev, err := r.stream.Recv()
			select {
			case ch <- recvResult{ev, err}:
			case <-r.ctx.Done():
				return
			}
			if err != nil {
				return
			}
		}
	}()
	parts := &chat.Parts{}
	tick := time.NewTicker(sseHeartbeat)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			_, _ = io.WriteString(w, ": ping\n\n")
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		case <-r.ctx.Done():
			r.persistInterrupted(parts, false)
			return nil
		case res := <-ch:
			if res.err != nil {
				if !errors.Is(res.err, io.EOF) {
					r.s.Log.Error("chat stream failed", "request_id", r.reqID, "err", res.err)
				}
				// analysis already sent a notice for "no key"; add a generic one only for other failures
				r.persistInterrupted(parts, status.Code(res.err) != codes.ResourceExhausted)
				writeEvent(w, "error", r.streamProblem(res.err))
				return nil
			}
			switch e := res.ev.Event.(type) {
			case *alphamv1.ChatEvent_Token:
				parts.Token(e.Token.Text)
				writeEvent(w, "token", map[string]string{"text": e.Token.Text})
			case *alphamv1.ChatEvent_ToolStep:
				st := chat.ToolStep{ID: e.ToolStep.Id, Name: e.ToolStep.Name, Label: e.ToolStep.Label, Status: e.ToolStep.Status, Ms: e.ToolStep.Ms}
				parts.ToolStep(st)
				writeEvent(w, "tool_step", st)
			case *alphamv1.ChatEvent_Block:
				if !json.Valid([]byte(e.Block.PayloadJson)) {
					r.s.Log.Error("invalid block payload", "request_id", r.reqID, "type", e.Block.Type)
					continue
				}
				b := chat.Block{ID: e.Block.Id, Type: e.Block.Type, V: e.Block.V, Payload: json.RawMessage(e.Block.PayloadJson)}
				parts.Block(b)
				writeEvent(w, "block", b)
			case *alphamv1.ChatEvent_Done:
				id, usage, err := r.persistDone(parts, e.Done)
				if err != nil {
					r.s.Log.Error("persist turn failed", "request_id", r.reqID, "err", err)
					writeEvent(w, "error", newProblem(r.reqID, http.StatusInternalServerError, "persist_failed", "internal error").p)
					return nil
				}
				writeEvent(w, "done", map[string]any{"message_id": id, "usage": usage})
				if r.needTitle {
					go r.s.suggestTitle(r.convID, r.userID, r.fallbackTitle, r.titleSeed)
				}
				return nil
			}
		}
	}
}

func (r *chatSSE) streamProblem(err error) httpx.Problem {
	if status.Code(err) == codes.ResourceExhausted {
		return newProblem(r.reqID, http.StatusServiceUnavailable, "llm_unavailable", "AI tạm thời quá tải, thử lại sau").p
	}
	return newProblem(r.reqID, http.StatusBadGateway, "stream_failed", "stream interrupted").p
}

func bg() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}

func (r *chatSSE) insertAssistant(ctx context.Context, content, ui []byte, model string, usage []byte, key pgtype.UUID, interrupted bool) (db.Message, error) {
	seq, err := r.s.Repo.Q.NextMessageSeq(ctx, r.convID)
	if err != nil {
		return db.Message{}, err
	}
	m, err := r.s.Repo.Q.InsertMessage(ctx, db.InsertMessageParams{ConversationID: r.convID, Seq: seq, Role: db.MessageRoleAssistant,
		Content: content, Ui: ui, Model: model, Usage: usage, KeyID: key, Interrupted: interrupted})
	if err == nil {
		_ = r.s.Repo.Q.TouchConversation(ctx, r.convID)
	}
	return m, err
}

// persistInterrupted keeps the history valid (user row is always followed by an assistant row).
func (r *chatSSE) persistInterrupted(parts *chat.Parts, failed bool) {
	ctx, cancel := bg()
	defer cancel()
	if failed {
		parts.Notice("failed", "Không trả lời được · mã yêu cầu "+r.reqID)
	}
	if _, err := r.insertAssistant(ctx, chat.InterruptedTurn(parts.Text()), parts.JSON(), "", []byte("{}"), pgtype.UUID{}, true); err != nil {
		r.s.Log.Error("persist interrupted turn failed", "request_id", r.reqID, "err", err)
	}
}

func (r *chatSSE) persistDone(parts *chat.Parts, d *alphamv1.DoneEvent) (string, usageJSON, error) {
	ctx, cancel := bg()
	defer cancel()
	var turn []json.RawMessage
	if err := json.Unmarshal([]byte(d.TurnMessagesJson), &turn); err != nil || len(turn) == 0 {
		return "", usageJSON{}, errors.New("done: turn_messages_json must be a non-empty array")
	}
	var u usageJSON
	_ = json.Unmarshal([]byte(d.UsageJson), &u)
	var key pgtype.UUID
	_ = key.Scan(d.KeyId)
	usage := []byte(d.UsageJson)
	if !json.Valid(usage) {
		usage = []byte("{}")
	}
	m, err := r.insertAssistant(ctx, []byte(d.TurnMessagesJson), parts.JSON(), d.Model, usage, key, false)
	if err != nil {
		return "", u, err
	}
	if err := r.s.Repo.Q.InsertLLMUsage(ctx, db.InsertLLMUsageParams{KeyID: key, UserID: r.userID, Feature: "chat", Model: d.Model,
		InputTokens: u.Input, OutputTokens: u.Output, CacheReadTokens: u.CacheRead, CacheWriteTokens: u.CacheWrite}); err != nil {
		r.s.Log.Error("record usage failed", "request_id", r.reqID, "err", err)
	}
	return uuid.UUID(m.ID.Bytes).String(), u, nil
}

// suggestTitle replaces the fallback title with a model-written one; failures keep the fallback.
func (s *Server) suggestTitle(convID, userID pgtype.UUID, fallback, seed string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := s.Chat.SuggestTitle(ctx, &alphamv1.SuggestTitleRequest{Text: seed})
	if err != nil || strings.TrimSpace(res.Title) == "" {
		return
	}
	_ = s.Repo.Q.ReplaceConversationTitle(ctx, db.ReplaceConversationTitleParams{ID: convID, Expected: fallback, Title: strings.TrimSpace(res.Title)})
	var u usageJSON
	_ = json.Unmarshal([]byte(res.UsageJson), &u)
	var key pgtype.UUID
	_ = key.Scan(res.KeyId)
	_ = s.Repo.Q.InsertLLMUsage(ctx, db.InsertLLMUsageParams{KeyID: key, UserID: userID, Feature: "title", Model: res.Model,
		InputTokens: u.Input, OutputTokens: u.Output, CacheReadTokens: u.CacheRead, CacheWriteTokens: u.CacheWrite})
}
