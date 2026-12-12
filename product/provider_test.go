package main

import (
	"fmt"
	"path/filepath"
	"testing"

	"pact-contract-test-demo/common/test"

	"github.com/pact-foundation/pact-go/v2/models"
	"github.com/pact-foundation/pact-go/v2/utils"
	"github.com/pact-foundation/pact-go/v2/version"
	"github.com/stretchr/testify/assert"
)

var port, _ = utils.GetFreePort()

// The Provider verification
func TestPactProvider(t *testing.T) {
	version.CheckVersion()

	go runService(port)

	suite := test.NewPactTestSuite("product_service")
	suite.ServiceHostBaseURL = fmt.Sprintf("http://localhost:%d", port)

	err := suite.VerifyContract(t, models.StateHandlers{
		"Product with id `TEST_EXISTING_PRODUCT` exists": func(setup bool, s models.ProviderState) (models.ProviderStateResponse, error) {
			addProduct("TEST_EXISTING_PRODUCT", "The existing product with a wonderful name")
			return nil, nil
		},
		"Product with id `TEST_NONEXISTING_PRODUCT` does not exists": func(setup bool, s models.ProviderState) (models.ProviderStateResponse, error) {
			deleteProduct("TEST_NONEXISTING_PRODUCT")
			return nil, nil
		},
	}, []string{
		filepath.FromSlash("../gateway/pacts/gateway_service-product_service.json"),
	})

	assert.NoError(t, err)
}
