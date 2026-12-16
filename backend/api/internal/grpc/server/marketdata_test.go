package server

import (
	"context"
	"testing"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestPing(t *testing.T) {
	srv, lis, err := Serve("127.0.0.1:0", Deps{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Stop()
	conn, _ := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer func() { _ = conn.Close() }()
	resp, err := alphamv1.NewMarketDataServiceClient(conn).Ping(context.Background(), &alphamv1.PingRequest{Message: "hi"})
	if err != nil || resp.Message != "hi" || resp.Service != "api" {
		t.Fatalf("%v %+v", err, resp)
	}
}
