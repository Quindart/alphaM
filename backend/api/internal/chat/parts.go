package chat

import (
	"encoding/json"
	"strings"
)

type ToolStep struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Label  string `json:"label"`
	Status string `json:"status"`
	Ms     int32  `json:"ms"`
}

type Block struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	V       int32           `json:"v"`
	Payload json.RawMessage `json:"payload"`
}

type part struct {
	Kind    string          `json:"kind"`
	MD      string          `json:"md,omitempty"`
	Steps   []ToolStep      `json:"steps,omitempty"`
	ID      string          `json:"id,omitempty"`
	Type    string          `json:"type,omitempty"`
	V       int32           `json:"v,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Parts accumulates the rendered message exactly like the FE reducer (rules in the plan's Global Constraints).
type Parts struct {
	items []part
	text  strings.Builder
}

func (p *Parts) last() *part {
	if len(p.items) == 0 {
		return nil
	}
	return &p.items[len(p.items)-1]
}

func (p *Parts) Token(t string) {
	p.text.WriteString(t)
	if l := p.last(); l != nil && l.Kind == "text" {
		l.MD += t
		return
	}
	p.items = append(p.items, part{Kind: "text", MD: t})
}

func (p *Parts) ToolStep(s ToolStep) {
	if l := p.last(); l != nil && l.Kind == "tools" {
		for i := range l.Steps {
			if l.Steps[i].ID == s.ID {
				l.Steps[i] = s
				return
			}
		}
		l.Steps = append(l.Steps, s)
		return
	}
	p.items = append(p.items, part{Kind: "tools", Steps: []ToolStep{s}})
}

func (p *Parts) Block(b Block) {
	p.items = append(p.items, part{Kind: "block", ID: b.ID, Type: b.Type, V: b.V, Payload: b.Payload})
}

func (p *Parts) Notice(level, text string) {
	payload, _ := json.Marshal(map[string]string{"level": level, "text": text})
	p.Block(Block{ID: "notice", Type: "notice", V: 1, Payload: payload})
}

func (p *Parts) Text() string { return p.text.String() }

func (p *Parts) JSON() []byte {
	if len(p.items) == 0 {
		return []byte("[]")
	}
	b, _ := json.Marshal(p.items)
	return b
}
