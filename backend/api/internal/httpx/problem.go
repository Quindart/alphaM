package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

const RequestIDKey = "request_id"

type Problem struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Detail    string `json:"detail,omitempty"`
	Code      string `json:"code"`
	RequestID string `json:"request_id"`
}

func WriteProblem(c *gin.Context, status int, code, detail string) {
	p := Problem{
		Type:      "https://alpham.local/problems/" + code,
		Title:     http.StatusText(status),
		Status:    status,
		Detail:    detail,
		Code:      code,
		RequestID: c.GetString(RequestIDKey),
	}
	b, _ := json.Marshal(p)
	c.Abort()
	c.Data(status, "application/problem+json", b)
}
