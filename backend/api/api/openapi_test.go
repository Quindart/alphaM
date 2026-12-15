package api_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestBundledSpecIsValid(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile("openapi.yml")
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Validate(openapi3.NewLoader().Context); err != nil {
		t.Fatal(err)
	}
	want := []string{"authGoogleLogin", "authGoogleCallback", "authLogout", "authLogoutAll", "getMe",
		"adminListUsers", "adminUpdateUser", "adminListAuditLogs", "systemPingAnalysis", "chatDemoStream"}
	have := map[string]bool{}
	for _, p := range doc.Paths.Map() {
		for _, op := range p.Operations() {
			have[op.OperationID] = true
		}
	}
	for _, id := range want {
		if !have[id] {
			t.Errorf("missing operationId %s", id)
		}
	}

	public := map[string]bool{"authGoogleLogin": true, "authGoogleCallback": true}
	if doc.Security == nil || len(doc.Security) != 1 {
		t.Fatalf("doc-level security must be exactly cookieAuth, got %v", doc.Security)
	}
	if _, ok := doc.Security[0]["cookieAuth"]; !ok {
		t.Errorf("doc-level security must require cookieAuth, got %v", doc.Security)
	}
	for path, p := range doc.Paths.Map() {
		for method, op := range p.Operations() {
			if public[op.OperationID] {
				if op.Security == nil || len(*op.Security) != 0 {
					t.Errorf("%s %s (%s) must have explicitly empty security", method, path, op.OperationID)
				}
				continue
			}
			if op.Security != nil {
				t.Errorf("%s %s (%s) must not override security", method, path, op.OperationID)
			}
			if op.Responses.Value("401") == nil {
				t.Errorf("%s %s (%s) must declare a 401 response", method, path, op.OperationID)
			}
		}
	}
}
