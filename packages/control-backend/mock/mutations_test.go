package mock

import (
	"context"
	"testing"

	controlbackend "github.com/tidy-planet/l4-tunnel/packages/control-backend"
)

func TestUpsertAndDeleteActivePortAreIdempotent(t *testing.T) {
	t.Parallel()

	storage := NewStorage()
	port := controlbackend.ActivePort{
		Key:        controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000},
		Advertiser: "node_01",
	}

	if err := storage.UpsertActivePort(context.Background(), port); err != nil {
		t.Fatalf("upsert failed: %v", err)
	}
	if err := storage.UpsertActivePort(context.Background(), port); err != nil {
		t.Fatalf("idempotent upsert failed: %v", err)
	}

	active, err := storage.ListActivePorts(context.Background(), controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("list active ports failed: %v", err)
	}
	if len(active) != 1 {
		t.Fatalf("expected one active port after idempotent upsert, got %d", len(active))
	}

	if err := storage.DeleteActivePort(context.Background(), port.Key, "node_01"); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if err := storage.DeleteActivePort(context.Background(), port.Key, "node_01"); err != nil {
		t.Fatalf("idempotent delete failed: %v", err)
	}
}

func TestRenewLeaseExtendsConsistently(t *testing.T) {
	t.Parallel()

	storage := NewStorage()
	first, err := storage.RenewLease(context.Background(), controlbackend.LeaseRenewal{LeaseID: "lease_01", TTLSecond: 30})
	if err != nil {
		t.Fatalf("first lease renew failed: %v", err)
	}
	second, err := storage.RenewLease(context.Background(), controlbackend.LeaseRenewal{LeaseID: "lease_01", TTLSecond: 30})
	if err != nil {
		t.Fatalf("second lease renew failed: %v", err)
	}

	if second.ExpiresAtMS <= first.ExpiresAtMS {
		t.Fatalf("expected second lease expiry to increase: first=%d second=%d", first.ExpiresAtMS, second.ExpiresAtMS)
	}
}

func TestEnrollmentStateMutationIsStored(t *testing.T) {
	t.Parallel()

	storage := NewStorage()
	if err := storage.SetEnrollmentState("node_01", true); err != nil {
		t.Fatalf("set enrollment state failed: %v", err)
	}

	snapshot := storage.Snapshot()
	if len(snapshot.Enrollments) != 1 {
		t.Fatalf("expected one enrollment item, got %d", len(snapshot.Enrollments))
	}
	if !snapshot.Enrollments[0].Enrolled {
		t.Fatalf("expected enrollment state true")
	}
}
