package analytics

import (
	"fmt"
	"testing"

	"github.com/pact-foundation/pact-go/v2/matchers"
	"github.com/pact-foundation/pact-go/v2/message/v3"
	"github.com/pact-foundation/pact-go/v2/models"
	"github.com/stretchr/testify/assert"
)

// ProductResolved is the event `gateway_service` emits to a queue whenever a
// product was looked up successfully. The `analytics_service` consumes it.
type ProductResolved struct {
	ProductID string `json:"productId"`
	Name      string `json:"name"`
	Stock     int32  `json:"stock"`
	Timestamp string `json:"timestamp"`
}

// handleProductResolved is the analytics consumer's message handler: it
// returns an error if it cannot process the event.
func handleProductResolved(event ProductResolved) error {
	if event.ProductID == "" || event.Name == "" {
		return fmt.Errorf("invalid product_resolved event: %+v", event)
	}
	return nil
}

// TestMessageConsumer defines the contract for the `product_resolved` event.
func TestMessageConsumer(t *testing.T) {
	pact, err := v3.NewAsynchronousPact(v3.Config{
		Consumer: "analytics_service",
		Provider: "gateway_service",
	})
	assert.NoError(t, err)

	err = pact.AddAsynchronousMessage().
		GivenWithParameter(models.ProviderState{
			Name: "Product with id `TEST_EXISTING_PRODUCT` exists",
			Parameters: map[string]any{
				"id": "TEST_EXISTING_PRODUCT",
			},
		}).
		ExpectsToReceive("a product_resolved event").
		WithMetadata(map[string]string{
			"Content-Type": "application/json",
			"eventType":    "product_resolved",
		}).
		WithJSONContent(matchers.StructMatcher{
			"productId": matchers.Like("TEST_EXISTING_PRODUCT"),
			"name":      matchers.Like("The existing product with a wonderful name"),
			"stock":     matchers.Like(101),
			// A generated value: the provider supplies a timestamp matching the
			// format; the exact value is not fixed in the contract.
			"timestamp": matchers.DateTimeGenerated("2026-12-12T08:00:00", "yyyy-MM-dd'T'HH:mm:ss"),
		}).
		AsType(&ProductResolved{}).
		ConsumedBy(func(m v3.MessageContents) error {
			event, ok := m.Content.(*ProductResolved)
			if !ok {
				return fmt.Errorf("expected message content to be *ProductResolved, got %T", m.Content)
			}
			return handleProductResolved(*event)
		}).
		Verify(t)

	assert.NoError(t, err)
}
