package handler

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/service"
	"google.golang.org/grpc"
)

// fakePipelines implements alphamv1.PipelineServiceClient; tests set the funcs they need.
type fakePipelines struct {
	nodeTypes func() string
	validate  func(graph string) *alphamv1.ValidatePipelineResponse
	run       func(context.Context, *alphamv1.RunPipelineRequest) (grpc.ServerStreamingClient[alphamv1.PipelineEvent], error)
	test      func(*alphamv1.TestProviderRequest) *alphamv1.TestProviderResponse
}

func (f *fakePipelines) ListNodeTypes(context.Context, *alphamv1.ListNodeTypesRequest, ...grpc.CallOption) (*alphamv1.ListNodeTypesResponse, error) {
	return &alphamv1.ListNodeTypesResponse{CatalogJson: f.nodeTypes()}, nil
}
func (f *fakePipelines) ValidatePipeline(_ context.Context, in *alphamv1.ValidatePipelineRequest, _ ...grpc.CallOption) (*alphamv1.ValidatePipelineResponse, error) {
	if f.validate == nil {
		return &alphamv1.ValidatePipelineResponse{Ok: true}, nil
	}
	return f.validate(in.GraphJson), nil
}
func (f *fakePipelines) RunPipeline(ctx context.Context, in *alphamv1.RunPipelineRequest, _ ...grpc.CallOption) (grpc.ServerStreamingClient[alphamv1.PipelineEvent], error) {
	return f.run(ctx, in)
}
func (f *fakePipelines) TestProvider(_ context.Context, in *alphamv1.TestProviderRequest, _ ...grpc.CallOption) (*alphamv1.TestProviderResponse, error) {
	return f.test(in), nil
}

func registerTestSchemas(t *testing.T, e env) {
	t.Helper()
	if err := e.s.Integrations.RegisterSchemas(context.Background(), []service.ProviderSchema{
		{ID: "dnse", Label: "DNSE", Category: "market", Capabilities: []string{"quotes"}, Fields: []service.FieldSpec{
			{Key: "api_key", Label: "API key", Type: "secret", Required: true},
			{Key: "account", Label: "Tài khoản", Type: "string"}}},
	}); err != nil {
		t.Fatal(err)
	}
}

func TestIntegrationsAdminFlow(t *testing.T) {
	e := newEnv(t)
	registerTestSchemas(t, e)
	var tested []string
	e.s.Pipelines = &fakePipelines{test: func(in *alphamv1.TestProviderRequest) *alphamv1.TestProviderResponse {
		tested = append(tested, in.ConfigJson)
		if strings.Contains(in.ConfigJson, "bad") {
			return &alphamv1.TestProviderResponse{Ok: false, Error: "sai key"}
		}
		return &alphamv1.TestProviderResponse{Ok: true, LatencyMs: 42}
	}}
	admin := e.login(t, "a1", "boss@x.com")
	joe := e.login(t, "s1", "joe@x.com")

	if w := e.call("GET", "/api/v1/admin/integrations", joe, ""); w.Code != 403 {
		t.Fatalf("user: %d", w.Code)
	}
	w := e.call("GET", "/api/v1/admin/integrations", admin, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"needs_key"`) {
		t.Fatalf("list: %d %s", w.Code, w.Body)
	}
	w = e.call("PUT", "/api/v1/admin/integrations/dnse", admin, `{"config":{"account":"0001"},"secrets":{"api_key":"KEY-abcd"}}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"secrets":{"api_key":"abcd"}`) || strings.Contains(w.Body.String(), "KEY-abcd") {
		t.Fatalf("save: %d %s", w.Code, w.Body)
	}
	if w := e.call("PUT", "/api/v1/admin/integrations/dnse", admin, `{"config":{"nope":1}}`); w.Code != 400 || !isProblem(w) {
		t.Fatalf("bad field: %d %s", w.Code, w.Body)
	}
	if w := e.call("PUT", "/api/v1/admin/integrations/zzz", admin, `{}`); w.Code != 404 {
		t.Fatalf("missing: %d", w.Code)
	}
	// testing the saved config records health
	w = e.call("POST", "/api/v1/admin/integrations/dnse/test", admin, `{}`)
	var res struct {
		Ok        bool  `json:"ok"`
		LatencyMs int32 `json:"latency_ms"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	if w.Code != 200 || !res.Ok || res.LatencyMs != 42 || !strings.Contains(tested[0], `"api_key":"KEY-abcd"`) {
		t.Fatalf("test saved: %d %s %v", w.Code, w.Body, tested)
	}
	if strings.Contains(w.Body.String(), "KEY-abcd") || strings.Contains(w.Body.String(), "config") {
		t.Fatalf("test response leaks config: %s", w.Body)
	}
	// a draft test does not change the saved health
	w = e.call("POST", "/api/v1/admin/integrations/dnse/test", admin, `{"secrets":{"api_key":"bad"}}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"error":"sai key"`) || strings.Contains(w.Body.String(), "bad\"") {
		t.Fatalf("test draft: %d %s", w.Code, w.Body)
	}
	w = e.call("GET", "/api/v1/admin/integrations", admin, "")
	if !strings.Contains(w.Body.String(), `"health":"ok"`) || !strings.Contains(w.Body.String(), `"state":"ready"`) {
		t.Fatalf("health kept: %s", w.Body)
	}
	if w := e.call("PATCH", "/api/v1/admin/integrations/dnse", admin, `{"enabled":false}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"disabled"`) {
		t.Fatalf("patch: %d %s", w.Code, w.Body)
	}
	w = e.call("GET", "/api/v1/admin/audit-logs", admin, "")
	if !strings.Contains(w.Body.String(), `"integration.save"`) || strings.Contains(w.Body.String(), "KEY-abcd") {
		t.Fatalf("audit: %s", w.Body)
	}
}

func TestIntegrationsSecretKeepAndDelete(t *testing.T) {
	e := newEnv(t)
	registerTestSchemas(t, e)
	admin := e.login(t, "a1", "boss@x.com")
	put := func(body string) (int, string) {
		w := e.call("PUT", "/api/v1/admin/integrations/dnse", admin, body)
		return w.Code, w.Body.String()
	}
	if c, b := put(`{"secrets":{"api_key":"KEY-abcd"}}`); c != 200 || !strings.Contains(b, `"secrets":{"api_key":"abcd"}`) {
		t.Fatalf("save: %d %s", c, b)
	}
	// "" keeps the stored secret
	c, b := put(`{"secrets":{"api_key":""}}`)
	if c != 200 || !strings.Contains(b, `"secrets":{"api_key":"abcd"}`) || !strings.Contains(b, `"state":"ready"`) || strings.Contains(b, "KEY-abcd") {
		t.Fatalf("keep: %d %s", c, b)
	}
	cfg, err := e.s.Integrations.Draft(context.Background(), "dnse", service.SaveInput{})
	if err != nil || cfg["api_key"] != "KEY-abcd" {
		t.Fatalf("draft after keep: %v %v", cfg, err)
	}
	// null deletes it
	c, b = put(`{"secrets":{"api_key":null}}`)
	if c != 200 || strings.Contains(b, "api_key") && strings.Contains(b, `"secrets":{"api_key"`) || !strings.Contains(b, `"state":"needs_key"`) {
		t.Fatalf("delete: %d %s", c, b)
	}
	var out struct {
		Secrets map[string]string `json:"secrets"`
	}
	if err := json.Unmarshal([]byte(b), &out); err != nil {
		t.Fatal(err)
	}
	if _, ok := out.Secrets["api_key"]; ok {
		t.Fatalf("secret still present: %s", b)
	}
	cfg, err = e.s.Integrations.Draft(context.Background(), "dnse", service.SaveInput{})
	if err != nil || cfg["api_key"] != nil && cfg["api_key"] != "" {
		t.Fatalf("draft after delete: %v %v", cfg, err)
	}
}

func TestIntegrationsWritesAdminOnly(t *testing.T) {
	e := newEnv(t)
	registerTestSchemas(t, e)
	e.s.Pipelines = &fakePipelines{test: func(*alphamv1.TestProviderRequest) *alphamv1.TestProviderResponse {
		t.Error("TestProvider must not be called for non-admin")
		return &alphamv1.TestProviderResponse{Ok: true}
	}}
	admin := e.login(t, "a1", "boss@x.com")
	joe := e.login(t, "s1", "joe@x.com")
	if w := e.call("PUT", "/api/v1/admin/integrations/dnse", admin, `{"secrets":{"api_key":"KEY-abcd"}}`); w.Code != 200 {
		t.Fatalf("seed: %d %s", w.Code, w.Body)
	}
	for _, tc := range []struct{ method, path, body string }{
		{"PUT", "/api/v1/admin/integrations/dnse", `{"secrets":{"api_key":"HACK-0000"},"config":{"account":"evil"}}`},
		{"PATCH", "/api/v1/admin/integrations/dnse", `{"enabled":false}`},
		{"POST", "/api/v1/admin/integrations/dnse/test", `{}`},
	} {
		if w := e.call(tc.method, tc.path, joe, tc.body); w.Code != 403 || !isProblem(w) {
			t.Fatalf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body)
		}
	}
	v, err := e.s.Integrations.Get(context.Background(), "dnse")
	if err != nil || v.SecretLast4["api_key"] != "abcd" || !v.Row.Enabled {
		t.Fatalf("state changed: %+v %v", v, err)
	}
	cfg, err := e.s.Integrations.Draft(context.Background(), "dnse", service.SaveInput{})
	if err != nil || cfg["api_key"] != "KEY-abcd" || cfg["account"] == "evil" {
		t.Fatalf("stored changed: %v %v", cfg, err)
	}
}
