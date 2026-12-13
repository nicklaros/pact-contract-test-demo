package test

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/pact-foundation/pact-go/v2/models"
	"github.com/pact-foundation/pact-go/v2/provider"
)

// PactTestSuite verifies a provider against its consumers' contracts, either
// from a Pact Broker or from local pact files when no broker is configured.
type PactTestSuite struct {
	Provider           string
	ServiceHostBaseURL string
	BrokerURL          string
	BrokerUsername     string
	BrokerPassword     string
	ProviderVersion    string
	ProviderBranch     string
}

// NewPactTestSuite creates a suite for the given provider, reading broker
// settings and git metadata from the environment.
func NewPactTestSuite(providerName string) *PactTestSuite {
	return &PactTestSuite{
		Provider:           providerName,
		ServiceHostBaseURL: getServiceHostBaseURL(),
		BrokerURL:          getPactBrokerHost(),
		BrokerUsername:     getPactBrokerUsername(),
		BrokerPassword:     getPactBrokerPassword(),
		ProviderVersion:    getProviderVersion(),
		ProviderBranch:     getProviderBranch(),
	}
}

// VerifyContract verifies the provider. When a broker URL is configured,
// contracts are fetched from the broker using the recommended selectors and
// the results are published back. Otherwise the given local pact files are
// used.
func (suite *PactTestSuite) VerifyContract(t *testing.T, stateHandlers models.StateHandlers, pactFiles []string) error {
	verifier := provider.NewVerifier()

	request := provider.VerifyRequest{
		ProviderBaseURL:      suite.ServiceHostBaseURL,
		Provider:             suite.Provider,
		ProviderVersion:      suite.ProviderVersion,
		ProviderBranch:       suite.ProviderBranch,
		StateHandlers:        stateHandlers,
		DisableColoredOutput: true,
	}

	if suite.BrokerURL != "" {
		request.BrokerURL = suite.BrokerURL
		request.BrokerUsername = suite.BrokerUsername
		request.BrokerPassword = suite.BrokerPassword
		request.PublishVerificationResults = true
		request.ConsumerVersionSelectors = []provider.Selector{
			&provider.ConsumerVersionSelector{MainBranch: true},
			&provider.ConsumerVersionSelector{DeployedOrReleased: true},
		}

		// Pending pacts: verify new pacts without failing the build on
		// mismatch (set PACT_ENABLE_PENDING=true).
		request.EnablePending = os.Getenv("PACT_ENABLE_PENDING") == "true"

		// WIP pacts: also verify pacts from open feature branches, starting
		// from the given RFC3339 date (set PACT_WIP_SINCE=2026-01-01T00:00:00Z).
		if wipSince := os.Getenv("PACT_WIP_SINCE"); wipSince != "" {
			if t, err := time.Parse(time.RFC3339, wipSince); err == nil {
				request.IncludeWIPPactsSince = &t
			}
		}
	} else {
		request.PactFiles = pactFiles
	}

	return verifier.VerifyProvider(t, request)
}

func getServiceHostBaseURL() string {
	port := os.Getenv("HTTP_SERVER_PORT")
	if port == "" {
		port = "8087"
	}

	return "http://localhost:" + port
}

// getPactBrokerHost returns the broker URL or an empty string when unset, so
// callers can distinguish broker-based verification from local-file mode.
func getPactBrokerHost() string {
	return os.Getenv("PACT_BROKER_URL")
}

func getPactBrokerUsername() string {
	username := os.Getenv("PACT_BROKER_USERNAME")
	if username == "" {
		username = "pact"
	}

	return username
}

func getPactBrokerPassword() string {
	password := os.Getenv("PACT_BROKER_PASSWORD")
	if password == "" {
		password = "mysecret"
	}

	return password
}

func getProviderVersion() string {
	if version := os.Getenv("PACT_PROVIDER_VERSION"); version != "" {
		return version
	}

	if hash, err := getCommitHash(); err == nil {
		return hash
	}

	return "1.0.0"
}

func getProviderBranch() string {
	if branch := os.Getenv("BRANCH_NAME"); branch != "" {
		return branch
	}

	if branch, err := getBranch(); err == nil {
		return branch
	}

	return "master"
}

func getCommitHash() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--short", "HEAD")
	output, err := cmd.CombinedOutput()

	return strings.TrimSpace(string(output)), err
}

func getBranch() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	output, err := cmd.CombinedOutput()

	return strings.TrimSpace(string(output)), err
}
