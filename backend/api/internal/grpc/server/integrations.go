package server

import (
	"context"
	"encoding/json"
	"regexp"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var providerIDRe = regexp.MustCompile(`^[a-z][a-z0-9_]{1,40}$`)

type IntegrationServer struct {
	alphamv1.UnimplementedIntegrationServiceServer
	integ *service.Integrations
}

func (s IntegrationServer) RegisterProviders(ctx context.Context, in *alphamv1.RegisterProvidersRequest) (*alphamv1.RegisterProvidersResponse, error) {
	schemas := make([]service.ProviderSchema, 0, len(in.Providers))
	for _, p := range in.Providers {
		if !providerIDRe.MatchString(p.Id) {
			return nil, status.Error(codes.InvalidArgument, "invalid provider id")
		}
		var fields []service.FieldSpec
		if err := json.Unmarshal([]byte(p.FieldsJson), &fields); err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid fields_json")
		}
		schemas = append(schemas, service.ProviderSchema{ID: p.Id, Label: p.Label, Category: p.Category,
			Capabilities: p.Capabilities, Fields: fields})
	}
	if err := s.integ.RegisterSchemas(ctx, schemas); err != nil {
		return nil, status.Error(codes.Internal, "register failed")
	}
	return &alphamv1.RegisterProvidersResponse{}, nil
}

func (s IntegrationServer) GetProviderConfigs(ctx context.Context, _ *alphamv1.GetProviderConfigsRequest) (*alphamv1.GetProviderConfigsResponse, error) {
	plain, err := s.integ.PlainAll(ctx)
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "configs unavailable")
	}
	out := &alphamv1.GetProviderConfigsResponse{}
	for _, p := range plain {
		b, err := json.Marshal(p.Config)
		if err != nil {
			return nil, status.Error(codes.Internal, "encode failed")
		}
		out.Providers = append(out.Providers, &alphamv1.ProviderConfigMsg{Id: p.ID, Enabled: p.Enabled, ConfigJson: string(b)})
	}
	return out, nil
}
