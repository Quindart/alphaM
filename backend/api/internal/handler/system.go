package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/alpham/api/internal/grpc/client"
	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/middleware"
	"github.com/gin-gonic/gin"
)

func (s *Server) outgoing(c *gin.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	sess, _ := middleware.CurrentSession(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
	return client.WithIdentity(ctx, sess.UserID, sess.Role, reqID(c)), cancel
}

// unavailable logs the cause and returns a 502 with a fixed, non-leaking detail.
func (s *Server) unavailable(c *gin.Context, err error) problemResp {
	s.Log.Error("analysis unavailable", "request_id", reqID(c), "err", err)
	return newProblem(reqID(c), http.StatusBadGateway, "analysis_unavailable", "analysis service unavailable")
}

var errAnalysisNotConfigured = errors.New("analysis client not configured")

func (s *Server) SystemPingAnalysis(ctx context.Context, _ gen.SystemPingAnalysisRequestObject) (gen.SystemPingAnalysisResponseObject, error) {
	c := ctx.(*gin.Context)
	if s.Analysis == nil {
		return s.unavailable(c, errAnalysisNotConfigured), nil
	}
	octx, cancel := s.outgoing(c, 5*time.Second)
	defer cancel()
	resp, err := s.Analysis.Ping(octx, &alphamv1.PingRequest{Message: "ping from api"})
	if err != nil {
		return s.unavailable(c, err), nil
	}
	return gen.SystemPingAnalysis200JSONResponse(gen.PingResult{
		Message: resp.Message, Service: resp.Service, ServerTime: resp.ServerTime.AsTime()}), nil
}

func (s *Server) ChatDemoStream(ctx context.Context, req gen.ChatDemoStreamRequestObject) (gen.ChatDemoStreamResponseObject, error) {
	c := ctx.(*gin.Context)
	if s.Analysis == nil {
		return s.unavailable(c, errAnalysisNotConfigured), nil
	}
	octx, cancel := s.outgoing(c, 120*time.Second)
	prompt := ""
	if req.Params.Prompt != nil {
		prompt = *req.Params.Prompt
	}
	stream, err := s.Analysis.StreamDemo(octx, &alphamv1.StreamDemoRequest{Prompt: prompt})
	if err != nil {
		cancel()
		return s.unavailable(c, err), nil
	}
	return sseResp{stream: stream, cancel: cancel, log: s.Log, reqID: reqID(c)}, nil
}
