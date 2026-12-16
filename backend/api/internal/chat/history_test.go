package chat

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/alpham/api/internal/repository/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func att(mime, name string) db.ChatAttachment {
	return db.ChatAttachment{ID: pgtype.UUID{Bytes: uuid.New(), Valid: true}, Mime: mime, Name: name, Size: 3}
}

func TestStoredAndHydratedUserContent(t *testing.T) {
	img, pdf := att("image/png", "a.png"), att("application/pdf", "bctc.pdf")
	stored := StoredUserContent("So sánh", []db.ChatAttachment{img, pdf})
	if strings.Contains(string(stored), "base64") || !strings.Contains(string(stored), "alpham_attachment") {
		t.Fatalf("stored: %s", stored)
	}
	load := func(id string) (LoadedFile, error) {
		if id == uuid.UUID(img.ID.Bytes).String() {
			return LoadedFile{Mime: "image/png", Name: "a.png", Data: []byte("IMG")}, nil
		}
		return LoadedFile{Mime: "application/pdf", Name: "bctc.pdf", Data: []byte("PDF")}, nil
	}
	h, err := HydrateUserContent(stored, load)
	if err != nil {
		t.Fatal(err)
	}
	var blocks []map[string]any
	_ = json.Unmarshal(h, &blocks)
	if len(blocks) != 3 || blocks[0]["type"] != "image" || blocks[1]["type"] != "document" || blocks[2]["type"] != "text" {
		t.Fatalf("order/types: %s", h)
	}
	src := blocks[0]["source"].(map[string]any)
	if src["data"] != base64.StdEncoding.EncodeToString([]byte("IMG")) || src["media_type"] != "image/png" {
		t.Fatalf("image source: %v", src)
	}
	if blocks[1]["title"] != "bctc.pdf" {
		t.Fatalf("doc title: %v", blocks[1])
	}
}

func TestBuildHistoryFlattensAssistantTurns(t *testing.T) {
	rows := []db.Message{
		{Role: db.MessageRoleUser, Content: StoredUserContent("hi", nil)},
		{Role: db.MessageRoleAssistant, Content: []byte(`[{"role":"system","content":"t"},{"role":"assistant","content":[{"type":"text","text":"a"}]}]`)},
	}
	h, err := BuildHistory(rows, nil)
	if err != nil {
		t.Fatal(err)
	}
	var msgs []map[string]any
	_ = json.Unmarshal(h, &msgs)
	if len(msgs) != 3 || msgs[0]["role"] != "user" || msgs[1]["role"] != "system" || msgs[2]["role"] != "assistant" {
		t.Fatalf("history: %s", h)
	}
	if _, err := BuildHistory([]db.Message{{Role: db.MessageRoleAssistant, Content: []byte(`{}`)}}, nil); err == nil {
		t.Fatal("non-array assistant content must error")
	}
}

func TestInterruptedTurnAndFallbackTitle(t *testing.T) {
	var turn []map[string]any
	_ = json.Unmarshal(InterruptedTurn(""), &turn)
	c := turn[0]["content"].([]any)[0].(map[string]any)
	if turn[0]["role"] != "assistant" || c["text"] != "(không có phản hồi)" {
		t.Fatalf("empty interrupted: %v", turn)
	}
	if got := FallbackTitle(strings.Repeat("ă", 80), nil); len([]rune(got)) != 60 {
		t.Fatalf("title runes: %d", len([]rune(got)))
	}
	if got := FallbackTitle("  ", []db.ChatAttachment{att("image/png", "bieu-do.png")}); got != "bieu-do.png" {
		t.Fatalf("title from attachment: %q", got)
	}
}
