package client

import (
	"context"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// MaxMsgBytes fits a chat request with attachments (conversation cap 20MB raw, base64 ≈ 27MB).
const MaxMsgBytes = 40 << 20

func WithIdentity(ctx context.Context, userID, role, requestID string) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "x-user-id", userID, "x-user-role", role, "x-request-id", requestID)
}

func DialAnalysis(addr string) (*grpc.ClientConn, alphamv1.AnalysisServiceClient, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(MaxMsgBytes), grpc.MaxCallSendMsgSize(MaxMsgBytes)),
		grpc.WithDefaultServiceConfig(`{"methodConfig":[{"name":[{"service":"alpham.v1.AnalysisService","method":"Ping"}],
			"retryPolicy":{"maxAttempts":3,"initialBackoff":"0.1s","maxBackoff":"1s","backoffMultiplier":2,"retryableStatusCodes":["UNAVAILABLE"]}}]}`))
	if err != nil {
		return nil, nil, err
	}
	return conn, alphamv1.NewAnalysisServiceClient(conn), nil
}
