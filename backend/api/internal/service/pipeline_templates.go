package service

import (
	"embed"
	"encoding/json"
	"errors"
)

//go:embed pipeline_templates/*.json
var templateFS embed.FS

var ErrUnknownTemplate = errors.New("unknown template")

type pipelineTemplate struct {
	Slug           string          `json:"slug"`
	Title          string          `json:"title"`
	Description    string          `json:"description"`
	EnabledForChat bool            `json:"enabled_for_chat"`
	Graph          json.RawMessage `json:"graph"`
}

// Template returns the input for a built-in pipeline ("market_overview", "symbol_analysis").
func Template(name string) (PipelineInput, error) {
	b, err := templateFS.ReadFile("pipeline_templates/" + name + ".json")
	if err != nil {
		return PipelineInput{}, ErrUnknownTemplate
	}
	var t pipelineTemplate
	if err := json.Unmarshal(b, &t); err != nil {
		return PipelineInput{}, err
	}
	return PipelineInput{Slug: t.Slug, Title: t.Title, Description: t.Description, Graph: t.Graph,
		EnabledForChat: t.EnabledForChat}, nil
}
