package analytics

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"pact-contract-test-demo/analytics/pb"

	"github.com/pact-foundation/pact-go/v2/message/v4"
	"github.com/pact-foundation/pact-go/v2/models"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"
)

// TestProtobufMessageConsumer defines a message contract where the event is
// encoded as protobuf (not JSON). The protobuf plugin reads the schema and
// generates/matches the message from the matching expressions.
func TestProtobufMessageConsumer(t *testing.T) {
	pact, err := v4.NewAsynchronousPact(v4.Config{
		Consumer: "analytics_service",
		Provider: "gateway_service",
		PactDir:  filepath.Join("pacts", "protobuf"),
	})
	assert.NoError(t, err)

	dir, err := os.Getwd()
	assert.NoError(t, err)
	protoPath := filepath.ToSlash(filepath.Join(dir, "product_resolved.proto"))

	// The interaction is expressed using the protobuf plugin's own matching
	// language, referencing the .proto schema and message type.
	protoMessage := `{
		"pact:proto": "` + protoPath + `",
		"pact:message-type": "ProductResolved",
		"pact:content-type": "application/protobuf",

		"product_id": "notEmpty('TEST_EXISTING_PRODUCT')",
		"name": "notEmpty('The existing product with a wonderful name')",
		"stock": "matching(number, 101)"
	}`

	err = pact.AddAsynchronousMessage().
		GivenWithParameter(models.ProviderState{
			Name: "Product with id `TEST_EXISTING_PRODUCT` exists",
			Parameters: map[string]any{
				"id": "TEST_EXISTING_PRODUCT",
			},
		}).
		ExpectsToReceive("a protobuf product_resolved event").
		UsingPlugin(v4.PluginConfig{
			Plugin:  "protobuf",
			Version: "0.8.1",
		}).
		WithContents(protoMessage, "application/protobuf").
		ExecuteTest(t, func(m v4.AsynchronousMessage) error {
			// Decode the reified protobuf bytes and assert the fields, so the
			// consumer is actually exercised against the generated payload.
			event := &pb.ProductResolved{}
			if err := proto.Unmarshal(m.Contents, event); err != nil {
				return fmt.Errorf("unmarshal protobuf message: %w", err)
			}

			assert.Equal(t, "TEST_EXISTING_PRODUCT", event.GetProductId())
			assert.Equal(t, "The existing product with a wonderful name", event.GetName())
			assert.Equal(t, int32(101), event.GetStock())

			return nil
		})

	assert.NoError(t, err)
}
