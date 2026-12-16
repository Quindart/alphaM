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

// New builds the gRPC server: MarketDataService always, LLMKeyService when d.Keys is set.
func New(d Deps) *grpc.Server {
	s := grpc.NewServer(grpc.UnaryInterceptor(internalAuth(d.InternalToken)))
	alphamv1.RegisterMarketDataServiceServer(s, MarketData{})
	if d.Keys != nil {
		alphamv1.RegisterLLMKeyServiceServer(s, LLMKeyServer{keys: d.Keys})
	}
	if d.Integrations != nil {
		alphamv1.RegisterIntegrationServiceServer(s, IntegrationServer{integ: d.Integrations})
	}
	return s
}

// Serve bind addr và phục vụ trong goroutine; server pool riêng với client pool (spec #1 §4).
func Serve(addr string, d Deps) (*grpc.Server, net.Listener, error) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, nil, err
	}
	s := New(d)
	go func() { _ = s.Serve(lis) }()
	return s, lis, nil
}
