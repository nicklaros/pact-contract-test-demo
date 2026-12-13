package avrodemo

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/pact-foundation/pact-go/v2/provider"
	"github.com/pact-foundation/pact-go/v2/utils"
	"github.com/stretchr/testify/assert"
)

// TestAvroHTTPProvider verifies the Avro HTTP contract between avro_consumer
// and avro_provider.
func TestAvroHTTPProvider(t *testing.T) {
	httpPort, _ := utils.GetFreePort()

	go startAvroProvider(httpPort)

	verifier := provider.NewVerifier()

	err := verifier.VerifyProvider(t, provider.VerifyRequest{
		ProviderBaseURL: fmt.Sprintf("http://127.0.0.1:%d", httpPort),
		Provider:        "avro_provider",
		PactFiles: []string{
			filepath.ToSlash("pacts/avro_consumer-avro_provider.json"),
		},
		DisableColoredOutput: true,
	})

	assert.NoError(t, err)
}

func startAvroProvider(port int) {
	mux := http.NewServeMux()

	mux.HandleFunc("/avro", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Add("Content-Type", "avro/binary;record=Product")

		product := &Product{
			ID:    "TEST_EXISTING_PRODUCT",
			Name:  "The existing product with a wonderful name",
			Stock: 101,
		}

		codec, err := getCodec("product.avsc")
		if err != nil {
			log.Println("ERROR building codec: ", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		binary, err := codec.BinaryFromNative(nil, map[string]any{
			"id":    product.ID,
			"name":  product.Name,
			"stock": product.Stock,
		})
		if err != nil {
			log.Println("ERROR: ", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		if _, err := w.Write(binary); err != nil {
			log.Println("ERROR writing response body: ", err)
		}
	})

	server := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", port),
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
