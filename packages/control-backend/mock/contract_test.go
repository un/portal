package mock

import (
	"testing"

	controlbackend "github.com/tidy-planet/l4-tunnel/packages/control-backend"
	contract "github.com/tidy-planet/l4-tunnel/packages/control-backend/contract"
)

func TestMockBackendContractSuite(t *testing.T) {
	contract.RunSuite(t, func(t *testing.T) controlbackend.ControlBackend {
		t.Helper()

		storage, err := NewStorageFromFixture(Fixture{
			Identities: []IdentityFixture{{Token: "token_valid", Identity: controlbackend.Identity{OrgID: "org_01", Subject: "subject_a", NodeID: "node_01"}}},
			Routes:     []RouteFixture{{Route: controlbackend.RouteMapping{Key: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}, IsEnabled: true}}},
			Policies:   []PolicyFixture{{Subject: "subject_a", Route: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}, Policy: controlbackend.Policy{Allow: true, Scope: "network"}}},
		})
		if err != nil {
			t.Fatalf("failed to create mock backend fixture: %v", err)
		}

		return storage
	})
}
