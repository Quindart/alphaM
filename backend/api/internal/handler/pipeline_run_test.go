package handler

import (
	"context"
	"encoding/json"
	"io"
	"regexp"
	"strings"
	"testing"
	"time"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type pipeStream struct {
	grpc.ClientStream
	events []*alphamv1.PipelineEvent
	err    error
}

func (s *pipeStream) Recv() (*alphamv1.PipelineEvent, error) {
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

func TestRunPipelineStreamsAndRecords(t *testing.T) {
	e := newEnv(t)
	var gotReq *alphamv1.RunPipelineRequest
	e.s.Pipelines = &fakePipelines{run: func(_ context.Context, in *alphamv1.RunPipelineRequest) (grpc.ServerStreamingClient[alphamv1.PipelineEvent], error) {
		gotReq = in
		return &pipeStream{events: []*alphamv1.PipelineEvent{
			{Event: &alphamv1.PipelineEvent_NodeStarted{NodeStarted: &alphamv1.NodeStartedEvent{NodeId: "o"}}},
			{Event: &alphamv1.PipelineEvent_NodeFinished{NodeFinished: &alphamv1.NodeFinishedEvent{NodeId: "o", Status: "ok", Ms: 5, Rows: 1, PreviewJson: `{"text":"hi"}`}}},
			{Event: &alphamv1.PipelineEvent_Output{Output: &alphamv1.PipelineOutputEvent{NodeId: "o", BlockJson: `{"id":"b1","type":"text","v":1,"payload":{"md":"hi"}}`}}},
			{Event: &alphamv1.PipelineEvent_Done{Done: &alphamv1.PipelineDoneEvent{Status: "ok", NodesJson: `{"o":{"status":"ok","ms":5,"rows":1,"error":""}}`}}},
		}}, nil
	}}
	admin := e.login(t, "a1", "boss@x.com")
	w := e.call("POST", "/api/v1/admin/pipelines", admin, `{"slug":"brief","title":"Bản tin","graph":{"nodes":[{"id":"o","type":"out_text"}],"edges":[]}}`)
	var p struct{ Id string }
	_ = json.Unmarshal(w.Body.Bytes(), &p)

	w = e.call("POST", "/api/v1/admin/pipelines/"+p.Id+"/run", admin, `{"params":{"symbol":"HPG"}}`)
	body := w.Body.String()
	if w.Code != 200 || w.Header().Get("Content-Type") != "text/event-stream" {
		t.Fatalf("sse: %d %s", w.Code, body)
	}
	for _, want := range []string{"event: run\ndata: {\"run_id\":\"", "event: node_started\ndata: {\"node_id\":\"o\"}",
		"event: node_finished\ndata: {\"node_id\":\"o\",\"status\":\"ok\",\"ms\":5,\"rows\":1,\"preview\":{\"text\":\"hi\"},\"error\":\"\"}",
		"event: output\ndata: {\"node_id\":\"o\",\"block\":{\"id\":\"b1\"", "event: done\ndata: {\"status\":\"ok\"}"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
	if gotReq.Trigger != "manual" || gotReq.ParamsJson != `{"symbol":"HPG"}` || !strings.Contains(gotReq.GraphJson, "out_text") {
		t.Fatalf("request: %+v", gotReq)
	}
	w = e.call("GET", "/api/v1/admin/pipelines/"+p.Id+"/runs", admin, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"ok"`) || !strings.Contains(w.Body.String(), `"symbol":"HPG"`) {
		t.Fatalf("runs: %d %s", w.Code, w.Body)
	}
}

type blockingStream struct {
	grpc.ClientStream
	ctx context.Context
}

func (s *blockingStream) Recv() (*alphamv1.PipelineEvent, error) {
	<-s.ctx.Done()
	return nil, status.Error(codes.Canceled, "context canceled")
}

func TestPipelineRunCancelMarksCancelled(t *testing.T) {
	e := newEnv(t)
	e.s.Pipelines = &fakePipelines{run: func(ctx context.Context, _ *alphamv1.RunPipelineRequest) (grpc.ServerStreamingClient[alphamv1.PipelineEvent], error) {
		return &blockingStream{ctx: ctx}, nil
	}}
	admin := e.login(t, "a1", "boss@x.com")
	w := e.call("POST", "/api/v1/admin/pipelines", admin, `{"slug":"brief","title":"Bản tin","graph":{"nodes":[{"id":"o","type":"out_text"}],"edges":[]}}`)
	var p struct{ Id string }
	_ = json.Unmarshal(w.Body.Bytes(), &p)

	bodyCh := make(chan string, 1)
	go func() { bodyCh <- e.call("POST", "/api/v1/admin/pipelines/"+p.Id+"/run", admin, `{}`).Body.String() }()

	var runID string
	deadline := time.Now().Add(5 * time.Second)
	for runID == "" && time.Now().Before(deadline) {
		rw := e.call("GET", "/api/v1/admin/pipelines/"+p.Id+"/runs", admin, "")
		var list struct {
			Items []struct{ Id, Status string }
		}
		_ = json.Unmarshal(rw.Body.Bytes(), &list)
		if len(list.Items) > 0 && list.Items[0].Status == "running" {
			runID = list.Items[0].Id
		} else {
			time.Sleep(10 * time.Millisecond)
		}
	}
	if runID == "" {
		t.Fatal("run never started")
	}
	if w := e.call("POST", "/api/v1/admin/pipelines/runs/"+runID+"/cancel", admin, ""); w.Code != 204 {
		t.Fatalf("cancel: %d %s", w.Code, w.Body)
	}
	var body string
	select {
	case body = <-bodyCh:
	case <-time.After(5 * time.Second):
		t.Fatal("run did not end after cancel")
	}
	if !regexp.MustCompile(`event: run\ndata: \{"run_id":"`+runID).MatchString(body) || !strings.Contains(body, "event: error\n") {
		t.Fatalf("sse body: %s", body)
	}
	var status string
	for i := 0; i < 100 && status != "cancelled"; i++ {
		rw := e.call("GET", "/api/v1/admin/pipelines/"+p.Id+"/runs", admin, "")
		var list struct{ Items []struct{ Status string } }
		_ = json.Unmarshal(rw.Body.Bytes(), &list)
		status = list.Items[0].Status
		time.Sleep(10 * time.Millisecond)
	}
	if status != "cancelled" {
		t.Fatalf("run status = %q, want cancelled", status)
	}
}

func TestRunPipelineStreamErrorMarksRun(t *testing.T) {
	e := newEnv(t)
	e.s.Pipelines = &fakePipelines{run: func(context.Context, *alphamv1.RunPipelineRequest) (grpc.ServerStreamingClient[alphamv1.PipelineEvent], error) {
		return &pipeStream{err: io.ErrUnexpectedEOF}, nil
	}}
	admin := e.login(t, "a1", "boss@x.com")
	w := e.call("POST", "/api/v1/admin/pipelines", admin, `{"slug":"brief","title":"Bản tin","graph":{"nodes":[{"id":"o","type":"out_text"}],"edges":[]}}`)
	var p struct{ Id string }
	_ = json.Unmarshal(w.Body.Bytes(), &p)
	w = e.call("POST", "/api/v1/admin/pipelines/"+p.Id+"/run", admin, `{}`)
	if !strings.Contains(w.Body.String(), "event: error\n") {
		t.Fatalf("error event: %s", w.Body)
	}
	w = e.call("GET", "/api/v1/admin/pipelines/"+p.Id+"/runs", admin, "")
	if !strings.Contains(w.Body.String(), `"status":"error"`) {
		t.Fatalf("run status: %s", w.Body)
	}
	if w := e.call("POST", "/api/v1/admin/pipelines/runs/00000000-0000-0000-0000-000000000001/cancel", admin, ""); w.Code != 404 {
		t.Fatalf("cancel unknown: %d", w.Code)
	}
	if w := e.call("POST", "/api/v1/admin/pipelines/00000000-0000-0000-0000-000000000001/run", admin, `{}`); w.Code != 404 {
		t.Fatalf("run unknown: %d", w.Code)
	}
}

func TestPipelineRunAdminOnly(t *testing.T) {
	e := newEnv(t)
	joe := e.login(t, "s1", "joe@x.com")
	id := "00000000-0000-0000-0000-000000000001"
	for _, tc := range []struct{ method, path, body string }{
		{"POST", "/api/v1/admin/pipelines/" + id + "/run", `{}`},
		{"POST", "/api/v1/admin/pipelines/runs/" + id + "/cancel", ""},
		{"GET", "/api/v1/admin/pipelines/" + id + "/runs", ""},
	} {
		if w := e.call(tc.method, tc.path, joe, tc.body); w.Code != 403 {
			t.Fatalf("%s %s: %d", tc.method, tc.path, w.Code)
		}
	}
}

func TestRunPipelineEarlyErrorRecordsRun(t *testing.T) {
	e := newEnv(t)
	e.s.Pipelines = &fakePipelines{run: func(context.Context, *alphamv1.RunPipelineRequest) (grpc.ServerStreamingClient[alphamv1.PipelineEvent], error) {
		return nil, status.Error(codes.Unavailable, "down")
	}}
	admin := e.login(t, "a1", "boss@x.com")
	w := e.call("POST", "/api/v1/admin/pipelines", admin, `{"slug":"brief","title":"Bản tin","graph":{"nodes":[{"id":"o","type":"out_text"}],"edges":[]}}`)
	var p struct{ Id string }
	_ = json.Unmarshal(w.Body.Bytes(), &p)
	if w = e.call("POST", "/api/v1/admin/pipelines/"+p.Id+"/run", admin, `{}`); w.Code != 502 {
		t.Fatalf("run: %d %s", w.Code, w.Body)
	}
	w = e.call("GET", "/api/v1/admin/pipelines/"+p.Id+"/runs", admin, "")
	if !strings.Contains(w.Body.String(), `"status":"error"`) {
		t.Fatalf("run row: %s", w.Body)
	}
}
