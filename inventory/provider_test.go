package main

import (
	"fmt"
	"path/filepath"
	"testing"

	"pact-contract-test-demo/common/test"

	"github.com/pact-foundation/pact-go/v2/utils"
	"github.com/pact-foundation/pact-go/v2/models"
	"github.com/pact-foundation/pact-go/v2/version"
	"github.com/stretchr/testify/assert"
)

var port, _ = utils.GetFreePort()

// The Provider verification
func TestPactProvider(t *testing.T) {
	version.CheckVersion()

	go runService(port)

	suite := test.NewPactTestSuite("inventory_service")
	suite.ServiceHostBaseURL = fmt.Sprintf("http://localhost:%d", port)

	err := suite.VerifyContract(t, models.StateHandlers{
		"Inventory with product id `TEST_EXISTING_PRODUCT` exists": func(setup bool, s models.ProviderState) (models.ProviderStateResponse, error) {
			addInventory("TEST_EXISTING_PRODUCT", 101)
			return nil, nil
		},
	}, []string{
		filepath.FromSlash("../gateway/pacts/gateway_service-inventory_service.json"),
	})

	assert.NoError(t, err)
}
