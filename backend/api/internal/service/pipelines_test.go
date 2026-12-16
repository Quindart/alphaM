package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/alicebob/miniredis/v2"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
	"github.com/alpham/api/internal/testutil"
	"github.com/redis/go-redis/v9"
)

const okGraph = `{"nodes":[{"id":"o","type":"out_text"}],"edges":[]}`

func newPipelines(t *testing.T, v Validator) *Pipelines {
	t.Helper()
	return &Pipelines{Repo: repository.New(testutil.NewPostgres(t)),
		Redis: redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()}), Validate: v}
}

func TestPipelinesCRUD(t *testing.T) {
	ctx := context.Background()
	p := newPipelines(t, func(_ context.Context, g []byte) ([]GraphErr, error) {
		if string(g) == `{"bad":true}` {
			return []GraphErr{{NodeID: "x", Message: "thiếu đầu vào bắt buộc"}}, nil
		}
		return nil, nil
	})
	in := PipelineInput{Slug: "market_overview", Title: "Tổng quan", Graph: json.RawMessage(okGraph)}
	row, err := p.Create(ctx, "", in)
	if err != nil || row.Version != 1 {
		t.Fatalf("create: %v %+v", err, row)
	}
	if _, err := p.Create(ctx, "", in); !errors.Is(err, ErrSlugTaken) {
		t.Fatalf("dup slug: %v", err)
	}
	if _, err := p.Create(ctx, "", PipelineInput{Slug: "Bad Slug", Title: "x", Graph: json.RawMessage(okGraph)}); !errors.Is(err, ErrBadPipeline) {
		t.Fatalf("bad slug: %v", err)
	}
	var gi *GraphInvalidError
	if _, err := p.Create(ctx, "", PipelineInput{Slug: "other", Title: "x", Graph: json.RawMessage(`{"bad":true}`)}); !errors.As(err, &gi) || gi.Errors[0].NodeID != "x" {
		t.Fatalf("invalid graph: %v", err)
	}
	in.Title = "Tổng quan phiên"
	up, err := p.Update(ctx, row.ID, "", 1, in)
	if err != nil || up.Version != 2 || up.Title != "Tổng quan phiên" {
		t.Fatalf("update: %v %+v", err, up)
	}
	if _, err := p.Update(ctx, row.ID, "", 1, in); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("stale version: %v", err)
	}
	run, err := p.StartRun(ctx, up, "manual", "", []byte(`{}`))
	if err != nil || run.Status != "running" || run.PipelineVersion != 2 {
		t.Fatalf("start run: %v %+v", err, run)
	}
	if err := p.FinishRun(ctx, run.ID, "ok", []byte(`{"o":{"status":"ok"}}`), ""); err != nil {
		t.Fatal(err)
	}
	list, err := p.List(ctx)
	if err != nil || len(list) != 1 || list[0].LastRunStatus != "ok" || list[0].LastRunAt == nil {
		t.Fatalf("list: %v %+v", err, list)
	}
	if c, err := p.SetChat(ctx, row.ID, true); err != nil || !c.EnabledForChat {
		t.Fatalf("chat: %v", err)
	}
	if err := p.Delete(ctx, row.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Get(ctx, row.ID); !errors.Is(err, ErrPipelineNotFound) {
		t.Fatalf("after delete: %v", err)
	}
}

func TestFinishRunTruncatesOnRuneBoundary(t *testing.T) {
	ctx := context.Background()
	p := newPipelines(t, func(context.Context, []byte) ([]GraphErr, error) { return nil, nil })
	row, err := p.Create(ctx, "", PipelineInput{Slug: "vn_run", Title: "x", Graph: json.RawMessage(okGraph)})
	if err != nil {
		t.Fatal(err)
	}
	run, err := p.StartRun(ctx, row, "manual", "", []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := p.FinishRun(ctx, run.ID, "error", nil, strings.Repeat("Lỗi phân tích ", 100)); err != nil {
		t.Fatal(err)
	}
	runs, err := p.Repo.Q.ListPipelineRuns(ctx, db.ListPipelineRunsParams{PipelineID: row.ID, Lim: 5})
	if err != nil || len(runs) != 1 || !utf8.ValidString(runs[0].Error) || utf8.RuneCountInString(runs[0].Error) > 300 || runs[0].Error == "" {
		t.Fatalf("runs: %v %+v", err, runs)
	}
}
