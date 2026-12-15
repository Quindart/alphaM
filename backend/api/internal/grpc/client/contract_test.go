//go:build contract

package client

import (
	"context"
	"io"
	"os"
	"testing"
	"time"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
)

func TestContractWithPythonAnalysis(t *testing.T) {
	_, c, err := DialAnalysis(os.Getenv("ANALYSIS_GRPC_ADDR"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(WithIdentity(context.Background(), "u1", "user", "r1"), 10*time.Second)
	defer cancel()
	p, err := c.Ping(ctx, &alphamv1.PingRequest{Message: "x"})
	if err != nil || p.Service != "analysis" {
		t.Fatalf("ping: %v %+v", err, p)
	}
	st, err := c.StreamDemo(ctx, &alphamv1.StreamDemoRequest{Prompt: "contract"})
	if err != nil {
		t.Fatal(err)
	}
	gotDone := false
	for {
		ch, err := st.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		gotDone = gotDone || ch.Done
	}
	if !gotDone {
		t.Fatal("stream ended without done chunk")
	}
}
