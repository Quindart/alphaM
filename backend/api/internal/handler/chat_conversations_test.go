package handler

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/alpham/api/internal/repository/db"
	"github.com/jackc/pgx/v5/pgtype"
)

func createConv(t *testing.T, e env, sid string, body string) string {
	t.Helper()
	w := e.call("POST", "/api/v1/chat/conversations", e.cookieFor(sid), body)
	if w.Code != 201 {
		t.Fatalf("create conv: %d %s", w.Code, w.Body)
	}
	var c struct{ Id string }
	_ = json.Unmarshal(w.Body.Bytes(), &c)
	return c.Id
}

func seedMessages(t *testing.T, e env, convID string, n int) []db.Message {
	t.Helper()
	var id pgtype.UUID
	_ = id.Scan(convID)
	out := []db.Message{}
	for i := 1; i <= n; i++ {
		role := db.MessageRoleUser
		content := `[{"type":"text","text":"q"}]`
		if i%2 == 0 {
			role = db.MessageRoleAssistant
			content = `[{"role":"assistant","content":[{"type":"text","text":"a"}]}]`
		}
		m, err := e.s.Repo.Q.InsertMessage(context.Background(), db.InsertMessageParams{ConversationID: id, Seq: int32(i), Role: role,
			Content: []byte(content), Ui: []byte(`[{"kind":"text","md":"m"}]`), Usage: []byte(`{}`)})
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

func TestConversationCRUDAndIsolation(t *testing.T) {
	e := newEnv(t)
	joe := e.login(t, "s1", "joe@x.com")
	ann := e.login(t, "s2", "ann@x.com")
	e.remember("joe", joe)
	id := createConv(t, e, "joe", `{"title":"HPG quý 3"}`)
	if w := e.call("GET", "/api/v1/chat/conversations/"+id, ann, ""); w.Code != 404 {
		t.Fatalf("other user get: %d", w.Code)
	}
	if w := e.call("PATCH", "/api/v1/chat/conversations/"+id, joe, `{"archived":true}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"archived":true`) {
		t.Fatalf("archive: %d %s", w.Code, w.Body)
	}
	if w := e.call("GET", "/api/v1/chat/conversations", joe, ""); !strings.Contains(w.Body.String(), `"items":[]`) {
		t.Fatalf("archived hidden by default: %s", w.Body)
	}
	if w := e.call("GET", "/api/v1/chat/conversations?archived=true&q=hpg", joe, ""); !strings.Contains(w.Body.String(), id) {
		t.Fatalf("archived search: %s", w.Body)
	}
	if w := e.call("DELETE", "/api/v1/chat/conversations/"+id, ann, ""); w.Code != 404 {
		t.Fatalf("other delete: %d", w.Code)
	}
	if w := e.call("DELETE", "/api/v1/chat/conversations/"+id, joe, ""); w.Code != 204 {
		t.Fatalf("delete: %d", w.Code)
	}
}

func TestListMessagesPagingForkAndFeedback(t *testing.T) {
	e := newEnv(t)
	joe := e.login(t, "s1", "joe@x.com")
	ann := e.login(t, "s2", "ann@x.com")
	e.remember("joe", joe)
	id := createConv(t, e, "joe", `{}`)
	msgs := seedMessages(t, e, id, 5)

	w := e.call("GET", "/api/v1/chat/conversations/"+id+"/messages?limit=2", joe, "")
	var page struct {
		Items []struct {
			Seq   int
			Parts []map[string]any
		}
		NextCursor string `json:"next_cursor"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &page)
	if w.Code != 200 || len(page.Items) != 2 || page.Items[0].Seq != 4 || page.Items[1].Seq != 5 || page.NextCursor == "" {
		t.Fatalf("page1: %d %s", w.Code, w.Body)
	}
	if page.Items[0].Parts[0]["kind"] != "text" {
		t.Fatalf("parts: %s", w.Body)
	}
	w = e.call("GET", "/api/v1/chat/conversations/"+id+"/messages?limit=2&cursor="+page.NextCursor, joe, "")
	_ = json.Unmarshal(w.Body.Bytes(), &page)
	if len(page.Items) != 2 || page.Items[0].Seq != 2 {
		t.Fatalf("page2: %s", w.Body)
	}
	if w := e.call("GET", "/api/v1/chat/conversations/"+id+"/messages", ann, ""); w.Code != 404 {
		t.Fatalf("other user messages: %d", w.Code)
	}

	userMsg3 := msgs[2].ID // seq 3, role user
	fork := e.call("POST", "/api/v1/chat/conversations/"+id+"/fork", joe, `{"before_message_id":"`+uuidOf(userMsg3)+`"}`)
	if fork.Code != 201 {
		t.Fatalf("fork: %d %s", fork.Code, fork.Body)
	}
	var nc struct{ Id string }
	_ = json.Unmarshal(fork.Body.Bytes(), &nc)
	w = e.call("GET", "/api/v1/chat/conversations/"+nc.Id+"/messages", joe, "")
	_ = json.Unmarshal(w.Body.Bytes(), &page)
	if len(page.Items) != 2 {
		t.Fatalf("fork copies messages before seq 3: %s", w.Body)
	}
	if w := e.call("POST", "/api/v1/chat/conversations/"+id+"/fork", joe, `{"before_message_id":"`+uuidOf(msgs[1].ID)+`"}`); w.Code != 400 {
		t.Fatalf("fork before assistant message must 400: %d", w.Code)
	}

	asst := uuidOf(msgs[1].ID)
	if w := e.call("POST", "/api/v1/chat/messages/"+asst+"/feedback", ann, `{"rating":1}`); w.Code != 404 {
		t.Fatalf("other feedback: %d", w.Code)
	}
	if w := e.call("POST", "/api/v1/chat/messages/"+asst+"/feedback", joe, `{"rating":-1,"comment":"sai số"}`); w.Code != 204 {
		t.Fatalf("feedback: %d %s", w.Code, w.Body)
	}
}
