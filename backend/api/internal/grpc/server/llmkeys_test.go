package server

import (
	"bytes"
	"context"
	"encoding/base64"
	"testing"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/secrets"
	"github.com/alpham/api/internal/service"
	"github.com/alpham/api/internal/testutil"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestLLMKeyServiceRequiresTokenAndServesKeys(t *testing.T) {
	box, _ := secrets.NewBox(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{3}, 32)))
	keys := &service.LLMKeys{Repo: repository.New(testutil.NewPostgres(t)), Box: box}
	ctx := context.Background()
	created, err := keys.Create(ctx, "", []service.NewKey{{Key: "sk-ant-api03-CCCCCCCCCCCCCCCCCCCCzz99"}})
	if err != nil {
		t.Fatal(err)
	}
	srv, lis, err := Serve("127.0.0.1:0", Deps{Keys: keys, InternalToken: "tok-123"})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Stop()
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	c := alphamv1.NewLLMKeyServiceClient(conn)

	if _, err := c.GetLLMKeys(ctx, &alphamv1.GetLLMKeysRequest{Provider: "anthropic"}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: %v", err)
	}
	authed := metadata.AppendToOutgoingContext(ctx, "x-internal-token", "tok-123")
	resp, err := c.GetLLMKeys(authed, &alphamv1.GetLLMKeysRequest{Provider: "anthropic"})
	if err != nil || len(resp.Keys) != 1 || resp.Keys[0].ApiKey != "sk-ant-api03-CCCCCCCCCCCCCCCCCCCCzz99" {
		t.Fatalf("keys: %v %v", resp, err)
	}
	id := resp.Keys[0].Id
	if _, err := c.ReportKeyStatus(authed, &alphamv1.ReportKeyStatusRequest{KeyId: id, Status: "invalid", Error: "authentication_error"}); err != nil {
		t.Fatal(err)
	}
	resp, _ = c.GetLLMKeys(authed, &alphamv1.GetLLMKeysRequest{Provider: "anthropic"})
	if len(resp.Keys) != 0 {
		t.Fatal("invalid key still served")
	}
	if _, err := c.ReportKeyStatus(authed, &alphamv1.ReportKeyStatusRequest{KeyId: id, Status: "nope"}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad status: %v", err)
	}
	_ = created
}
