package mock

import (
	"context"
	"testing"
	"time"

	controlbackend "github.com/tidy-planet/l4-tunnel/packages/control-backend"
)

func TestSubscribeDeliversEventsInDeterministicOrder(t *testing.T) {
	t.Parallel()

	storage := NewStorage()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := storage.Subscribe(ctx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}

	storage.PublishPolicyChange()
	_ = storage.UpsertActivePort(context.Background(), controlbackend.ActivePort{
		Key:        controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000},
		Advertiser: "node_01",
	})
	storage.PublishTokenRevocation()

	e1 := mustReadEvent(t, stream)
	e2 := mustReadEvent(t, stream)
	e3 := mustReadEvent(t, stream)

	if e1.Topic != "policy.change" || e2.Topic != "active-port.upsert" || e3.Topic != "token.revoke" {
		t.Fatalf("unexpected event order: %s, %s, %s", e1.Topic, e2.Topic, e3.Topic)
	}
	if e1.Version != "1" || e2.Version != "2" || e3.Version != "3" {
		t.Fatalf("unexpected event versions: %s, %s, %s", e1.Version, e2.Version, e3.Version)
	}
}

func TestSubscribeFromSupportsReconnectReplay(t *testing.T) {
	t.Parallel()

	storage := NewStorage()
	storage.PublishPolicyChange()
	storage.PublishTokenRevocation()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := storage.SubscribeFrom(ctx, controlbackend.SubscriptionScope{}, 1)
	if err != nil {
		t.Fatalf("subscribe from failed: %v", err)
	}

	event := mustReadEvent(t, stream)
	if event.Topic != "token.revoke" {
		t.Fatalf("expected replay from version 1 to return token.revoke, got %s", event.Topic)
	}
}

func mustReadEvent(t *testing.T, stream <-chan controlbackend.Event) controlbackend.Event {
	t.Helper()

	select {
	case event := <-stream:
		return event
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for event")
		return controlbackend.Event{}
	}
}
