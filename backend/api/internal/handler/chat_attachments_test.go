package handler

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

var tinyPNG = append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 0x0d, 'I', 'H', 'D', 'R'}, bytes.Repeat([]byte{0}, 32)...)

func (e env) upload(t *testing.T, cookie *http.Cookie, name string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", name)
	_, _ = fw.Write(data)
	_ = mw.Close()
	req := httptest.NewRequest("POST", "/api/v1/chat/attachments", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Origin", "http://localhost")
	req.AddCookie(cookie)
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	return w
}

func TestAttachmentUploadAndOwnerOnlyDownload(t *testing.T) {
	e := newEnv(t)
	joe := e.login(t, "s1", "joe@x.com")
	ann := e.login(t, "s2", "ann@x.com")
	w := e.upload(t, joe, "../chart.png", tinyPNG)
	if w.Code != 201 {
		t.Fatalf("upload: %d %s", w.Code, w.Body)
	}
	var a struct{ Id, Name, Mime string }
	_ = json.Unmarshal(w.Body.Bytes(), &a)
	if a.Name != "chart.png" || a.Mime != "image/png" {
		t.Fatalf("meta: %s", w.Body)
	}
	if w := e.call("GET", "/api/v1/chat/attachments/"+a.Id, ann, ""); w.Code != 404 {
		t.Fatalf("other user: %d", w.Code)
	}
	w = e.call("GET", "/api/v1/chat/attachments/"+a.Id, joe, "")
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" || !bytes.Equal(w.Body.Bytes(), tinyPNG) ||
		w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("download: %d %q", w.Code, w.Header())
	}
	if w := e.upload(t, joe, "x.html", []byte("<html><script>")); w.Code != 415 {
		t.Fatalf("html: %d", w.Code)
	}
	big := append(append([]byte{}, tinyPNG...), bytes.Repeat([]byte{1}, 5<<20)...)
	if w := e.upload(t, joe, "big.png", big); w.Code != 413 {
		t.Fatalf("big: %d", w.Code)
	}
}
