package handler

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type fakeStream struct {
	grpc.ClientStream
	chunks []*alphamv1.StreamDemoChunk
}

func (f *fakeStream) Recv() (*alphamv1.StreamDemoChunk, error) {
	if len(f.chunks) == 0 {
		return nil, io.EOF
	}
	c := f.chunks[0]
	f.chunks = f.chunks[1:]
	return c, nil
}

type fakeAnalysis struct{ gotMD metadata.MD }

func (f *fakeAnalysis) Ping(ctx context.Context, in *alphamv1.PingRequest, _ ...grpc.CallOption) (*alphamv1.PingResponse, error) {
	f.gotMD, _ = metadata.FromOutgoingContext(ctx)
	return &alphamv1.PingResponse{Message: in.Message, Service: "analysis", ServerTime: timestamppb.New(time.Unix(1700000000, 0))}, nil
}

func (f *fakeAnalysis) StreamDemo(ctx context.Context, _ *alphamv1.StreamDemoRequest, _ ...grpc.CallOption) (grpc.ServerStreamingClient[alphamv1.StreamDemoChunk], error) {
	return &fakeStream{chunks: []*alphamv1.StreamDemoChunk{{Text: "xin "}, {Text: "chào"}, {Done: true}}}, nil
}

func TestPingAnalysisAdminOnlyAndForwardsIdentity(t *testing.T) {
	e := newEnv(t)
	fa := &fakeAnalysis{}
	e.s.Analysis = fa
	admin := e.login(t, "a1", "boss@x.com")
	joe := e.login(t, "s1", "joe@x.com")
	if w := e.call("GET", "/api/v1/system/ping-analysis", joe, ""); w.Code != 403 {
		t.Fatalf("user: %d", w.Code)
	}
	w := e.call("GET", "/api/v1/system/ping-analysis", admin, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"service":"analysis"`) {
		t.Fatalf("ping: %d %s", w.Code, w.Body)
	}
	if fa.gotMD.Get("x-user-role")[0] != "admin" || fa.gotMD.Get("x-request-id")[0] == "" {
		t.Fatalf("metadata not forwarded: %v", fa.gotMD)
	}
}

func TestDemoStreamSSE(t *testing.T) {
	e := newEnv(t)
	e.s.Analysis = &fakeAnalysis{}
	joe := e.login(t, "s1", "joe@x.com")
	w := e.call("GET", "/api/v1/chat/demo/stream?prompt=hi", joe, "")
	body := w.Body.String()
	if w.Code != 200 || w.Header().Get("Content-Type") != "text/event-stream" {
		t.Fatalf("sse: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	want := "event: token\ndata: {\"text\":\"xin \"}\n\nevent: token\ndata: {\"text\":\"chào\"}\n\nevent: done\ndata: {}\n\n"
	if body != want {
		t.Fatalf("body:\n%q\nwant:\n%q", body, want)
	}
}

type failingAnalysis struct{ fakeAnalysis }

type failStream struct {
	grpc.ClientStream
	n int
}

func (f *failStream) Recv() (*alphamv1.StreamDemoChunk, error) {
	if f.n == 0 {
		f.n++
		return &alphamv1.StreamDemoChunk{Text: "a"}, nil
	}
	return nil, errors.New("secret-internal-detail")
}

func (failingAnalysis) StreamDemo(context.Context, *alphamv1.StreamDemoRequest, ...grpc.CallOption) (grpc.ServerStreamingClient[alphamv1.StreamDemoChunk], error) {
	return &failStream{}, nil
}

func TestDemoStreamErrorAfterFirstEventDoesNotLeak(t *testing.T) {
	e := newEnv(t)
	e.s.Analysis = &failingAnalysis{}
	joe := e.login(t, "s1", "joe@x.com")
	w := e.call("GET", "/api/v1/chat/demo/stream?prompt=hi", joe, "")
	body := w.Body.String()
	if w.Code != 200 || !strings.HasPrefix(body, "event: token\ndata: {\"text\":\"a\"}\n\nevent: error\n") ||
		strings.Contains(body, "secret-internal-detail") {
		t.Fatalf("%d %q", w.Code, body)
	}
}
