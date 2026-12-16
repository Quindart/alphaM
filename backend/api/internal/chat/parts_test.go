package chat

import (
	"encoding/json"
	"testing"
)

func TestPartsMergeRules(t *testing.T) {
	p := &Parts{}
	p.Token("Xin ")
	p.Token("chào")
	p.ToolStep(ToolStep{ID: "t1", Name: "calculator", Label: "Đang tính toán", Status: "running"})
	p.ToolStep(ToolStep{ID: "t2", Name: "show_chart", Label: "Đang vẽ biểu đồ", Status: "running"})
	p.ToolStep(ToolStep{ID: "t1", Name: "calculator", Label: "Đang tính toán", Status: "done", Ms: 12})
	p.Block(Block{ID: "b1", Type: "chart", V: 1, Payload: json.RawMessage(`{"kind":"bar"}`)})
	p.Token("Kết luận")
	var got []map[string]any
	_ = json.Unmarshal(p.JSON(), &got)
	if len(got) != 4 {
		t.Fatalf("parts: %s", p.JSON())
	}
	if got[0]["kind"] != "text" || got[0]["md"] != "Xin chào" {
		t.Fatalf("text merge: %v", got[0])
	}
	steps := got[1]["steps"].([]any)
	if got[1]["kind"] != "tools" || len(steps) != 2 || steps[0].(map[string]any)["status"] != "done" {
		t.Fatalf("tools: %v", got[1])
	}
	if got[2]["kind"] != "block" || got[2]["type"] != "chart" || got[3]["md"] != "Kết luận" {
		t.Fatalf("block/text: %v", got)
	}
	if p.Text() != "Xin chàoKết luận" {
		t.Fatalf("text: %q", p.Text())
	}
}
