package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestWriteProblem(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/x", nil)
	c.Set(RequestIDKey, "req-1")
	WriteProblem(c, http.StatusForbidden, "forbidden", "admin only")

	if w.Code != 403 || w.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("status=%d ct=%s", w.Code, w.Header().Get("Content-Type"))
	}
	var p Problem
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p.Code != "forbidden" || p.RequestID != "req-1" || p.Status != 403 || p.Title != "Forbidden" {
		t.Fatalf("%+v", p)
	}
}
