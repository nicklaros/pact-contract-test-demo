package main

import (
	"fmt"
	"path/filepath"
	"testing"

	"pact-contract-test-demo/common/test"

	"github.com/pact-foundation/pact-go/v2/utils"
	"github.com/pact-foundation/pact-go/v2/version"
	"github.com/stretchr/testify/assert"
)

var port, _ = utils.GetFreePort()

// The Provider verification
func TestPactProvider(t *testing.T) {
	version.CheckVersion()

	go runService(port)

	suite := test.NewPactTestSuite("gateway_service")
	suite.ServiceHostBaseURL = fmt.Sprintf("http://localhost:%d", port)

	err := suite.VerifyContract(t, nil, []string{
		filepath.FromSlash("../fe/pacts/fe_service-gateway_service.json"),
	})

	assert.NoError(t, err)
}
