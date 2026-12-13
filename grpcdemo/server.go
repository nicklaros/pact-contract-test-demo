package grpcdemo

import (
	"context"

	"pact-contract-test-demo/grpcdemo/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// productServer is a minimal gRPC ProductService implementation used by the
// provider verification test.
type productServer struct {
	pb.UnimplementedProductServiceServer
}

// NewProductServer returns a ProductService server with a hardcoded catalog.
func NewProductServer() pb.ProductServiceServer {
	return &productServer{}
}

// GetProduct returns the product for the given id, or NotFound.
func (s *productServer) GetProduct(_ context.Context, req *pb.GetProductRequest) (*pb.GetProductResponse, error) {
	if req.GetId() != "TEST_EXISTING_PRODUCT" {
		return nil, status.Errorf(codes.NotFound, "product not found: %s", req.GetId())
	}

	return &pb.GetProductResponse{
		Id:    "TEST_EXISTING_PRODUCT",
		Name:  "The existing product with a wonderful name",
		Stock: 101,
	}, nil
}
