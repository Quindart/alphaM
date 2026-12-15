package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/httpx"
	"google.golang.org/grpc"
)

// sseResp streams gRPC chunks as server-sent events. cancel releases the
// outgoing gRPC context (and thus the stream) when the response ends; the
// context is also derived from the request, so a client disconnect cancels it.
type sseResp struct {
	stream grpc.ServerStreamingClient[alphamv1.StreamDemoChunk]
	cancel context.CancelFunc
	log    *slog.Logger
	reqID  string
}

func writeEvent(w http.ResponseWriter, event string, v any) {
	b, _ := json.Marshal(v)
	_, _ = io.WriteString(w, "event: "+event+"\ndata: "+string(b)+"\n\n")
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func (r sseResp) VisitChatDemoStreamResponse(w http.ResponseWriter) error {
	defer r.cancel()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	for {
		chunk, err := r.stream.Recv()
		if errors.Is(err, io.EOF) {
			writeEvent(w, "done", struct{}{})
			return nil
		}
		if err != nil {
			// Headers are already sent: log the cause, emit a generic error event, end the stream.
			r.log.Error("sse stream failed", "request_id", r.reqID, "err", err)
			writeEvent(w, "error", httpx.Problem{Type: "https://alpham.local/problems/stream_failed", Title: "Bad Gateway",
				Status: http.StatusBadGateway, Code: "stream_failed", Detail: "stream interrupted", RequestID: r.reqID})
			return nil
		}
		if chunk.Done {
			writeEvent(w, "done", struct{}{})
			return nil
		}
		writeEvent(w, "token", map[string]string{"text": chunk.Text})
	}
}
