package grpcdemo

import (
	"fmt"
	"log"
	"net"
	"path/filepath"
	"testing"

	"pact-contract-test-demo/grpcdemo/pb"

	"github.com/pact-foundation/pact-go/v2/models"
	"github.com/pact-foundation/pact-go/v2/provider"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
)

// TestGrpcProvider verifies the gRPC contract between grpc_consumer and
// grpc_provider.
func TestGrpcProvider(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	assert.NoError(t, err)
	port := lis.Addr().(*net.TCPAddr).Port

	grpcServer := grpc.NewServer()
	pb.RegisterProductServiceServer(grpcServer, NewProductServer())
	go serveGrpc(grpcServer, lis)
	t.Cleanup(func() {
		grpcServer.GracefulStop()
		_ = lis.Close()
	})

	verifier := provider.NewVerifier()

	err = verifier.VerifyProvider(t, provider.VerifyRequest{
		ProviderBaseURL: fmt.Sprintf("http://127.0.0.1:%d", port),
		Transports: []provider.Transport{
			{
				Protocol: "grpc",
				Port:     uint16(port),
			},
		},
		Provider: "grpc_provider",
		PactFiles: []string{
			filepath.FromSlash("../grpcdemo/pacts/grpc_consumer-grpc_provider.json"),
		},
		StateHandlers: models.StateHandlers{
			"Product with id `TEST_EXISTING_PRODUCT` exists": func(_ bool, _ models.ProviderState) (models.ProviderStateResponse, error) {
				// The in-process server's catalog is static; in a real system
				// this would seed a database or cache.
				return nil, nil
			},
		},
		DisableColoredOutput: true,
	})

	assert.NoError(t, err)
}

func serveGrpc(grpcServer *grpc.Server, lis net.Listener) {
	if err := grpcServer.Serve(lis); err != nil {
		log.Printf("grpc serve: %v", err)
	}
}
