package relay

import (
	"errors"
	"testing"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

func TestRouteTableAllowsPortOverlapAcrossTenants(t *testing.T) {
	t.Parallel()

	table := NewRouteTable()
	now := time.Unix(3000, 0)
	table.now = func() time.Time { return now }

	err := table.Upsert(RouteEntry{
		Key:       controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 8080},
		TenantID:  "org_01",
		SessionID: "session_a",
		TargetID:  "target_a",
	})
	if err != nil {
		t.Fatalf("upsert tenant a: %v", err)
	}

	err = table.Upsert(RouteEntry{
		Key:       controlbackend.RouteKey{OrgID: "org_02", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 8080},
		TenantID:  "org_02",
		SessionID: "session_b",
		TargetID:  "target_b",
	})
	if err != nil {
		t.Fatalf("upsert tenant b: %v", err)
	}

	a, ok, err := table.Get(controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 8080}, "org_01")
	if err != nil || !ok {
		t.Fatalf("get tenant a failed ok=%v err=%v", ok, err)
	}
	b, ok, err := table.Get(controlbackend.RouteKey{OrgID: "org_02", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 8080}, "org_02")
	if err != nil || !ok {
		t.Fatalf("get tenant b failed ok=%v err=%v", ok, err)
	}

	if a.TargetID == b.TargetID {
		t.Fatalf("expected distinct entries per tenant")
	}
}

func TestRouteTableRejectsTenantMismatch(t *testing.T) {
	t.Parallel()

	table := NewRouteTable()
	err := table.Upsert(RouteEntry{
		Key:      controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 443},
		TenantID: "org_02",
	})
	if !errors.Is(err, ErrRouteTenantMismatch) {
		t.Fatalf("expected tenant mismatch, got %v", err)
	}
}

func TestRouteTableGetEnforcesTenantIsolation(t *testing.T) {
	t.Parallel()

	table := NewRouteTable()
	err := table.Upsert(RouteEntry{
		Key:      controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 8443},
		TenantID: "org_01",
	})
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}

	_, _, err = table.Get(controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 8443}, "org_02")
	if !errors.Is(err, ErrRouteTenantMismatch) {
		t.Fatalf("expected tenant mismatch, got %v", err)
	}
}

func TestRouteTableReplaceForSessionAtomic(t *testing.T) {
	t.Parallel()

	table := NewRouteTable()
	err := table.Upsert(RouteEntry{
		Key:       controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000},
		TenantID:  "org_01",
		SessionID: "session_01",
		TargetID:  "old",
	})
	if err != nil {
		t.Fatalf("initial upsert: %v", err)
	}

	err = table.ReplaceForSession("session_01", []RouteEntry{
		{
			Key:      controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 4000},
			TenantID: "org_01",
			TargetID: "new",
		},
	})
	if err != nil {
		t.Fatalf("replace: %v", err)
	}

	_, ok, err := table.Get(controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}, "org_01")
	if err != nil {
		t.Fatalf("get old: %v", err)
	}
	if ok {
		t.Fatalf("expected old route to be removed")
	}

	entry, ok, err := table.Get(controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 4000}, "org_01")
	if err != nil || !ok {
		t.Fatalf("expected new route after replace, ok=%v err=%v", ok, err)
	}
	if entry.TargetID != "new" {
		t.Fatalf("expected new target, got %q", entry.TargetID)
	}
}
