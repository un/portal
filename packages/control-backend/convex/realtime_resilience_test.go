package convex

import (
	"context"
	"strconv"
	"testing"
	"time"

	convexclient "github.com/remcode/convex-go-client"
	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

func TestRealtimeDroppedSubscriptionRecovery(t *testing.T) {
	t.Parallel()

	client := newRealtimeResilienceClient(t)
	key := convexclient.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}
	scope := convexclient.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"}

	firstCtx, firstCancel := context.WithCancel(context.Background())
	stream, err := client.Subscribe(firstCtx, "token_stream", scope, "")
	if err != nil {
		t.Fatalf("first subscribe failed: %v", err)
	}

	if err := client.UpsertActivePort(context.Background(), "token_stream", convexclient.ActivePort{Key: key, Advertiser: "node_01"}); err != nil {
		t.Fatalf("seed live event failed: %v", err)
	}
	firstEvent := waitForClientEvent(t, stream)
	firstCancel()

	if err := client.PublishPolicyChange(context.Background(), "token_stream", key); err != nil {
		t.Fatalf("publish policy change failed: %v", err)
	}
	if err := client.PublishTokenRevocation(context.Background(), "token_stream", scope); err != nil {
		t.Fatalf("publish token revoke failed: %v", err)
	}

	secondCtx, secondCancel := context.WithCancel(context.Background())
	defer secondCancel()
	reconnect, err := client.Subscribe(secondCtx, "token_stream", scope, firstEvent.Version)
	if err != nil {
		t.Fatalf("reconnect subscribe failed: %v", err)
	}

	replayed := waitForClientEvent(t, reconnect)
	if replayed.Topic != "policy.change" {
		t.Fatalf("expected first replayed event policy.change, got %s", replayed.Topic)
	}
	replayedTwo := waitForClientEvent(t, reconnect)
	if replayedTwo.Topic != "token.revoke" {
		t.Fatalf("expected second replayed event token.revoke, got %s", replayedTwo.Topic)
	}

	if err := client.DeleteActivePort(context.Background(), "token_stream", key, "node_01"); err != nil {
		t.Fatalf("delete active port failed: %v", err)
	}
	live := waitForClientEvent(t, reconnect)
	if live.Topic != "active-port.delete" {
		t.Fatalf("expected live delete event, got %s", live.Topic)
	}
}

func TestRealtimeReconnectOrdering(t *testing.T) {
	t.Parallel()

	client := newRealtimeResilienceClient(t)
	key := convexclient.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}
	scope := convexclient.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"}

	if err := client.UpsertActivePort(context.Background(), "token_stream", convexclient.ActivePort{Key: key, Advertiser: "node_01"}); err != nil {
		t.Fatalf("event 1 failed: %v", err)
	}
	if err := client.PublishPolicyChange(context.Background(), "token_stream", key); err != nil {
		t.Fatalf("event 2 failed: %v", err)
	}
	if err := client.PublishTokenRevocation(context.Background(), "token_stream", scope); err != nil {
		t.Fatalf("event 3 failed: %v", err)
	}
	if err := client.DeleteActivePort(context.Background(), "token_stream", key, "node_01"); err != nil {
		t.Fatalf("event 4 failed: %v", err)
	}
	if err := client.UpsertActivePort(context.Background(), "token_stream", convexclient.ActivePort{Key: key, Advertiser: "node_01"}); err != nil {
		t.Fatalf("event 5 failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stream, err := client.Subscribe(ctx, "token_stream", scope, "2")
	if err != nil {
		t.Fatalf("subscribe with cursor failed: %v", err)
	}

	for expectedVersion := 3; expectedVersion <= 5; expectedVersion++ {
		event := waitForClientEvent(t, stream)
		if event.Version != strconv.Itoa(expectedVersion) {
			t.Fatalf("expected version %d in order, got %s", expectedVersion, event.Version)
		}
	}
}

func newRealtimeResilienceClient(t *testing.T) *convexclient.Client {
	t.Helper()

	store := NewFunctionStore()
	store.SeedSession("token_stream", controlbackend.Identity{OrgID: "org_01", Subject: "subject_stream", NodeID: "node_01"})
	store.SeedMembership("org_01", "subject_stream", true)

	route := controlbackend.RouteMapping{
		Key:       controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000},
		TargetID:  "svc_stream",
		LeaseID:   "lease_stream",
		IsEnabled: true,
	}
	if err := store.SeedRoute(route); err != nil {
		t.Fatalf("seed route failed: %v", err)
	}
	if err := store.SeedPolicy("subject_stream", route.Key, controlbackend.Policy{Allow: true, Scope: "network"}); err != nil {
		t.Fatalf("seed policy failed: %v", err)
	}

	functions := NewFunctions(store)
	return convexclient.NewClient(NewFunctionsTransport(functions))
}

func waitForClientEvent(t *testing.T, stream <-chan convexclient.Event) convexclient.Event {
	t.Helper()

	select {
	case event := <-stream:
		return event
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for client event")
		return convexclient.Event{}
	}
}
