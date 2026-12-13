package avrodemo

import (
	"os"

	"github.com/linkedin/goavro/v2"
)

// Product is the Avro message payload used by the consumer and provider tests.
type Product struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Stock int32  `json:"stock"`
}

// getCodec builds an Avro codec from the product schema at schemaPath.
func getCodec(schemaPath string) (*goavro.Codec, error) {
	schema, err := os.ReadFile(schemaPath)
	if err != nil {
		return nil, err
	}

	return goavro.NewCodec(string(schema))
}
