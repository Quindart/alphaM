package handler

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"google.golang.org/grpc"
)

const testKeyA = "sk-ant-api03-AAAAAAAAAAAAAAAAAAAAa1F3"
const testKeyB = "sk-ant-api03-BBBBBBBBBBBBBBBBBBBB9kQ2"

// fakeChat implements alphamv1.ChatServiceClient; tests override the funcs they need.
type fakeChat struct {
	test   func(*alphamv1.TestLLMKeyRequest) *alphamv1.TestLLMKeyResponse
	stream func(context.Context, *alphamv1.ChatStreamRequest) (grpc.ServerStreamingClient[alphamv1.ChatEvent], error)
	title  func(*alphamv1.SuggestTitleRequest) (*alphamv1.SuggestTitleResponse, error)
}

func (f *fakeChat) ChatStream(ctx context.Context, in *alphamv1.ChatStreamRequest, _ ...grpc.CallOption) (grpc.ServerStreamingClient[alphamv1.ChatEvent], error) {
	return f.stream(ctx, in)
}
func (f *fakeChat) TestLLMKey(_ context.Context, in *alphamv1.TestLLMKeyRequest, _ ...grpc.CallOption) (*alphamv1.TestLLMKeyResponse, error) {
	return f.test(in), nil
}
func (f *fakeChat) SuggestTitle(_ context.Context, in *alphamv1.SuggestTitleRequest, _ ...grpc.CallOption) (*alphamv1.SuggestTitleResponse, error) {
	if f.title == nil {
		return &alphamv1.SuggestTitleResponse{Title: "Tiêu đề"}, nil
	}
	return f.title(in)
}

func TestLLMKeysAdminFlow(t *testing.T) {
	e := newEnv(t)
	var tested string
	e.s.Chat = &fakeChat{test: func(in *alphamv1.TestLLMKeyRequest) *alphamv1.TestLLMKeyResponse {
		tested = in.ApiKey
		return &alphamv1.TestLLMKeyResponse{Ok: true, Status: "ok"}
	}}
	admin := e.login(t, "a1", "boss@x.com")
	joe := e.login(t, "s1", "joe@x.com")

	if w := e.call("GET", "/api/v1/admin/llm-keys", joe, ""); w.Code != 403 {
		t.Fatalf("user list: %d", w.Code)
	}
	if w := e.call("POST", "/api/v1/admin/llm-keys", admin, `{"keys":[{"key":"sk-bad-format-xxxxxxxxxxxx"}]}`); w.Code != 400 {
		t.Fatalf("bad format: %d %s", w.Code, w.Body)
	}
	w := e.call("POST", "/api/v1/admin/llm-keys", admin, `{"keys":[{"label":"Chính","key":"`+testKeyA+`"},{"key":"`+testKeyB+`"}]}`)
	if w.Code != 201 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	var list struct {
		Items []struct {
			Id, Label, Last4, Status string
			Priority                 int
		}
	}
	_ = json.Unmarshal(w.Body.Bytes(), &list)
	if len(list.Items) != 2 || list.Items[0].Last4 != "a1F3" || list.Items[1].Label != "Khóa 2" {
		t.Fatalf("created: %s", w.Body)
	}
	w = e.call("GET", "/api/v1/admin/llm-keys", admin, "")
	if w.Code != 200 || strings.Contains(w.Body.String(), testKeyA) || strings.Contains(w.Body.String(), "ciphertext") {
		t.Fatalf("list leaks key: %d %s", w.Code, w.Body)
	}
	a, b := list.Items[0].Id, list.Items[1].Id
	if w := e.call("PATCH", "/api/v1/admin/llm-keys/"+a, admin, `{"label":"Chính 2","enabled":false}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"enabled":false`) {
		t.Fatalf("patch: %d %s", w.Code, w.Body)
	}
	if w := e.call("PUT", "/api/v1/admin/llm-keys/order", admin, `{"ids":["`+a+`"]}`); w.Code != 400 {
		t.Fatalf("partial reorder: %d", w.Code)
	}
	if w := e.call("PUT", "/api/v1/admin/llm-keys/order", admin, `{"ids":["`+b+`","`+a+`"]}`); w.Code != 204 {
		t.Fatalf("reorder: %d %s", w.Code, w.Body)
	}
	if w := e.call("POST", "/api/v1/admin/llm-keys/test", admin, `{"id":"`+b+`"}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"ok":true`) || tested != testKeyB {
		t.Fatalf("test stored: %d %s (%q)", w.Code, w.Body, tested)
	}
	if w := e.call("POST", "/api/v1/admin/llm-keys/test", admin, `{"key":"`+testKeyA+`"}`); w.Code != 200 || tested != testKeyA {
		t.Fatalf("test draft: %d", w.Code)
	}
	if w := e.call("POST", "/api/v1/admin/llm-keys/test", admin, `{}`); w.Code != 400 {
		t.Fatalf("test empty: %d", w.Code)
	}
	if w := e.call("DELETE", "/api/v1/admin/llm-keys/"+a, admin, ""); w.Code != 204 {
		t.Fatalf("delete: %d", w.Code)
	}
	if w := e.call("DELETE", "/api/v1/admin/llm-keys/"+a, admin, ""); w.Code != 404 {
		t.Fatalf("delete again: %d", w.Code)
	}
	w = e.call("GET", "/api/v1/admin/audit-logs", admin, "")
	if strings.Contains(w.Body.String(), testKeyA) || strings.Contains(w.Body.String(), testKeyB) || !strings.Contains(w.Body.String(), "llm_key.create") {
		t.Fatalf("audit: %s", w.Body)
	}
}

func TestLLMKeysNotConfigured(t *testing.T) {
	e := newEnv(t)
	e.s.Keys.Box = nil
	admin := e.login(t, "a1", "boss@x.com")
	if w := e.call("GET", "/api/v1/admin/llm-keys", admin, ""); w.Code != 503 {
		t.Fatalf("no master key: %d", w.Code)
	}
}
