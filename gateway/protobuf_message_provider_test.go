package main

import (
	"path/filepath"
	"testing"

	"pact-contract-test-demo/analytics/pb"

	"github.com/pact-foundation/pact-go/v2/message"
	"github.com/pact-foundation/pact-go/v2/models"
	"github.com/pact-foundation/pact-go/v2/provider"
	"github.com/pact-foundation/pact-go/v2/version"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"
)

// TestProtobufMessageProvider verifies the protobuf-encoded product_resolved
// event contract between analytics_service (consumer) and gateway_service
// (producer).
func TestProtobufMessageProvider(t *testing.T) {
	version.CheckVersion()

	verifier := provider.NewVerifier()

	err := verifier.VerifyProvider(t, provider.VerifyRequest{
		// Message verification runs in-process via MessageHandlers; a base URL is
		// still required by the verifier but is never contacted.
		ProviderBaseURL: "http://localhost:8080",
		Provider:        "gateway_service",
		ProviderVersion: "1.0.0",
		PactFiles: []string{
			filepath.FromSlash("../analytics/pacts/protobuf/analytics_service-gateway_service.json"),
		},
		MessageHandlers: message.Handlers{
			"a protobuf product_resolved event": func(states []models.ProviderState) (message.Body, message.Metadata, error) {
				// Read the product id from the provider state, consistent with
				// the JSON message provider.
				productID := "TEST_EXISTING_PRODUCT"
				if len(states) > 0 {
					if id, ok := states[0].Parameters["id"].(string); ok && id != "" {
						productID = id
					}
				}

				// Marshal the event to protobuf binary; the verifier matches it
				// against the contract using the protobuf plugin.
				event := &pb.ProductResolved{
					ProductId: productID,
					Name:      "The existing product with a wonderful name",
					Stock:     101,
				}
				body, err := proto.Marshal(event)
				if err != nil {
					return nil, nil, err
				}

				return body, message.Metadata{
					// The content type must identify the protobuf message type so
					// the plugin can decode it correctly.
					"contentType": "application/protobuf;message=.demo.ProductResolved",
				}, nil
			},
		},
		DisableColoredOutput: true,
	})

	assert.NoError(t, err)
}
