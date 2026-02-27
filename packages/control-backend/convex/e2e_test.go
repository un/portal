package convex

import (
	"context"
	"testing"
	"time"

	convexclient "github.com/remcode/convex-go-client"
	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

func TestConvexE2EMappingSyncAndRealtimeUpdates(t *testing.T) {
	t.Parallel()

	adapter := newE2EAdapter(t)
	ctx := context.Background()
	key := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 3000}

	route, err := adapter.GetRoute(ctx, key)
	if err != nil {
		t.Fatalf("route sync failed: %v", err)
	}
	if route.TargetID != "svc_tcp_3000" {
		t.Fatalf("unexpected route target: %s", route.TargetID)
	}

	policy, err := adapter.GetPolicy(ctx, controlbackend.Identity{OrgID: "org_01", Subject: "subject_client"}, key)
	if err != nil {
		t.Fatalf("policy read failed: %v", err)
	}
	if !policy.Allow {
		t.Fatalf("expected allow policy for client subject")
	}

	subCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	events, err := adapter.Subscribe(subCtx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}

	if err := adapter.UpsertActivePort(ctx, controlbackend.ActivePort{Key: key, Advertiser: "node_server", LeaseID: "lease_server"}); err != nil {
		t.Fatalf("upsert active port failed: %v", err)
	}
	first := waitForEvent(t, events)
	if first.Topic != "active-port.upsert" {
		t.Fatalf("expected upsert event, got %s", first.Topic)
	}

	activePorts, err := adapter.ListActivePorts(ctx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("list active ports failed: %v", err)
	}
	if len(activePorts) != 1 {
		t.Fatalf("expected one active port after upsert, got %d", len(activePorts))
	}

	if err := adapter.DeleteActivePort(ctx, key, "node_server"); err != nil {
		t.Fatalf("delete active port failed: %v", err)
	}
	second := waitForEvent(t, events)
	if second.Topic != "active-port.delete" {
		t.Fatalf("expected delete event, got %s", second.Topic)
	}

	activePorts, err = adapter.ListActivePorts(ctx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("list active ports after delete failed: %v", err)
	}
	if len(activePorts) != 0 {
		t.Fatalf("expected zero active ports after delete, got %d", len(activePorts))
	}
}

func waitForEvent(t *testing.T, stream <-chan controlbackend.Event) controlbackend.Event {
	t.Helper()

	select {
	case event := <-stream:
		return event
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for realtime update")
		return controlbackend.Event{}
	}
}

func newE2EAdapter(t *testing.T) *Adapter {
	t.Helper()

	store := NewFunctionStore()
	store.SeedSession("token_control", controlbackend.Identity{OrgID: "org_01", Subject: "subject_client", NodeID: "node_client"})
	store.SeedMembership("org_01", "subject_client", true)

	route := controlbackend.RouteMapping{
		Key:       controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 3000},
		TargetID:  "svc_tcp_3000",
		LeaseID:   "lease_server",
		IsEnabled: true,
	}
	if err := store.SeedRoute(route); err != nil {
		t.Fatalf("seed route failed: %v", err)
	}
	if err := store.SeedPolicy("subject_client", route.Key, controlbackend.Policy{Allow: true, Scope: "network"}); err != nil {
		t.Fatalf("seed policy failed: %v", err)
	}

	functions := NewFunctions(store)
	client := convexclient.NewClient(NewFunctionsTransport(functions))
	return NewAdapter(client, "token_control")
}
