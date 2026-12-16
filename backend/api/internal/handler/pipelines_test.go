package handler

import (
	"encoding/json"
	"strings"
	"testing"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
)

func TestPipelinesAdminCRUD(t *testing.T) {
	e := newEnv(t)
	e.s.Pipelines = &fakePipelines{
		nodeTypes: func() string { return `[{"type":"out_text","group":"output"}]` },
		validate: func(g string) *alphamv1.ValidatePipelineResponse {
			if strings.Contains(g, `"bad"`) {
				return &alphamv1.ValidatePipelineResponse{Ok: false, Errors: []*alphamv1.GraphError{{NodeId: "n1", Message: "pipeline có vòng"}}}
			}
			return &alphamv1.ValidatePipelineResponse{Ok: true}
		},
	}
	admin := e.login(t, "a1", "boss@x.com")
	body := `{"slug":"daily_brief","title":"Bản tin","graph":{"nodes":[{"id":"o","type":"out_text"}],"edges":[]}}`
	w := e.call("POST", "/api/v1/admin/pipelines", admin, body)
	var p struct {
		Id      string `json:"id"`
		Version int32  `json:"version"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &p)
	if w.Code != 201 || p.Version != 1 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if w := e.call("POST", "/api/v1/admin/pipelines", admin, body); w.Code != 409 {
		t.Fatalf("dup: %d", w.Code)
	}
	w = e.call("POST", "/api/v1/admin/pipelines", admin, `{"slug":"x_bad","title":"x","graph":{"bad":1}}`)
	if w.Code != 422 || !strings.Contains(w.Body.String(), `"errors":[{"node_id":"n1","port":"","message":"pipeline có vòng"}]`) {
		t.Fatalf("invalid graph: %d %s", w.Code, w.Body)
	}
	if w := e.call("POST", "/api/v1/admin/pipelines", admin, `{"template":"market_overview"}`); w.Code != 201 {
		t.Fatalf("template: %d %s", w.Code, w.Body)
	}
	upd := `{"version":1,"slug":"daily_brief","title":"Bản tin sáng","graph":{"nodes":[{"id":"o","type":"out_text"}],"edges":[]}}`
	if w := e.call("PUT", "/api/v1/admin/pipelines/"+p.Id, admin, upd); w.Code != 200 || !strings.Contains(w.Body.String(), `"version":2`) {
		t.Fatalf("update: %d %s", w.Code, w.Body)
	}
	if w := e.call("PUT", "/api/v1/admin/pipelines/"+p.Id, admin, upd); w.Code != 409 {
		t.Fatalf("stale: %d", w.Code)
	}
	if w := e.call("PATCH", "/api/v1/admin/pipelines/"+p.Id, admin, `{"enabled_for_chat":true}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"enabled_for_chat":true`) {
		t.Fatalf("patch: %d %s", w.Code, w.Body)
	}
	w = e.call("GET", "/api/v1/admin/pipelines", admin, "")
	if w.Code != 200 || strings.Count(w.Body.String(), `"slug"`) != 2 {
		t.Fatalf("list: %d %s", w.Code, w.Body)
	}
	if w := e.call("GET", "/api/v1/admin/pipeline-node-types", admin, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"out_text"`) {
		t.Fatalf("node types: %d %s", w.Code, w.Body)
	}
	if w := e.call("DELETE", "/api/v1/admin/pipelines/"+p.Id, admin, ""); w.Code != 204 {
		t.Fatalf("delete: %d", w.Code)
	}
	if w := e.call("GET", "/api/v1/admin/pipelines/"+p.Id, admin, ""); w.Code != 404 {
		t.Fatalf("get deleted: %d", w.Code)
	}
}

func TestPipelinesAdminOnlyAndUnavailable(t *testing.T) {
	e := newEnv(t)
	joe := e.login(t, "s1", "joe@x.com")
	id := "00000000-0000-0000-0000-000000000001"
	for _, tc := range []struct{ method, path, body string }{
		{"GET", "/api/v1/admin/pipelines", ""},
		{"POST", "/api/v1/admin/pipelines", `{"template":"market_overview"}`},
		{"GET", "/api/v1/admin/pipelines/" + id, ""},
		{"PUT", "/api/v1/admin/pipelines/" + id, `{"version":1,"slug":"abc","title":"x","graph":{}}`},
		{"PATCH", "/api/v1/admin/pipelines/" + id, `{"enabled_for_chat":true}`},
		{"DELETE", "/api/v1/admin/pipelines/" + id, ""},
		{"GET", "/api/v1/admin/pipeline-node-types", ""},
	} {
		if w := e.call(tc.method, tc.path, joe, tc.body); w.Code != 403 {
			t.Fatalf("%s %s: %d", tc.method, tc.path, w.Code)
		}
	}
	// analysis not configured: validation cannot run -> 502 without internals.
	admin := e.login(t, "a1", "boss@x.com")
	w := e.call("POST", "/api/v1/admin/pipelines", admin, `{"template":"market_overview"}`)
	if w.Code != 502 || strings.Contains(w.Body.String(), "not configured") {
		t.Fatalf("unavailable: %d %s", w.Code, w.Body)
	}
}
