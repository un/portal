package mock

import (
	"context"
	"errors"
	"testing"

	controlbackend "github.com/tidy-planet/l4-tunnel/packages/control-backend"
)

func TestGetRouteReturnsExpectedMapping(t *testing.T) {
	t.Parallel()

	storage := mustStorageWithFixture(t)
	route, err := storage.GetRoute(context.Background(), controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000})
	if err != nil {
		t.Fatalf("expected route mapping, got error: %v", err)
	}
	if !route.IsEnabled {
		t.Fatalf("expected route to be enabled")
	}
}

func TestGetPolicyEnforcesTenantScoping(t *testing.T) {
	t.Parallel()

	storage := mustStorageWithFixture(t)
	_, err := storage.GetPolicy(context.Background(), controlbackend.Identity{OrgID: "org_02", Subject: "subject_a"}, controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000})
	if err == nil {
		t.Fatalf("expected cross-tenant lookup to fail")
	}

	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) || backendErr.Code != controlbackend.ErrorPolicyDenied {
		t.Fatalf("expected policy denied backend error, got %v", err)
	}
}

func TestListActivePortsFiltersByScope(t *testing.T) {
	t.Parallel()

	storage := mustStorageWithFixture(t)
	ports, err := storage.ListActivePorts(context.Background(), controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01", NodeID: "node_01"})
	if err != nil {
		t.Fatalf("expected scoped active ports, got error: %v", err)
	}
	if len(ports) != 1 {
		t.Fatalf("expected 1 active port for scoped lookup, got %d", len(ports))
	}
}

func TestListRoutesByNetworkTenantScoped(t *testing.T) {
	t.Parallel()

	storage := mustStorageWithFixture(t)
	routes, err := storage.ListRoutesByNetwork(context.Background(), "org_01", "net_01")
	if err != nil {
		t.Fatalf("expected routes, got error: %v", err)
	}
	if len(routes) != 1 {
		t.Fatalf("expected 1 route for network scope, got %d", len(routes))
	}
}

func mustStorageWithFixture(t *testing.T) *Storage {
	t.Helper()

	storage, err := NewStorageFromFixture(Fixture{
		Routes: []RouteFixture{
			{Route: controlbackend.RouteMapping{Key: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}, IsEnabled: true}},
			{Route: controlbackend.RouteMapping{Key: controlbackend.RouteKey{OrgID: "org_02", NetworkID: "net_01", ServerNodeID: "node_02", RemotePort: 3000}, IsEnabled: true}},
		},
		Policies: []PolicyFixture{
			{Subject: "subject_a", Route: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}, Policy: controlbackend.Policy{Allow: true, Scope: "network"}},
		},
		Active: []ActivePortFixture{
			{Port: controlbackend.ActivePort{Key: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}, Advertiser: "node_01"}},
			{Port: controlbackend.ActivePort{Key: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_02", RemotePort: 3200}, Advertiser: "node_02"}},
		},
	})
	if err != nil {
		t.Fatalf("failed to load fixture: %v", err)
	}

	return storage
}
