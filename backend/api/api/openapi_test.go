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
}
