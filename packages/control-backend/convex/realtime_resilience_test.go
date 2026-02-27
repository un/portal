package convex

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"time"

	convexgo "github.com/get-convex/convex-go/convex"
	controlbackend "github.com/un/portal/packages/control-backend"
)

func TestRealtimeDroppedSubscriptionRecovery(t *testing.T) {
	t.Parallel()

	functions := newRealtimeResilienceFunctions(t)
	adapter := NewAdapter(newFlakySubscribeClient(NewFunctionClient(functions)), "token_stream")
	key := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stream, err := adapter.Subscribe(ctx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}

	if err := adapter.UpsertActivePort(context.Background(), controlbackend.ActivePort{Key: key, Advertiser: "node_01"}); err != nil {
		t.Fatalf("seed live event failed: %v", err)
	}
	first := waitForBackendEvent(t, stream)
	if first.Topic != "active-port.upsert" {
		t.Fatalf("expected first event active-port.upsert, got %s", first.Topic)
	}

	if err := functions.PublishPolicyChange(context.Background(), "token_stream", key); err != nil {
		t.Fatalf("publish policy change failed: %v", err)
	}
	if err := functions.PublishTokenRevocation(context.Background(), "token_stream", controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"}); err != nil {
		t.Fatalf("publish token revocation failed: %v", err)
	}

	replayed := waitForBackendEvent(t, stream)
	if replayed.Topic != "policy.change" {
		t.Fatalf("expected replayed policy.change, got %s", replayed.Topic)
	}
	replayedTwo := waitForBackendEvent(t, stream)
	if replayedTwo.Topic != "token.revoke" {
		t.Fatalf("expected replayed token.revoke, got %s", replayedTwo.Topic)
	}

	if err := adapter.DeleteActivePort(context.Background(), key, "node_01"); err != nil {
		t.Fatalf("delete active port failed: %v", err)
	}
	live := waitForBackendEvent(t, stream)
	if live.Topic != "active-port.delete" {
		t.Fatalf("expected live active-port.delete, got %s", live.Topic)
	}
}

func TestRealtimeReconnectOrdering(t *testing.T) {
	t.Parallel()

	functions := newRealtimeResilienceFunctions(t)
	adapter := NewAdapter(newFlakySubscribeClient(NewFunctionClient(functions)), "token_stream")
	key := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stream, err := adapter.Subscribe(ctx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}

	if err := adapter.UpsertActivePort(context.Background(), controlbackend.ActivePort{Key: key, Advertiser: "node_01"}); err != nil {
		t.Fatalf("event 1 failed: %v", err)
	}
	if err := functions.PublishPolicyChange(context.Background(), "token_stream", key); err != nil {
		t.Fatalf("event 2 failed: %v", err)
	}
	if err := functions.PublishTokenRevocation(context.Background(), "token_stream", controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"}); err != nil {
		t.Fatalf("event 3 failed: %v", err)
	}
	if err := adapter.DeleteActivePort(context.Background(), key, "node_01"); err != nil {
		t.Fatalf("event 4 failed: %v", err)
	}
	if err := adapter.UpsertActivePort(context.Background(), controlbackend.ActivePort{Key: key, Advertiser: "node_01"}); err != nil {
		t.Fatalf("event 5 failed: %v", err)
	}

	versions := []string{}
	for len(versions) < 5 {
		event := waitForBackendEvent(t, stream)
		versions = append(versions, event.Version)
	}

	for i := 1; i <= 5; i++ {
		if versions[i-1] != strconv.Itoa(i) {
			t.Fatalf("expected ordered version %d, got %s (versions=%v)", i, versions[i-1], versions)
		}
	}
}

type flakySubscribeClient struct {
	base     *FunctionClient
	dropOnce sync.Once
}

func newFlakySubscribeClient(base *FunctionClient) *flakySubscribeClient {
	return &flakySubscribeClient{base: base}
}

func (c *flakySubscribeClient) Query(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error) {
	return c.base.Query(ctx, name, args)
}

func (c *flakySubscribeClient) Mutation(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error) {
	return c.base.Mutation(ctx, name, args)
}

func (c *flakySubscribeClient) Subscribe(ctx context.Context, name string, args map[string]any) (*convexgo.QuerySubscription, error) {
	subscription, err := c.base.Subscribe(ctx, name, args)
	if err != nil {
		return nil, err
	}

	dropped := false
	c.dropOnce.Do(func() { dropped = true })
	if !dropped {
		return subscription, nil
	}

	updates := make(chan convexgo.Value, 1)
	go func() {
		defer close(updates)
		select {
		case <-ctx.Done():
			return
		case update, ok := <-subscription.Updates():
			if !ok {
				return
			}
			updates <- update
			return
		}
	}()

	return &convexgo.QuerySubscription{UpdatesCh: updates}, nil
}

func newRealtimeResilienceFunctions(t *testing.T) *Functions {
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

	return NewFunctions(store)
}

func waitForBackendEvent(t *testing.T, stream <-chan controlbackend.Event) controlbackend.Event {
	t.Helper()

	select {
	case event := <-stream:
		return event
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for backend event")
		return controlbackend.Event{}
	}
}
