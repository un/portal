package convex

import (
	"context"
	"errors"
	"testing"
	"time"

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

func TestCrossTenantMappingReadAndPolicyBypassAreDenied(t *testing.T) {
	t.Parallel()

	store := NewFunctionStore()
	seedFunctionsStore(t, store)

	fn := NewFunctions(store)
	ctx := context.Background()
	org1Route := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}

	_, err := fn.QueryMapping(ctx, "token_b", org1Route)
	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != controlbackend.ErrorPolicyDenied {
		t.Fatalf("expected policy denied for cross-tenant mapping read, got %s", backendErr.Code)
	}

	err = fn.PublishPolicyChange(ctx, "token_b", org1Route)
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error for cross-tenant policy publish, got %v", err)
	}
	if backendErr.Code != controlbackend.ErrorPolicyDenied {
		t.Fatalf("expected policy denied for policy bypass attempt, got %s", backendErr.Code)
	}
}

func TestRealtimeSubscriptionOrdering(t *testing.T) {
	t.Parallel()

	store := NewFunctionStore()
	seedFunctionsStore(t, store)
	fn := NewFunctions(store)

	scope := controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := fn.Subscribe(ctx, "token_a", scope, "")
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}

	key := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}
	if err := fn.UpsertActivePort(context.Background(), "token_a", controlbackend.ActivePort{Key: key, Advertiser: "node_01"}); err != nil {
		t.Fatalf("upsert active port failed: %v", err)
	}
	if err := fn.PublishPolicyChange(context.Background(), "token_a", key); err != nil {
		t.Fatalf("publish policy change failed: %v", err)
	}
	if err := fn.PublishTokenRevocation(context.Background(), "token_a", scope); err != nil {
		t.Fatalf("publish token revoke failed: %v", err)
	}

	events := readEvents(t, stream, 3)
	expectedTopics := []string{"active-port.upsert", "policy.change", "token.revoke"}
	for i, topic := range expectedTopics {
		if events[i].Topic != topic {
			t.Fatalf("expected event %d topic %q, got %q", i, topic, events[i].Topic)
		}
		expectedVersion := []string{"1", "2", "3"}[i]
		if events[i].Version != expectedVersion {
			t.Fatalf("expected event %d version %s, got %s", i, expectedVersion, events[i].Version)
		}
	}
}

func TestRealtimeReconnectReplaysMissedEvents(t *testing.T) {
	t.Parallel()

	store := NewFunctionStore()
	seedFunctionsStore(t, store)
	fn := NewFunctions(store)
	key := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}

	if err := fn.UpsertActivePort(context.Background(), "token_a", controlbackend.ActivePort{Key: key, Advertiser: "node_01"}); err != nil {
		t.Fatalf("seed event 1 failed: %v", err)
	}
	if err := fn.DeleteActivePort(context.Background(), "token_a", key, "node_01"); err != nil {
		t.Fatalf("seed event 2 failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := fn.Subscribe(ctx, "token_a", controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"}, "1")
	if err != nil {
		t.Fatalf("subscribe from cursor failed: %v", err)
	}

	events := readEvents(t, stream, 1)
	if events[0].Topic != "active-port.delete" {
		t.Fatalf("expected replayed delete event, got %s", events[0].Topic)
	}
	if events[0].Version != "2" {
		t.Fatalf("expected replayed version 2, got %s", events[0].Version)
	}
}

func TestTokenRevocationThenMembershipRevokeDeniesAccessQuickly(t *testing.T) {
	t.Parallel()

	store := NewFunctionStore()
	seedFunctionsStore(t, store)
	store.SeedSession("token_admin", controlbackend.Identity{OrgID: "org_01", Subject: "subject_admin"})
	store.SeedMembership("org_01", "subject_admin", true)

	fn := NewFunctions(store)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	scope := controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"}
	stream, err := fn.Subscribe(ctx, "token_a", scope, "")
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}

	if err := fn.PublishTokenRevocation(context.Background(), "token_admin", scope); err != nil {
		t.Fatalf("publish token revocation failed: %v", err)
	}

	revocation := readEvents(t, stream, 1)[0]
	if revocation.Topic != "token.revoke" {
		t.Fatalf("expected token.revoke event, got %s", revocation.Topic)
	}

	store.SeedMembership("org_01", "subject_a", false)
	_, err = fn.QueryMapping(context.Background(), "token_a", controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000})

	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error after revocation, got %v", err)
	}
	if backendErr.Code != controlbackend.ErrorPolicyDenied {
		t.Fatalf("expected policy denied after membership revocation, got %s", backendErr.Code)
	}
}

func readEvents(t *testing.T, stream <-chan controlbackend.Event, want int) []controlbackend.Event {
	t.Helper()

	out := make([]controlbackend.Event, 0, want)
	for len(out) < want {
		select {
		case event := <-stream:
			out = append(out, event)
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for event %d", len(out)+1)
		}
	}
	return out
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
