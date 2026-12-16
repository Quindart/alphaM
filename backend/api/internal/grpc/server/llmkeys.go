package server

import (
	"context"
	"crypto/subtle"
	"errors"
	"strings"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Deps struct {
	Keys          *service.LLMKeys
	Integrations  *service.Integrations
	InternalToken string
}

type LLMKeyServer struct {
	alphamv1.UnimplementedLLMKeyServiceServer
	keys *service.LLMKeys
}

func (s LLMKeyServer) GetLLMKeys(ctx context.Context, in *alphamv1.GetLLMKeysRequest) (*alphamv1.GetLLMKeysResponse, error) {
	if in.Provider != service.ProviderAnthropic {
		return nil, status.Error(codes.InvalidArgument, "unknown provider")
	}
	keys, err := s.keys.EnabledPlain(ctx)
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "keys unavailable")
	}
	out := &alphamv1.GetLLMKeysResponse{}
	for _, k := range keys {
		pk := &alphamv1.LLMKey{Id: k.ID, ApiKey: k.APIKey, Priority: k.Priority, Status: k.Status}
		if k.CooldownUntil != nil {
			pk.CooldownUntil = timestamppb.New(*k.CooldownUntil)
		}
		out.Keys = append(out.Keys, pk)
	}
	return out, nil
}

func (s LLMKeyServer) ReportKeyStatus(ctx context.Context, in *alphamv1.ReportKeyStatusRequest) (*alphamv1.ReportKeyStatusResponse, error) {
	r := service.KeyReport{ID: in.KeyId, Status: in.Status, Error: in.Error, Used: in.Used}
	if in.CooldownUntil != nil {
		t := in.CooldownUntil.AsTime()
		r.CooldownUntil = &t
	}
	err := s.keys.Report(ctx, r)
	switch {
	case errors.Is(err, service.ErrInvalidStatus):
		return nil, status.Error(codes.InvalidArgument, "invalid status")
	case errors.Is(err, service.ErrKeyNotFound):
		return nil, status.Error(codes.NotFound, "key not found")
	case err != nil:
		return nil, status.Error(codes.Internal, "report failed")
	}
	return &alphamv1.ReportKeyStatusResponse{}, nil
}

// internalAuth guards LLMKeyService and IntegrationService with x-internal-token. Empty token (dev only; config enforces it in staging/prod) disables the check.
func internalAuth(token string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		guarded := strings.HasPrefix(info.FullMethod, "/alpham.v1.LLMKeyService/") ||
			strings.HasPrefix(info.FullMethod, "/alpham.v1.IntegrationService/")
		if token != "" && guarded {
			md, _ := metadata.FromIncomingContext(ctx)
			got := md.Get("x-internal-token")
			if len(got) != 1 || subtle.ConstantTimeCompare([]byte(got[0]), []byte(token)) != 1 {
				return nil, status.Error(codes.Unauthenticated, "internal token required")
			}
		}
		return h(ctx, req)
	}
}
