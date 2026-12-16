package handler

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"google.golang.org/grpc"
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
