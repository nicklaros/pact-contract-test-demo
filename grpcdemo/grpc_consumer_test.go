package grpcdemo

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"pact-contract-test-demo/grpcdemo/pb"

	"github.com/pact-foundation/pact-go/v2/message/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// TestGrpcConsumer defines the gRPC contract for ProductService.GetProduct.
func TestGrpcConsumer(t *testing.T) {
	pact, err := v4.NewSynchronousPact(v4.Config{
		Consumer: "grpc_consumer",
		Provider: "grpc_provider",
		PactDir:  filepath.Join("pacts"),
	})
	require.NoError(t, err)

	dir, err := os.Getwd()
	require.NoError(t, err)
	protoPath := filepath.ToSlash(filepath.Join(dir, "product.proto"))

	grpcInteraction := `{
		"pact:proto": "` + protoPath + `",
		"pact:proto-service": "ProductService/GetProduct",
		"pact:content-type": "application/protobuf",
		"request": {
			"id": "notEmpty('TEST_EXISTING_PRODUCT')"
		},
		"response": {
			"id": "notEmpty('TEST_EXISTING_PRODUCT')",
			"name": "notEmpty('The existing product with a wonderful name')",
			"stock": "matching(number, 101)"
		}
	}`

	err = pact.AddSynchronousMessage("ProductService.GetProduct").
		Given("Product with id `TEST_EXISTING_PRODUCT` exists").
		UsingPlugin(v4.PluginConfig{
			Plugin:  "protobuf",
			Version: "0.8.1",
		}).
		WithContents(grpcInteraction, "application/protobuf").
		StartTransport("grpc", "127.0.0.1", nil).
		ExecuteTest(t, func(transport v4.TransportConfig, _ v4.SynchronousMessage) error {
			conn, err := grpc.NewClient(
				fmt.Sprintf("127.0.0.1:%d", transport.Port),
				grpc.WithTransportCredentials(insecure.NewCredentials()),
			)
			require.NoError(t, err)
			defer func() { _ = conn.Close() }()

			client := pb.NewProductServiceClient(conn)
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			resp, err := client.GetProduct(ctx, &pb.GetProductRequest{Id: "TEST_EXISTING_PRODUCT"})
			require.NoError(t, err)

			assert.Equal(t, "TEST_EXISTING_PRODUCT", resp.GetId())
			assert.Equal(t, "The existing product with a wonderful name", resp.GetName())
			assert.Equal(t, int32(101), resp.GetStock())

			return nil
		})

	assert.NoError(t, err)
}
