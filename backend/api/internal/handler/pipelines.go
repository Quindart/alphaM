package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/httpx"
	"github.com/alpham/api/internal/middleware"
	"github.com/alpham/api/internal/repository/db"
	"github.com/alpham/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var errAnalysisUnavailable = errors.New("analysis unavailable")

// graphProblem is a 422 problem+json that also lists the graph errors.
type graphProblem struct {
	httpx.Problem
	Errors []service.GraphErr `json:"errors"`
}

func (g graphProblem) write(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusUnprocessableEntity)
	return json.NewEncoder(w).Encode(g)
}

func (g graphProblem) VisitAdminCreatePipelineResponse(w http.ResponseWriter) error {
	return g.write(w)
}
func (g graphProblem) VisitAdminUpdatePipelineResponse(w http.ResponseWriter) error {
	return g.write(w)
}

// validator adapts the analysis gRPC ValidatePipeline to service.Validator.
func (s *Server) Validator() service.Validator {
	return func(ctx context.Context, graph []byte) ([]service.GraphErr, error) {
		if s.Pipelines == nil {
			return nil, errAnalysisNotConfigured
		}
		octx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		res, err := s.Pipelines.ValidatePipeline(octx, &alphamv1.ValidatePipelineRequest{GraphJson: string(graph)})
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errAnalysisUnavailable, err)
		}
		out := make([]service.GraphErr, 0, len(res.Errors))
		for _, e := range res.Errors {
			out = append(out, service.GraphErr{NodeID: e.NodeId, Port: e.Port, Message: e.Message})
		}
		return out, nil
	}
}

func toAPIPipeline(p db.Pipeline, lastStatus string, lastAt *time.Time) gen.Pipeline {
	var g map[string]interface{}
	_ = json.Unmarshal(p.Graph, &g)
	out := gen.Pipeline{Id: uuid.UUID(p.ID.Bytes), Slug: p.Slug, Title: p.Title, Description: p.Description,
		EnabledForChat: p.EnabledForChat, Graph: g, Version: p.Version, CreatedAt: p.CreatedAt.Time, UpdatedAt: p.UpdatedAt.Time,
		LastRunAt: lastAt}
	if lastStatus != "" {
		out.LastRunStatus = &lastStatus
	}
	return out
}

// pipeErr maps service errors; the first return is non-nil only for a graph error (422).
func (s *Server) pipeErr(c *gin.Context, err error) (*graphProblem, problemResp, bool) {
	var gi *service.GraphInvalidError
	switch {
	case err == nil:
		return nil, problemResp{}, false
	case errors.As(err, &gi):
		gp := &graphProblem{Problem: httpx.Problem{Type: "https://alpham.local/problems/invalid_graph", Title: "Unprocessable Entity",
			Status: http.StatusUnprocessableEntity, Code: "invalid_graph", Detail: "pipeline chưa hợp lệ", RequestID: reqID(c)}, Errors: gi.Errors}
		return gp, problemResp{}, true
	case errors.Is(err, service.ErrBadPipeline), errors.Is(err, service.ErrUnknownTemplate):
		return nil, newProblem(reqID(c), http.StatusBadRequest, "invalid_pipeline", err.Error()), true
	case errors.Is(err, service.ErrSlugTaken):
		return nil, newProblem(reqID(c), http.StatusConflict, "slug_taken", "slug đã được dùng"), true
	case errors.Is(err, service.ErrVersionConflict):
		return nil, newProblem(reqID(c), http.StatusConflict, "version_conflict", "pipeline đã bị sửa ở nơi khác, hãy tải lại"), true
	case errors.Is(err, service.ErrPipelineNotFound):
		return nil, newProblem(reqID(c), http.StatusNotFound, "not_found", "pipeline not found"), true
	case errors.Is(err, errAnalysisNotConfigured), errors.Is(err, errAnalysisUnavailable):
		return nil, s.unavailable(c, err), true
	default:
		return nil, s.internal(c, "pipelines_failed", err), true
	}
}

func (s *Server) AdminListPipelines(ctx context.Context, _ gen.AdminListPipelinesRequestObject) (gen.AdminListPipelinesResponseObject, error) {
	c := ctx.(*gin.Context)
	views, err := s.PipelineSvc.List(c)
	if _, p, bad := s.pipeErr(c, err); bad {
		return p, nil
	}
	out := gen.PipelineList{Items: make([]gen.Pipeline, 0, len(views))}
	for _, v := range views {
		out.Items = append(out.Items, toAPIPipeline(v.Pipeline, v.LastRunStatus, v.LastRunAt))
	}
	return gen.AdminListPipelines200JSONResponse(out), nil
}

func (s *Server) AdminCreatePipeline(ctx context.Context, req gen.AdminCreatePipelineRequestObject) (gen.AdminCreatePipelineResponseObject, error) {
	c := ctx.(*gin.Context)
	actor, _ := middleware.CurrentSession(c)
	var in service.PipelineInput
	var err error
	if req.Body.Template != nil {
		in, err = service.Template(string(*req.Body.Template))
	} else {
		var g []byte
		if req.Body.Graph != nil {
			g, _ = json.Marshal(*req.Body.Graph)
		}
		in = service.PipelineInput{Slug: strOf(req.Body.Slug), Title: strOf(req.Body.Title),
			Description: strOf(req.Body.Description), Graph: g}
	}
	var row db.Pipeline
	if err == nil {
		row, err = s.PipelineSvc.Create(c, actor.UserID, in)
	}
	if gp, p, bad := s.pipeErr(c, err); bad {
		if gp != nil {
			return *gp, nil
		}
		return p, nil
	}
	s.audit(c, actor.UserID, "pipeline.create", uuid.UUID(row.ID.Bytes).String(), map[string]any{"slug": row.Slug})
	return gen.AdminCreatePipeline201JSONResponse(toAPIPipeline(row, "", nil)), nil
}

func (s *Server) AdminGetPipeline(ctx context.Context, req gen.AdminGetPipelineRequestObject) (gen.AdminGetPipelineResponseObject, error) {
	c := ctx.(*gin.Context)
	row, err := s.PipelineSvc.Get(c, pgID(req.Id))
	if _, p, bad := s.pipeErr(c, err); bad {
		return p, nil
	}
	return gen.AdminGetPipeline200JSONResponse(toAPIPipeline(row, "", nil)), nil
}

func (s *Server) AdminUpdatePipeline(ctx context.Context, req gen.AdminUpdatePipelineRequestObject) (gen.AdminUpdatePipelineResponseObject, error) {
	c := ctx.(*gin.Context)
	actor, _ := middleware.CurrentSession(c)
	g, _ := json.Marshal(req.Body.Graph)
	row, err := s.PipelineSvc.Update(c, pgID(req.Id), actor.UserID, req.Body.Version, service.PipelineInput{
		Slug: req.Body.Slug, Title: req.Body.Title, Description: strOf(req.Body.Description), Graph: g})
	if gp, p, bad := s.pipeErr(c, err); bad {
		if gp != nil {
			return *gp, nil
		}
		return p, nil
	}
	s.audit(c, actor.UserID, "pipeline.update", req.Id.String(), map[string]any{"version": row.Version})
	return gen.AdminUpdatePipeline200JSONResponse(toAPIPipeline(row, "", nil)), nil
}

func (s *Server) AdminPatchPipeline(ctx context.Context, req gen.AdminPatchPipelineRequestObject) (gen.AdminPatchPipelineResponseObject, error) {
	c := ctx.(*gin.Context)
	actor, _ := middleware.CurrentSession(c)
	row, err := s.PipelineSvc.SetChat(c, pgID(req.Id), req.Body.EnabledForChat)
	if _, p, bad := s.pipeErr(c, err); bad {
		return p, nil
	}
	s.audit(c, actor.UserID, "pipeline.chat", req.Id.String(), map[string]any{"enabled": req.Body.EnabledForChat})
	return gen.AdminPatchPipeline200JSONResponse(toAPIPipeline(row, "", nil)), nil
}

func (s *Server) AdminDeletePipeline(ctx context.Context, req gen.AdminDeletePipelineRequestObject) (gen.AdminDeletePipelineResponseObject, error) {
	c := ctx.(*gin.Context)
	actor, _ := middleware.CurrentSession(c)
	if _, p, bad := s.pipeErr(c, s.PipelineSvc.Delete(c, pgID(req.Id))); bad {
		return p, nil
	}
	s.audit(c, actor.UserID, "pipeline.delete", req.Id.String(), nil)
	return gen.AdminDeletePipeline204Response{}, nil
}

func (s *Server) AdminListPipelineNodeTypes(ctx context.Context, _ gen.AdminListPipelineNodeTypesRequestObject) (gen.AdminListPipelineNodeTypesResponseObject, error) {
	c := ctx.(*gin.Context)
	if s.Pipelines == nil {
		return s.unavailable(c, errAnalysisNotConfigured), nil
	}
	octx, cancel := s.outgoing(c, 10*time.Second)
	defer cancel()
	res, err := s.Pipelines.ListNodeTypes(octx, &alphamv1.ListNodeTypesRequest{})
	if err != nil {
		return s.unavailable(c, err), nil
	}
	var items []map[string]interface{}
	if err := json.Unmarshal([]byte(res.CatalogJson), &items); err != nil {
		return s.unavailable(c, err), nil
	}
	return gen.AdminListPipelineNodeTypes200JSONResponse(gen.NodeTypeList{Items: items}), nil
}
