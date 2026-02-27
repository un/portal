package mock

import (
	"testing"

	controlbackend "github.com/un/portal/packages/control-backend"
	contract "github.com/un/portal/packages/control-backend/contract"
	testfixtures "github.com/un/portal/packages/test-fixtures"
)

func TestMockBackendContractSuite(t *testing.T) {
	contract.RunSuite(t, func(t *testing.T) controlbackend.ControlBackend {
		t.Helper()
		return storageFromSeed(t, testfixtures.HappyPathControlBackendSeed())
	})
}
