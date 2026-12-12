package main

import (
	"path/filepath"
	"testing"

	"github.com/pact-foundation/pact-go/v2/message"
	"github.com/pact-foundation/pact-go/v2/models"
	"github.com/pact-foundation/pact-go/v2/provider"
	"github.com/pact-foundation/pact-go/v2/version"
	"github.com/stretchr/testify/assert"
)

// TestMessageProvider verifies the message contract between analytics_service
// (consumer) and gateway_service (producer) from the generated message pact.
func TestMessageProvider(t *testing.T) {
	version.CheckVersion()

	verifier := provider.NewVerifier()

	err := verifier.VerifyProvider(t, provider.VerifyRequest{
		// Message verification runs in-process via MessageHandlers; a base URL is
		// still required by the verifier but is never contacted.
		ProviderBaseURL: "http://localhost:8080",
		Provider:        "gateway_service",
		ProviderVersion: "1.0.0",
		PactFiles: []string{
			filepath.FromSlash("../analytics/pacts/analytics_service-gateway_service.json"),
		},
		MessageHandlers: message.Handlers{
			"a product_resolved event": func(states []models.ProviderState) (message.Body, message.Metadata, error) {
				// Read the product id from the provider state so the producer
				// is driven by the contract rather than a hardcoded value.
				productID := "TEST_EXISTING_PRODUCT"
				if len(states) > 0 {
					if id, ok := states[0].Parameters["id"].(string); ok && id != "" {
						productID = id
					}
				}

				return ProductResolved{
						ProductID: productID,
						Name:      "The existing product with a wonderful name",
						Stock:     101,
						Timestamp: "2026-12-12T08:00:00",
					}, message.Metadata{
						"Content-Type": "application/json",
						"eventType":    "product_resolved",
					}, nil
			},
		},
		DisableColoredOutput: true,
	})

	assert.NoError(t, err)
}

// ProductResolved mirrors the analytics consumer's event shape. In a real
// system this would live in a shared contract module.
type ProductResolved struct {
	ProductID string `json:"productId"`
	Name      string `json:"name"`
	Stock     int32  `json:"stock"`
	Timestamp string `json:"timestamp"`
}
