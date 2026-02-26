package contract

import (
	"context"
	"testing"
	"time"

	controlbackend "github.com/tidy-planet/l4-tunnel/packages/control-backend"
)

type BackendFactory func(t *testing.T) controlbackend.ControlBackend

func RunSuite(t *testing.T, makeBackend BackendFactory) {
	t.Helper()

	t.Run("validate-session", func(t *testing.T) {
		backend := makeBackend(t)

		identity, err := backend.ValidateSession(context.Background(), "token_valid")
		if err != nil {
			t.Fatalf("validate session failed: %v", err)
		}
		if identity.OrgID != "org_01" {
			t.Fatalf("unexpected org id: %s", identity.OrgID)
		}

		if _, err := backend.ValidateSession(context.Background(), "bad_token"); err == nil {
			t.Fatalf("expected invalid token error")
		}
	})

	t.Run("route-and-policy-read", func(t *testing.T) {
		backend := makeBackend(t)

		route, err := backend.GetRoute(context.Background(), controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000})
		if err != nil {
			t.Fatalf("get route failed: %v", err)
		}
		if !route.IsEnabled {
			t.Fatalf("expected route to be enabled")
		}

		policy, err := backend.GetPolicy(context.Background(), controlbackend.Identity{OrgID: "org_01", Subject: "subject_a"}, route.Key)
		if err != nil {
			t.Fatalf("get policy failed: %v", err)
		}
		if !policy.Allow {
			t.Fatalf("expected allow policy for fixture subject")
		}
	})

	t.Run("active-port-mutations", func(t *testing.T) {
		backend := makeBackend(t)
		ctx := context.Background()

		port := controlbackend.ActivePort{Key: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}, Advertiser: "node_01"}
		if err := backend.UpsertActivePort(ctx, port); err != nil {
			t.Fatalf("upsert active port failed: %v", err)
		}
		if err := backend.UpsertActivePort(ctx, port); err != nil {
			t.Fatalf("idempotent upsert failed: %v", err)
		}

		ports, err := backend.ListActivePorts(ctx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
		if err != nil {
			t.Fatalf("list active ports failed: %v", err)
		}
		if len(ports) != 1 {
			t.Fatalf("expected one active port, got %d", len(ports))
		}

		if err := backend.DeleteActivePort(ctx, port.Key, "node_01"); err != nil {
			t.Fatalf("delete active port failed: %v", err)
		}
	})

	t.Run("lease-renewal", func(t *testing.T) {
		backend := makeBackend(t)

		first, err := backend.RenewLease(context.Background(), controlbackend.LeaseRenewal{LeaseID: "lease_01", TTLSecond: 30})
		if err != nil {
			t.Fatalf("renew lease failed: %v", err)
		}
		second, err := backend.RenewLease(context.Background(), controlbackend.LeaseRenewal{LeaseID: "lease_01", TTLSecond: 30})
		if err != nil {
			t.Fatalf("renew lease second pass failed: %v", err)
		}
		if second.ExpiresAtMS <= first.ExpiresAtMS {
			t.Fatalf("expected lease expiry to increase")
		}
	})

	t.Run("subscription-stream", func(t *testing.T) {
		backend := makeBackend(t)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		stream, err := backend.Subscribe(ctx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
		if err != nil {
			t.Fatalf("subscribe failed: %v", err)
		}

		_ = backend.UpsertActivePort(context.Background(), controlbackend.ActivePort{Key: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}, Advertiser: "node_01"})

		select {
		case event := <-stream:
			if event.Topic == "" {
				t.Fatalf("expected non-empty topic")
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for subscription event")
		}
	})
}
