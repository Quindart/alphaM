package server

import (
	"context"
	"net"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type MarketData struct {
	alphamv1.UnimplementedMarketDataServiceServer
}

func (MarketData) Ping(_ context.Context, in *alphamv1.PingRequest) (*alphamv1.PingResponse, error) {
	return &alphamv1.PingResponse{Message: in.Message, Service: "api", ServerTime: timestamppb.Now()}, nil
}

// New builds the gRPC server with MarketDataService registered.
func New() *grpc.Server {
	s := grpc.NewServer()
	alphamv1.RegisterMarketDataServiceServer(s, MarketData{})
	return s
}

// Serve bind addr và phục vụ trong goroutine; server pool riêng với client pool (spec #1 §4).
func Serve(addr string) (*grpc.Server, net.Listener, error) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, nil, err
	}
	s := New()
	go func() { _ = s.Serve(lis) }()
	return s, lis, nil
}
