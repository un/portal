package convex

import (
	"context"
	"errors"
	"testing"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

func TestQueryAndMutationContracts(t *testing.T) {
	t.Parallel()

	store := NewFunctionStore()
	seedFunctionsStore(t, store)

	fn := NewFunctions(store)
	ctx := context.Background()

	routeKey := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}

	route, err := fn.QueryMapping(ctx, "token_a", routeKey)
	if err != nil {
		t.Fatalf("query mapping failed: %v", err)
	}
	if route.TargetID != "target_01" {
		t.Fatalf("unexpected target id: %s", route.TargetID)
	}

	policy, err := fn.QueryPolicy(ctx, "token_a", routeKey)
	if err != nil {
		t.Fatalf("query policy failed: %v", err)
	}
	if !policy.Allow {
		t.Fatalf("expected allow policy")
	}

	if err := fn.UpsertActivePort(ctx, "token_a", controlbackend.ActivePort{Key: routeKey, Advertiser: "NODE_01", LeaseID: "lease_01"}); err != nil {
		t.Fatalf("upsert active port failed: %v", err)
	}
	if err := fn.UpsertActivePort(ctx, "token_a", controlbackend.ActivePort{Key: routeKey, Advertiser: "node_01", LeaseID: "lease_01"}); err != nil {
		t.Fatalf("idempotent upsert failed: %v", err)
	}

	ports, err := fn.ListActivePorts(ctx, "token_a", controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("list active ports failed: %v", err)
	}
	if len(ports) != 1 {
		t.Fatalf("expected exactly one active port, got %d", len(ports))
	}

	if err := fn.DeleteActivePort(ctx, "token_a", routeKey, "node_01"); err != nil {
		t.Fatalf("delete active port failed: %v", err)
	}
	if err := fn.DeleteActivePort(ctx, "token_a", routeKey, "node_01"); err != nil {
		t.Fatalf("idempotent delete failed: %v", err)
	}

	first, err := fn.RenewLease(ctx, "token_a", "org_01", controlbackend.LeaseRenewal{LeaseID: "lease_01", TTLSecond: 30})
	if err != nil {
		t.Fatalf("renew lease failed: %v", err)
	}
	second, err := fn.RenewLease(ctx, "token_a", "org_01", controlbackend.LeaseRenewal{LeaseID: "lease_01", TTLSecond: 30})
	if err != nil {
		t.Fatalf("second renew lease failed: %v", err)
	}
	if second.ExpiresAtMS <= first.ExpiresAtMS {
		t.Fatalf("expected lease expiry to increase")
	}
}

func TestQueriesAndMutationsDenyUnauthorizedAccess(t *testing.T) {
	t.Parallel()

	store := NewFunctionStore()
	seedFunctionsStore(t, store)

	fn := NewFunctions(store)
	ctx := context.Background()
	routeKey := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}

	if _, err := fn.QueryMapping(ctx, "bad_token", routeKey); err == nil {
		t.Fatalf("expected query mapping to fail for invalid token")
	}

	err := fn.UpsertActivePort(ctx, "token_b", controlbackend.ActivePort{Key: routeKey, Advertiser: "node_01"})
	if err == nil {
		t.Fatalf("expected cross-tenant upsert to be denied")
	}

	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != controlbackend.ErrorPolicyDenied {
		t.Fatalf("expected policy denied, got %s", backendErr.Code)
	}
}

func seedFunctionsStore(t *testing.T, store *FunctionStore) {
	t.Helper()

	store.SeedSession("token_a", controlbackend.Identity{OrgID: "org_01", Subject: "subject_a"})
	store.SeedSession("token_b", controlbackend.Identity{OrgID: "org_02", Subject: "subject_b"})

	store.SeedMembership("org_01", "subject_a", true)
	store.SeedMembership("org_02", "subject_b", true)

	route := controlbackend.RouteMapping{
		Key:       controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000},
		TargetID:  "target_01",
		LeaseID:   "lease_01",
		IsEnabled: true,
	}
	if err := store.SeedRoute(route); err != nil {
		t.Fatalf("seed route: %v", err)
	}

	if err := store.SeedPolicy("subject_a", route.Key, controlbackend.Policy{Allow: true, Scope: "org"}); err != nil {
		t.Fatalf("seed policy: %v", err)
	}
}
