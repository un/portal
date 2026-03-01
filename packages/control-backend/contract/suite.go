package contract

import (
	"context"
	"testing"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
)

type BackendFactory func(t *testing.T) controlbackend.ControlBackend

func RunSuite(t *testing.T, makeBackend BackendFactory) {
	RunSuiteWithFixture(t, makeBackend, DefaultSuiteFixture())
}

type SuiteFixture struct {
	ValidToken        string
	InvalidToken      string
	ExpectedOrgID     string
	RouteKey          controlbackend.RouteKey
	PolicyIdentity    controlbackend.Identity
	ExpectedPolicy    bool
	ActivePort        controlbackend.ActivePort
	LeaseRenewal      controlbackend.LeaseRenewal
	SubscriptionScope controlbackend.SubscriptionScope
}

func DefaultSuiteFixture() SuiteFixture {
	key := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}
	return SuiteFixture{
		ValidToken:     "token_valid",
		InvalidToken:   "bad_token",
		ExpectedOrgID:  "org_01",
		RouteKey:       key,
		PolicyIdentity: controlbackend.Identity{OrgID: "org_01", Subject: "subject_a"},
		ExpectedPolicy: true,
		ActivePort: controlbackend.ActivePort{
			Key:        key,
			Advertiser: "node_01",
		},
		LeaseRenewal:      controlbackend.LeaseRenewal{LeaseID: "lease_01", TTLSecond: 30},
		SubscriptionScope: controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"},
	}
}

func RunSuiteWithFixture(t *testing.T, makeBackend BackendFactory, fixture SuiteFixture) {
	t.Helper()

	t.Run("validate-session", func(t *testing.T) {
		backend := makeBackend(t)

		identity, err := backend.ValidateSession(context.Background(), fixture.ValidToken)
		if err != nil {
			t.Fatalf("validate session failed: %v", err)
		}
		if identity.OrgID != fixture.ExpectedOrgID {
			t.Fatalf("unexpected org id: %s", identity.OrgID)
		}

		if _, err := backend.ValidateSession(context.Background(), fixture.InvalidToken); err == nil {
			t.Fatalf("expected invalid token error")
		}
	})

	t.Run("route-and-policy-read", func(t *testing.T) {
		backend := makeBackend(t)

		route, err := backend.GetRoute(context.Background(), fixture.RouteKey)
		if err != nil {
			t.Fatalf("get route failed: %v", err)
		}
		if !route.IsEnabled {
			t.Fatalf("expected route to be enabled")
		}

		policy, err := backend.GetPolicy(context.Background(), fixture.PolicyIdentity, route.Key)
		if err != nil {
			t.Fatalf("get policy failed: %v", err)
		}
		if policy.Allow != fixture.ExpectedPolicy {
			t.Fatalf("expected policy allow=%t for fixture subject, got allow=%t", fixture.ExpectedPolicy, policy.Allow)
		}
	})

	t.Run("active-port-mutations", func(t *testing.T) {
		backend := makeBackend(t)
		ctx := context.Background()

		port := fixture.ActivePort
		if err := backend.UpsertActivePort(ctx, port); err != nil {
			t.Fatalf("upsert active port failed: %v", err)
		}
		if err := backend.UpsertActivePort(ctx, port); err != nil {
			t.Fatalf("idempotent upsert failed: %v", err)
		}

		ports, err := backend.ListActivePorts(ctx, fixture.SubscriptionScope)
		if err != nil {
			t.Fatalf("list active ports failed: %v", err)
		}
		if len(ports) != 1 {
			t.Fatalf("expected one active port, got %d", len(ports))
		}

		if err := backend.DeleteActivePort(ctx, port.Key, port.Advertiser); err != nil {
			t.Fatalf("delete active port failed: %v", err)
		}
	})

	t.Run("lease-renewal", func(t *testing.T) {
		backend := makeBackend(t)

		first, err := backend.RenewLease(context.Background(), fixture.LeaseRenewal)
		if err != nil {
			t.Fatalf("renew lease failed: %v", err)
		}
		second, err := backend.RenewLease(context.Background(), fixture.LeaseRenewal)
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

		stream, err := backend.Subscribe(ctx, fixture.SubscriptionScope)
		if err != nil {
			t.Fatalf("subscribe failed: %v", err)
		}

		_ = backend.UpsertActivePort(context.Background(), fixture.ActivePort)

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
