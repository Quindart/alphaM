package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/repository/db"
	"github.com/alpham/api/internal/service"
	"github.com/jackc/pgx/v5/pgtype"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type serviceNewKey = service.NewKey

type scriptStream struct {
	grpc.ClientStream
	events []*alphamv1.ChatEvent
	err    error
}

func (s *scriptStream) Recv() (*alphamv1.ChatEvent, error) {
	if len(s.events) == 0 {
		if s.err != nil {
			return nil, s.err
		}
		return nil, io.EOF
	}
	e := s.events[0]
	s.events = s.events[1:]
	return e, nil
}

func tok(t string) *alphamv1.ChatEvent {
	return &alphamv1.ChatEvent{Event: &alphamv1.ChatEvent_Token{Token: &alphamv1.TokenEvent{Text: t}}}
}
func step(id, st string) *alphamv1.ChatEvent {
	return &alphamv1.ChatEvent{Event: &alphamv1.ChatEvent_ToolStep{ToolStep: &alphamv1.ToolStepEvent{Id: id, Name: "calculator", Label: "Đang tính toán", Status: st}}}
}
func blk() *alphamv1.ChatEvent {
	return &alphamv1.ChatEvent{Event: &alphamv1.ChatEvent_Block{Block: &alphamv1.BlockEvent{Id: "b1", Type: "chart", V: 1, PayloadJson: `{"kind":"bar"}`}}}
}
func done(keyID string) *alphamv1.ChatEvent {
	return &alphamv1.ChatEvent{Event: &alphamv1.ChatEvent_Done{Done: &alphamv1.DoneEvent{
		TurnMessagesJson: `[{"role":"system","content":"t"},{"role":"assistant","content":[{"type":"text","text":"Xin chào"}]}]`,
		UsageJson:        `{"input_tokens":10,"output_tokens":5,"cache_read_input_tokens":2,"cache_creation_input_tokens":0}`,
		KeyId:            keyID, Model: "claude-opus-5-5", StopReason: "end_turn"}}}
}

func TestSendMessageStreamsAndPersists(t *testing.T) {
	e := newEnv(t)
	joe := e.login(t, "s1", "joe@x.com")
	e.remember("joe", joe)
	keys, err := e.s.Keys.Create(context.Background(), "", []serviceNewKey{{Key: testKeyA}})
	if err != nil {
		t.Fatal(err)
	}
	keyID := uuidOf(keys[0].ID)
	var gotReq []*alphamv1.ChatStreamRequest
	e.s.Chat = &fakeChat{stream: func(_ context.Context, in *alphamv1.ChatStreamRequest) (grpc.ServerStreamingClient[alphamv1.ChatEvent], error) {
		gotReq = append(gotReq, in)
		return &scriptStream{events: []*alphamv1.ChatEvent{tok("Xin "), step("t1", "running"), step("t1", "done"), blk(), tok("chào"), done(keyID)}}, nil
	}}
	id := createConv(t, e, "joe", `{}`)
	w := e.call("POST", "/api/v1/chat/conversations/"+id+"/messages", joe, `{"text":"chào bot"}`)
	body := w.Body.String()
	if w.Code != 200 || w.Header().Get("Content-Type") != "text/event-stream" {
		t.Fatalf("sse: %d %s", w.Code, body)
	}
	for _, want := range []string{"event: token\ndata: {\"text\":\"Xin \"}", "event: tool_step\n", "event: block\ndata: {\"id\":\"b1\",\"type\":\"chart\",\"v\":1,\"payload\":{\"kind\":\"bar\"}}", "event: done\ndata: {\"message_id\":\""} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
	var conv pgtype.UUID
	_ = conv.Scan(id)
	rows, _ := e.s.Repo.Q.ListAllMessages(context.Background(), conv)
	if len(rows) != 2 || rows[0].Role != db.MessageRoleUser || rows[1].Role != db.MessageRoleAssistant || rows[1].Interrupted {
		t.Fatalf("rows: %+v", rows)
	}
	var parts []map[string]any
	_ = json.Unmarshal(rows[1].Ui, &parts)
	if len(parts) != 4 || parts[0]["md"] != "Xin " || parts[1]["kind"] != "tools" || parts[2]["kind"] != "block" || parts[3]["md"] != "chào" {
		t.Fatalf("ui: %s", rows[1].Ui)
	}
	if uuidOf(rows[1].KeyID) != keyID || rows[1].Model != "claude-opus-5-5" {
		t.Fatalf("assistant meta: %+v", rows[1])
	}
	views, _ := e.s.Keys.List(context.Background())
	if views[0].RequestsToday != 1 || views[0].TokensToday != 17 {
		t.Fatalf("usage: %+v", views[0])
	}
	// second turn replays the first one unchanged
	_ = e.call("POST", "/api/v1/chat/conversations/"+id+"/messages", joe, `{"text":"tiếp"}`)
	if len(gotReq) != 2 || !strings.Contains(gotReq[1].HistoryJson, `"text":"Xin chào"`) || !strings.Contains(gotReq[1].HistoryJson, `"role":"system"`) {
		t.Fatalf("history: %+v", gotReq)
	}
	if gotReq[0].Effort != "low" || !strings.Contains(gotReq[0].UserContentJson, "chào bot") {
		t.Fatalf("request: %+v", gotReq[0])
	}
}

func TestSendMessageErrorPersistsInterrupted(t *testing.T) {
	e := newEnv(t)
	joe := e.login(t, "s1", "joe@x.com")
	e.remember("joe", joe)
	e.s.Chat = &fakeChat{stream: func(context.Context, *alphamv1.ChatStreamRequest) (grpc.ServerStreamingClient[alphamv1.ChatEvent], error) {
		return &scriptStream{events: []*alphamv1.ChatEvent{tok("một phần")}, err: status.Error(codes.ResourceExhausted, "secret-internal")}, nil
	}}
	id := createConv(t, e, "joe", `{}`)
	w := e.call("POST", "/api/v1/chat/conversations/"+id+"/messages", joe, `{"text":"hi"}`)
	body := w.Body.String()
	if !strings.Contains(body, "event: error\n") || !strings.Contains(body, `"code":"llm_unavailable"`) || strings.Contains(body, "secret-internal") {
		t.Fatalf("body: %s", body)
	}
	var conv pgtype.UUID
	_ = conv.Scan(id)
	rows, _ := e.s.Repo.Q.ListAllMessages(context.Background(), conv)
	if len(rows) != 2 || !rows[1].Interrupted || !strings.Contains(string(rows[1].Content), "một phần") {
		t.Fatalf("interrupted row: %+v", rows)
	}
	if strings.Count(string(rows[1].Ui), `"type":"notice"`) != 0 {
		t.Fatalf("no generic failed notice on llm_unavailable: %s", rows[1].Ui)
	}
}

func TestSendMessageGuards(t *testing.T) {
	e := newEnv(t)
	joe := e.login(t, "s1", "joe@x.com")
	ann := e.login(t, "s2", "ann@x.com")
	e.remember("joe", joe)
	e.s.Chat = &fakeChat{stream: func(context.Context, *alphamv1.ChatStreamRequest) (grpc.ServerStreamingClient[alphamv1.ChatEvent], error) {
		return nil, errors.New("unused")
	}}
	id := createConv(t, e, "joe", `{}`)
	if w := e.call("POST", "/api/v1/chat/conversations/"+id+"/messages", ann, `{"text":"hi"}`); w.Code != 404 {
		t.Fatalf("other user: %d", w.Code)
	}
	if w := e.call("POST", "/api/v1/chat/conversations/"+id+"/messages", joe, `{"text":"   "}`); w.Code != 400 {
		t.Fatalf("empty: %d", w.Code)
	}
	_, release, _ := e.s.Streams.Start(context.Background(), id)
	if w := e.call("POST", "/api/v1/chat/conversations/"+id+"/messages", joe, `{"text":"hi"}`); w.Code != 409 {
		t.Fatalf("busy: %d", w.Code)
	}
	if w := e.call("POST", "/api/v1/chat/conversations/"+id+"/cancel", joe, ""); w.Code != 204 {
		t.Fatalf("cancel: %d", w.Code)
	}
	release()
}

func TestSendMessageHydratesAttachments(t *testing.T) {
	e := newEnv(t)
	joe := e.login(t, "s1", "joe@x.com")
	e.remember("joe", joe)
	var got *alphamv1.ChatStreamRequest
	e.s.Chat = &fakeChat{stream: func(_ context.Context, in *alphamv1.ChatStreamRequest) (grpc.ServerStreamingClient[alphamv1.ChatEvent], error) {
		got = in
		return &scriptStream{events: []*alphamv1.ChatEvent{done("")}}, nil
	}}
	up := e.upload(t, joe, "a.png", tinyPNG)
	var a struct{ Id string }
	_ = json.Unmarshal(up.Body.Bytes(), &a)
	id := createConv(t, e, "joe", `{}`)
	w := e.call("POST", "/api/v1/chat/conversations/"+id+"/messages", joe, `{"text":"xem ảnh","attachment_ids":["`+a.Id+`"]}`)
	if w.Code != 200 || got == nil || !strings.Contains(got.UserContentJson, `"type":"image"`) {
		t.Fatalf("hydrate: %d %+v", w.Code, got)
	}
	var conv pgtype.UUID
	_ = conv.Scan(id)
	rows, _ := e.s.Repo.Q.ListAllMessages(context.Background(), conv)
	if strings.Contains(string(rows[0].Content), "base64") || !strings.Contains(string(rows[0].Content), "alpham_attachment") {
		t.Fatalf("stored user content: %s", rows[0].Content)
	}
}
