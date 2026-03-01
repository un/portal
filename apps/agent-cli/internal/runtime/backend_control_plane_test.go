package runtime

import (
	"context"
	"testing"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
	mockbackend "github.com/un/portal/packages/control-backend/mock"
)

func TestBackendControlPlaneListMappings(t *testing.T) {
	storage := mockbackend.NewStorage()
	if err := storage.UpsertActivePort(context.Background(), controlbackend.ActivePort{
		Key: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 8080}, Advertiser: "node_01", LeaseID: "lease_01",
	}); err != nil {
		t.Fatalf("seed active port: %v", err)
	}

	plane := NewBackendControlPlane(storage, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	mappings, err := plane.ListMappings(context.Background())
	if err != nil {
		t.Fatalf("list mappings failed: %v", err)
	}
	if len(mappings) != 1 {
		t.Fatalf("expected one mapping, got %d", len(mappings))
	}
	if mappings[0].LocalPort != 8080 {
		t.Fatalf("expected mapping local port 8080, got %d", mappings[0].LocalPort)
	}
}

func TestBackendControlPlaneSubscribeEmitsUpdatesFromBackendEvents(t *testing.T) {
	storage := mockbackend.NewStorage()
	if err := storage.UpsertActivePort(context.Background(), controlbackend.ActivePort{
		Key: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 7000}, Advertiser: "node_01", LeaseID: "lease_01",
	}); err != nil {
		t.Fatalf("seed active port: %v", err)
	}

	plane := NewBackendControlPlane(storage, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	updates, err := plane.Subscribe(ctx, "")
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}

	if err := storage.UpsertActivePort(context.Background(), controlbackend.ActivePort{
		Key: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 7001}, Advertiser: "node_01", LeaseID: "lease_02",
	}); err != nil {
		t.Fatalf("upsert next port: %v", err)
	}

	select {
	case update := <-updates:
		if update.ID == "" || update.Revision == 0 {
			t.Fatalf("expected populated update, got %+v", update)
		}
	case <-ctx.Done():
		t.Fatalf("timed out waiting for mapping update")
	}
}
