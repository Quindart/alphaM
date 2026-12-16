package server

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"testing"

	"github.com/alicebob/miniredis/v2"
	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/secrets"
	"github.com/alpham/api/internal/service"
	"github.com/alpham/api/internal/testutil"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestIntegrationServiceRegisterAndConfigs(t *testing.T) {
	box, _ := secrets.NewBox(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{3}, 32)))
	integ := &service.Integrations{Repo: repository.New(testutil.NewPostgres(t)), Box: box,
		Redis: redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})}
	lis, _ := net.Listen("tcp", "127.0.0.1:0")
	srv := New(Deps{Integrations: integ, InternalToken: "tok-tok-tok-tok-tok-tok-tok-tok-1"})
	go func() { _ = srv.Serve(lis) }()
	defer srv.Stop()
	conn, _ := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer func() { _ = conn.Close() }()
	cl := alphamv1.NewIntegrationServiceClient(conn)

	if _, err := cl.GetProviderConfigs(context.Background(), &alphamv1.GetProviderConfigsRequest{}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: %v", err)
	}
	bad := metadata.AppendToOutgoingContext(context.Background(), "x-internal-token", "wrong-token")
	if _, err := cl.GetProviderConfigs(bad, &alphamv1.GetProviderConfigsRequest{}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("wrong token: %v", err)
	}
	if _, err := cl.RegisterProviders(context.Background(), &alphamv1.RegisterProvidersRequest{}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("register no token: %v", err)
	}
	ctx := metadata.AppendToOutgoingContext(context.Background(), "x-internal-token", "tok-tok-tok-tok-tok-tok-tok-tok-1")
	fields, _ := json.Marshal([]service.FieldSpec{{Key: "api_key", Label: "Key", Type: "secret", Required: true}})
	if _, err := cl.RegisterProviders(ctx, &alphamv1.RegisterProvidersRequest{Providers: []*alphamv1.ProviderSchemaMsg{
		{Id: "dnse", Label: "DNSE", Category: "market", Capabilities: []string{"quotes"}, FieldsJson: string(fields)}}}); err != nil {
		t.Fatal(err)
	}
	k := "secret-9999"
	if _, err := integ.Save(context.Background(), "dnse", "", service.SaveInput{Secrets: map[string]*string{"api_key": &k}}); err != nil {
		t.Fatal(err)
	}
	resp, err := cl.GetProviderConfigs(ctx, &alphamv1.GetProviderConfigsRequest{})
	if err != nil || len(resp.Providers) != 1 || resp.Providers[0].ConfigJson != `{"api_key":"secret-9999"}` || !resp.Providers[0].Enabled {
		t.Fatalf("configs: %v %+v", err, resp)
	}
	if _, err := cl.RegisterProviders(ctx, &alphamv1.RegisterProvidersRequest{Providers: []*alphamv1.ProviderSchemaMsg{
		{Id: "Bad Id", FieldsJson: "[]"}}}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad id: %v", err)
	}
}
