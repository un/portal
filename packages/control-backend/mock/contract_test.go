package mock

import (
	"testing"

	controlbackend "github.com/tidy-planet/l4-tunnel/packages/control-backend"
	contract "github.com/tidy-planet/l4-tunnel/packages/control-backend/contract"
	testfixtures "github.com/tidy-planet/l4-tunnel/packages/test-fixtures"
)

func TestMockBackendContractSuite(t *testing.T) {
	contract.RunSuite(t, func(t *testing.T) controlbackend.ControlBackend {
		t.Helper()
		return storageFromSeed(t, testfixtures.HappyPathControlBackendSeed())
	})
}
