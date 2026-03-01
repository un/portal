package convex

import (
	"testing"

	controlbackend "github.com/un/portal/packages/control-backend"
	contract "github.com/un/portal/packages/control-backend/contract"
	testfixtures "github.com/un/portal/packages/test-fixtures"
)

func TestConvexAdapterContractSuite(t *testing.T) {
	t.Run("mode=mock", func(t *testing.T) {
		contract.RunSuite(t, func(t *testing.T) controlbackend.ControlBackend {
			t.Helper()
			return adapterFromSeed(t, testfixtures.HappyPathControlBackendSeed())
		})
	})

	t.Run("mode=live", func(t *testing.T) {
		harness := requireLiveHarness(t, true)
		fixture := harness.contractFixture()
		contract.RunSuiteWithFixture(t, func(t *testing.T) controlbackend.ControlBackend {
			t.Helper()
			return harness.Adapter
		}, fixture)
	})
}

func adapterFromSeed(t *testing.T, seed testfixtures.ControlBackendSeed) *Adapter {
	t.Helper()

	store := NewFunctionStore()

	for _, user := range seed.Users {
		store.SeedSession(user.Token, user.Identity)
		store.SeedMembership(user.Identity.OrgID, user.Identity.Subject, true)
	}
	for _, route := range seed.Routes {
		if err := store.SeedRoute(route); err != nil {
			t.Fatalf("seed route failed: %v", err)
		}
	}
	for _, policy := range seed.Policies {
		if err := store.SeedPolicy(policy.Subject, policy.Key, policy.Policy); err != nil {
			t.Fatalf("seed policy failed: %v", err)
		}
	}
	for _, activePort := range seed.ActivePorts {
		if err := store.SeedActivePort(activePort); err != nil {
			t.Fatalf("seed active port failed: %v", err)
		}
	}
	for _, lease := range seed.Leases {
		store.SeedLease(lease)
	}

	functions := NewFunctions(store)
	client := NewFunctionClient(functions)
	return NewAdapter(client, "token_valid")
}
