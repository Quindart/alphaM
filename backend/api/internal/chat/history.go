package chat

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"

	"github.com/alpham/api/internal/repository/db"
	"github.com/google/uuid"
)

type attRef struct {
	Type   string `json:"type"`
	FileID string `json:"file_id"`
	Mime   string `json:"mime"`
	Name   string `json:"name"`
}

func StoredUserContent(text string, atts []db.ChatAttachment) []byte {
	blocks := make([]any, 0, len(atts)+1)
	for _, a := range atts {
		blocks = append(blocks, attRef{Type: "alpham_attachment", FileID: uuid.UUID(a.ID.Bytes).String(), Mime: a.Mime, Name: a.Name})
	}
	if strings.TrimSpace(text) != "" {
		blocks = append(blocks, map[string]string{"type": "text", "text": text})
	}
	b, _ := json.Marshal(blocks)
	return b
}

func HydrateUserContent(stored []byte, load Loader) ([]byte, error) {
	var blocks []json.RawMessage
	if err := json.Unmarshal(stored, &blocks); err != nil {
		return nil, err
	}
	out := make([]any, 0, len(blocks))
	for _, raw := range blocks {
		var ref attRef
		if json.Unmarshal(raw, &ref) == nil && ref.Type == "alpham_attachment" {
			if load == nil {
				return nil, errors.New("attachment loader missing")
			}
			f, err := load(ref.FileID)
			if err != nil {
				return nil, err
			}
			src := map[string]string{"type": "base64", "media_type": f.Mime, "data": base64.StdEncoding.EncodeToString(f.Data)}
			if f.Mime == "application/pdf" {
				out = append(out, map[string]any{"type": "document", "source": src, "title": f.Name})
			} else {
				out = append(out, map[string]any{"type": "image", "source": src})
			}
			continue
		}
		out = append(out, raw)
	}
	return json.Marshal(out)
}

func BuildHistory(rows []db.Message, load Loader) ([]byte, error) {
	msgs := []any{}
	for _, r := range rows {
		switch r.Role {
		case db.MessageRoleUser:
			c, err := HydrateUserContent(r.Content, load)
			if err != nil {
				return nil, err
			}
			msgs = append(msgs, map[string]any{"role": "user", "content": json.RawMessage(c)})
		case db.MessageRoleAssistant:
			var turn []json.RawMessage
			if err := json.Unmarshal(r.Content, &turn); err != nil {
				return nil, errors.New("assistant content must be a JSON array of messages")
			}
			for _, m := range turn {
				msgs = append(msgs, m)
			}
		}
	}
	return json.Marshal(msgs)
}

func UserParts(text string, atts []db.ChatAttachment) []byte {
	p := &Parts{}
	for _, a := range atts {
		payload, _ := json.Marshal(map[string]any{"file_id": uuid.UUID(a.ID.Bytes).String(), "name": a.Name, "mime": a.Mime, "size": a.Size})
		p.Block(Block{ID: uuid.UUID(a.ID.Bytes).String(), Type: "attachment", V: 1, Payload: payload})
	}
	if strings.TrimSpace(text) != "" {
		p.Token(text)
	}
	return p.JSON()
}

func InterruptedTurn(text string) []byte {
	if strings.TrimSpace(text) == "" {
		text = "(không có phản hồi)"
	}
	b, _ := json.Marshal([]any{map[string]any{"role": "assistant", "content": []any{map[string]string{"type": "text", "text": text}}}})
	return b
}

func FallbackTitle(text string, atts []db.ChatAttachment) string {
	t := strings.Join(strings.Fields(text), " ")
	if t == "" && len(atts) > 0 {
		t = atts[0].Name
	}
	if r := []rune(t); len(r) > 60 {
		t = string(r[:60])
	}
	return t
}
