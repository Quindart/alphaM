package handler

import (
	"context"
	"net/http"

	"github.com/alpham/api/internal/handler/gen"
	"github.com/gin-gonic/gin"
)

func (s *Server) SystemPingAnalysis(ctx context.Context, _ gen.SystemPingAnalysisRequestObject) (gen.SystemPingAnalysisResponseObject, error) {
	c := ctx.(*gin.Context)
	return newProblem(reqID(c), http.StatusBadGateway, "analysis_unavailable", "analysis client not configured"), nil
}

func (s *Server) ChatDemoStream(ctx context.Context, _ gen.ChatDemoStreamRequestObject) (gen.ChatDemoStreamResponseObject, error) {
	c := ctx.(*gin.Context)
	return newProblem(reqID(c), http.StatusBadGateway, "analysis_unavailable", "analysis client not configured"), nil
}
