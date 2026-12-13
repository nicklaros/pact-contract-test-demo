package avrodemo

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/pact-foundation/pact-go/v2/consumer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAvroHTTPConsumer defines the Avro-encoded HTTP contract for a product
// lookup, using the avro plugin.
func TestAvroHTTPConsumer(t *testing.T) {
	mockProvider, err := consumer.NewV4Pact(consumer.MockHTTPProviderConfig{
		Consumer: "avro_consumer",
		Provider: "avro_provider",
		PactDir:  filepath.Join("pacts"),
	})
	require.NoError(t, err)

	dir, err := os.Getwd()
	require.NoError(t, err)
	avscPath := filepath.ToSlash(filepath.Join(dir, "product.avsc"))

	avroResponse := `{
		"pact:avro": "` + avscPath + `",
		"pact:record-name": "Product",
		"pact:content-type": "avro/binary",
		"id": "notEmpty('TEST_EXISTING_PRODUCT')",
		"name": "notEmpty('The existing product with a wonderful name')",
		"stock": "matching(number, 101)"
	}`

	err = mockProvider.
		AddInteraction().
		UponReceiving("A request to get a product as Avro").
		UsingPlugin(consumer.PluginConfig{
			Plugin:  "avro",
			Version: "0.1.4",
		}).
		WithRequest("GET", "/avro").
		WillRespondWith(200, func(res *consumer.V4InteractionWithPluginResponseBuilder) {
			res.PluginContents("avro/binary", avroResponse)
		}).
		ExecuteTest(t, func(msc consumer.MockServerConfig) error {
			resp, err := callAvroService(msc, avscPath)
			require.NoError(t, err)

			assert.Equal(t, "TEST_EXISTING_PRODUCT", resp.ID)
			assert.Equal(t, "The existing product with a wonderful name", resp.Name)
			assert.Equal(t, int32(101), resp.Stock)

			return nil
		})

	assert.NoError(t, err)
}

func callAvroService(msc consumer.MockServerConfig, schemaPath string) (*Product, error) {
	client := &http.Client{}
	req := &http.Request{
		Method: http.MethodGet,
		URL: &url.URL{
			Host:   fmt.Sprintf("%s:%d", msc.Host, msc.Port),
			Scheme: "http",
			Path:   "/avro",
		},
		Header: make(http.Header),
	}
	req.Header.Set("Content-Type", "avro/binary;record=Product")

	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling the avro service: %w", err)
	}
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("reading the avro response: %w", err)
	}

	codec, err := getCodec(schemaPath)
	if err != nil {
		return nil, fmt.Errorf("building avro codec: %w", err)
	}

	native, _, err := codec.NativeFromBinary(body)
	if err != nil {
		return nil, fmt.Errorf("decoding the avro response: %w", err)
	}

	fields, ok := native.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected avro record to decode to map[string]any, got %T", native)
	}

	return &Product{
		ID:    fields["id"].(string),
		Name:  fields["name"].(string),
		Stock: fields["stock"].(int32),
	}, nil
}
