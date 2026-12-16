package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/alpham/api/internal/grpc/client"
	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/httpx"
	"github.com/alpham/api/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

const pipelineRunTimeout = 90 * time.Second

type pipelineSSE struct {
	s       *Server
	stream  grpc.ServerStreamingClient[alphamv1.PipelineEvent]
	ctx     context.Context
	runID   pgtype.UUID
	reqID   string
	release func()
}

func rawOrNull(s string) json.RawMessage {
	if s == "" {
		return json.RawMessage("null")
	}
	return json.RawMessage(s)
}

func (r *pipelineSSE) VisitAdminRunPipelineResponse(w http.ResponseWriter) error {
	defer r.release()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	writeEvent(w, "run", map[string]string{"run_id": uuid.UUID(r.runID.Bytes).String()})
	status, nodes, errMsg := "error", "{}", ""
	// The run row is closed with a fresh context: the request context may already be cancelled.
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := r.s.PipelineSvc.FinishRun(ctx, r.runID, status, []byte(nodes), errMsg); err != nil {
			r.s.Log.Error("finish pipeline run failed", "request_id", r.reqID, "err", err)
		}
	}()
	for {
		ev, err := r.stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			r.s.Log.Error("pipeline stream failed", "request_id", r.reqID, "err", err)
			status, errMsg = "error", "luồng chạy bị ngắt"
			if grpcstatus.Code(err) == codes.Canceled || errors.Is(err, context.Canceled) || errors.Is(r.ctx.Err(), context.Canceled) {
				status = "cancelled"
			}
			writeEvent(w, "error", httpx.Problem{Type: "https://alpham.local/problems/stream_failed", Title: "Bad Gateway",
				Status: http.StatusBadGateway, Code: "stream_failed", Detail: "stream interrupted", RequestID: r.reqID})
			return nil
		}
		switch e := ev.Event.(type) {
		case *alphamv1.PipelineEvent_NodeStarted:
			writeEvent(w, "node_started", map[string]string{"node_id": e.NodeStarted.NodeId})
		case *alphamv1.PipelineEvent_NodeFinished:
			f := e.NodeFinished
			writeEvent(w, "node_finished", struct {
				NodeID  string          `json:"node_id"`
				Status  string          `json:"status"`
				Ms      int32           `json:"ms"`
				Rows    int32           `json:"rows"`
				Preview json.RawMessage `json:"preview"`
				Error   string          `json:"error"`
			}{f.NodeId, f.Status, f.Ms, f.Rows, rawOrNull(f.PreviewJson), f.Error})
		case *alphamv1.PipelineEvent_Output:
			writeEvent(w, "output", struct {
				NodeID string          `json:"node_id"`
				Block  json.RawMessage `json:"block"`
			}{e.Output.NodeId, rawOrNull(e.Output.BlockJson)})
		case *alphamv1.PipelineEvent_Invalid:
			errs := make([]map[string]string, 0, len(e.Invalid.Errors))
			for _, ge := range e.Invalid.Errors {
				errs = append(errs, map[string]string{"node_id": ge.NodeId, "port": ge.Port, "message": ge.Message})
			}
			status, errMsg = "error", "pipeline chưa hợp lệ"
			writeEvent(w, "invalid", map[string]any{"errors": errs})
		case *alphamv1.PipelineEvent_Done:
			status, nodes = e.Done.Status, e.Done.NodesJson
			writeEvent(w, "done", map[string]string{"status": e.Done.Status})
		}
	}
}

func (s *Server) AdminRunPipeline(ctx context.Context, req gen.AdminRunPipelineRequestObject) (gen.AdminRunPipelineResponseObject, error) {
	c := ctx.(*gin.Context)
	if s.Pipelines == nil {
		return s.unavailable(c, errAnalysisNotConfigured), nil
	}
	p, err := s.PipelineSvc.Get(c, pgID(req.Id))
	if _, prob, bad := s.pipeErr(c, err); bad {
		return prob, nil
	}
	params := []byte("{}")
	if req.Body.Params != nil {
		params, _ = json.Marshal(*req.Body.Params)
	}
	sess, _ := middleware.CurrentSession(c)
	run, err := s.PipelineSvc.StartRun(c, p, "manual", sess.UserID, params)
	if err != nil {
		return s.internal(c, "run_failed", err), nil
	}
	runKey := uuid.UUID(run.ID.Bytes).String()
	rctx, release, _ := s.Runs.Start(c.Request.Context(), runKey)
	octx, cancel := context.WithTimeout(rctx, pipelineRunTimeout)
	octx = client.WithIdentity(octx, sess.UserID, sess.Role, reqID(c))
	done := func() { cancel(); release() }
	stream, err := s.Pipelines.RunPipeline(octx, &alphamv1.RunPipelineRequest{GraphJson: string(p.Graph),
		ParamsJson: string(params), Trigger: "manual"})
	if err != nil {
		done()
		fctx, fcancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = s.PipelineSvc.FinishRun(fctx, run.ID, "error", nil, "không gọi được analysis")
		fcancel()
		return s.unavailable(c, err), nil
	}
	s.audit(c, sess.UserID, "pipeline.run", req.Id.String(), map[string]any{"run_id": runKey})
	return &pipelineSSE{s: s, stream: stream, ctx: octx, runID: run.ID, reqID: reqID(c), release: done}, nil
}

func (s *Server) AdminCancelPipelineRun(ctx context.Context, req gen.AdminCancelPipelineRunRequestObject) (gen.AdminCancelPipelineRunResponseObject, error) {
	c := ctx.(*gin.Context)
	if !s.Runs.Cancel(req.RunId.String()) {
		return newProblem(reqID(c), http.StatusNotFound, "not_found", "run not running"), nil
	}
	return gen.AdminCancelPipelineRun204Response{}, nil
}

func (s *Server) AdminListPipelineRuns(ctx context.Context, req gen.AdminListPipelineRunsRequestObject) (gen.AdminListPipelineRunsResponseObject, error) {
	c := ctx.(*gin.Context)
	if _, err := s.PipelineSvc.Get(c, pgID(req.Id)); err != nil {
		if _, prob, bad := s.pipeErr(c, err); bad {
			return prob, nil
		}
	}
	limit := int32(20)
	if req.Params.Limit != nil {
		limit = int32(*req.Params.Limit)
	}
	rows, err := s.PipelineSvc.Runs(c, pgID(req.Id), limit)
	if err != nil {
		return s.internal(c, "query_failed", err), nil
	}
	out := gen.PipelineRunList{Items: make([]gen.PipelineRun, 0, len(rows))}
	for _, r := range rows {
		var params, nodes map[string]interface{}
		_ = json.Unmarshal(r.Params, &params)
		_ = json.Unmarshal(r.NodeResults, &nodes)
		item := gen.PipelineRun{Id: uuid.UUID(r.ID.Bytes), PipelineVersion: r.PipelineVersion,
			Trigger: gen.PipelineRunTrigger(r.Trigger), Status: gen.PipelineRunStatus(r.Status), Params: params,
			NodeResults: nodes, Error: r.Error, StartedAt: r.StartedAt.Time}
		if r.FinishedAt.Valid {
			t := r.FinishedAt.Time
			item.FinishedAt = &t
		}
		out.Items = append(out.Items, item)
	}
	return gen.AdminListPipelineRuns200JSONResponse(out), nil
}
