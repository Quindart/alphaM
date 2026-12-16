package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"
)

const PipelinesChannel = "pipelines:changed"

var (
	ErrPipelineNotFound = errors.New("pipeline not found")
	ErrSlugTaken        = errors.New("slug already used")
	ErrVersionConflict  = errors.New("pipeline changed since it was loaded")
	ErrBadPipeline      = errors.New("invalid pipeline")
	slugRe              = regexp.MustCompile(`^[a-z][a-z0-9_]{2,40}$`)
)

type GraphErr struct {
	NodeID  string `json:"node_id"`
	Port    string `json:"port"`
	Message string `json:"message"`
}

type GraphInvalidError struct{ Errors []GraphErr }

func (e *GraphInvalidError) Error() string { return fmt.Sprintf("graph has %d errors", len(e.Errors)) }

type Validator func(ctx context.Context, graph []byte) ([]GraphErr, error)

type PipelineInput struct {
	Slug, Title, Description string
	Graph                    json.RawMessage
	EnabledForChat           bool
}

type PipelineView struct {
	Pipeline      db.Pipeline
	LastRunStatus string
	LastRunAt     *time.Time
}

type Pipelines struct {
	Repo     *repository.Repo
	Redis    *redis.Client
	Validate Validator
}

func (s *Pipelines) notify(ctx context.Context, slug string) {
	if s.Redis != nil {
		_ = s.Redis.Publish(ctx, PipelinesChannel, `{"pipeline":"`+slug+`"}`).Err()
	}
}

func (s *Pipelines) check(ctx context.Context, in *PipelineInput) error {
	in.Slug, in.Title, in.Description = strings.TrimSpace(in.Slug), strings.TrimSpace(in.Title), strings.TrimSpace(in.Description)
	switch {
	case !slugRe.MatchString(in.Slug):
		return fmt.Errorf("%w: slug phải khớp ^[a-z][a-z0-9_]{2,40}$", ErrBadPipeline)
	case in.Title == "" || utf8.RuneCountInString(in.Title) > 120:
		return fmt.Errorf("%w: tiêu đề 1–120 ký tự", ErrBadPipeline)
	case utf8.RuneCountInString(in.Description) > 1000:
		return fmt.Errorf("%w: mô tả tối đa 1000 ký tự", ErrBadPipeline)
	case len(in.Graph) == 0 || len(in.Graph) > 512*1024:
		return fmt.Errorf("%w: graph rỗng hoặc quá lớn", ErrBadPipeline)
	}
	errs, err := s.Validate(ctx, in.Graph)
	if err != nil {
		return err
	}
	if len(errs) > 0 {
		return &GraphInvalidError{Errors: errs}
	}
	return nil
}

func isUnique(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505"
}

func (s *Pipelines) Create(ctx context.Context, actorID string, in PipelineInput) (db.Pipeline, error) {
	if err := s.check(ctx, &in); err != nil {
		return db.Pipeline{}, err
	}
	row, err := s.Repo.Q.InsertPipeline(ctx, db.InsertPipelineParams{Slug: in.Slug, Title: in.Title,
		Description: in.Description, EnabledForChat: in.EnabledForChat, Graph: in.Graph, UpdatedBy: actorUUID(actorID)})
	if isUnique(err) {
		return db.Pipeline{}, ErrSlugTaken
	}
	if err != nil {
		return db.Pipeline{}, err
	}
	s.notify(ctx, row.Slug)
	return row, nil
}

func (s *Pipelines) Get(ctx context.Context, id pgtype.UUID) (db.Pipeline, error) {
	row, err := s.Repo.Q.GetPipeline(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return row, ErrPipelineNotFound
	}
	return row, err
}

func (s *Pipelines) Update(ctx context.Context, id pgtype.UUID, actorID string, version int32, in PipelineInput) (db.Pipeline, error) {
	if _, err := s.Get(ctx, id); err != nil {
		return db.Pipeline{}, err
	}
	if err := s.check(ctx, &in); err != nil {
		return db.Pipeline{}, err
	}
	row, err := s.Repo.Q.UpdatePipeline(ctx, db.UpdatePipelineParams{ID: id, Version: version, Slug: in.Slug,
		Title: in.Title, Description: in.Description, Graph: in.Graph, UpdatedBy: actorUUID(actorID)})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return db.Pipeline{}, ErrVersionConflict
	case isUnique(err):
		return db.Pipeline{}, ErrSlugTaken
	case err != nil:
		return db.Pipeline{}, err
	}
	s.notify(ctx, row.Slug)
	return row, nil
}

func (s *Pipelines) List(ctx context.Context) ([]PipelineView, error) {
	rows, err := s.Repo.Q.ListPipelines(ctx)
	if err != nil {
		return nil, err
	}
	last, err := s.Repo.Q.LastPipelineRuns(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[[16]byte]db.LastPipelineRunsRow{}
	for _, l := range last {
		byID[l.PipelineID.Bytes] = l
	}
	out := make([]PipelineView, 0, len(rows))
	for _, r := range rows {
		v := PipelineView{Pipeline: r}
		if l, ok := byID[r.ID.Bytes]; ok {
			v.LastRunStatus = l.Status
			t := l.StartedAt.Time
			v.LastRunAt = &t
		}
		out = append(out, v)
	}
	return out, nil
}

func (s *Pipelines) SetChat(ctx context.Context, id pgtype.UUID, enabled bool) (db.Pipeline, error) {
	row, err := s.Repo.Q.SetPipelineChat(ctx, db.SetPipelineChatParams{ID: id, EnabledForChat: enabled})
	if errors.Is(err, pgx.ErrNoRows) {
		return row, ErrPipelineNotFound
	}
	if err == nil {
		s.notify(ctx, row.Slug)
	}
	return row, err
}

func (s *Pipelines) Delete(ctx context.Context, id pgtype.UUID) error {
	row, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if _, err := s.Repo.Q.DeletePipeline(ctx, id); err != nil {
		return err
	}
	s.notify(ctx, row.Slug)
	return nil
}

func (s *Pipelines) StartRun(ctx context.Context, p db.Pipeline, trigger, userID string, params []byte) (db.PipelineRun, error) {
	return s.Repo.Q.InsertPipelineRun(ctx, db.InsertPipelineRunParams{ID: pgtype.UUID{Bytes: uuid.New(), Valid: true},
		PipelineID: p.ID, PipelineVersion: p.Version, Trigger: trigger, UserID: actorUUID(userID), Params: params})
}

func (s *Pipelines) FinishRun(ctx context.Context, runID pgtype.UUID, status string, nodes []byte, errMsg string) error {
	if r := []rune(errMsg); len(r) > 300 {
		errMsg = string(r[:300])
	}
	if len(nodes) == 0 {
		nodes = []byte("{}")
	}
	return s.Repo.Q.FinishPipelineRun(ctx, db.FinishPipelineRunParams{ID: runID, Status: status, NodeResults: nodes, Error: errMsg})
}

func (s *Pipelines) Runs(ctx context.Context, pipelineID pgtype.UUID, limit int32) ([]db.PipelineRun, error) {
	return s.Repo.Q.ListPipelineRuns(ctx, db.ListPipelineRunsParams{PipelineID: pipelineID, Lim: limit})
}
