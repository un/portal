package convex

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
	contract "github.com/un/portal/packages/control-backend/contract"
)

type liveHarness struct {
	Endpoint    string
	Adapter     *Adapter
	Token       string
	Identity    controlbackend.Identity
	Scope       controlbackend.SubscriptionScope
	RouteKey    controlbackend.RouteKey
	Advertiser  string
	PolicyAllow bool
}

func requireLiveHarness(t *testing.T, requireRoute bool) *liveHarness {
	t.Helper()

	if strings.TrimSpace(os.Getenv("LIVE_BACKEND_E2E")) != "1" {
		t.Skip("SKIP (live env not configured): LIVE_BACKEND_E2E is not set to 1")
	}

	endpoint := strings.TrimSpace(os.Getenv("LIVE_CONTROL_BACKEND_ENDPOINT"))
	token := strings.TrimSpace(os.Getenv("LIVE_CONTROL_BACKEND_TOKEN"))
	if endpoint == "" || token == "" {
		t.Skip("SKIP (live env not configured): LIVE_CONTROL_BACKEND_ENDPOINT and LIVE_CONTROL_BACKEND_TOKEN are required")
	}

	client, err := NewClientFactory().Build(ClientConfig{
		DeploymentURL: endpoint,
		Token:         token,
		ClientID:      "control-backend-live-tests",
	})
	if err != nil {
		t.Fatalf("failed to construct live client: %v", err)
	}

	adapter := NewAdapterWithOptions(client, token, AdapterOptions{
		Timeouts: TimeoutPolicy{
			Query:            5 * time.Second,
			Mutation:         5 * time.Second,
			SubscriptionOpen: 5 * time.Second,
			Health:           3 * time.Second,
		},
		Reconnect: ReconnectPolicy{
			InitialBackoff: 100 * time.Millisecond,
			MaxBackoff:     2 * time.Second,
			MaxAttempts:    5,
			JitterFraction: 0,
		},
	})

	identity, err := adapter.ValidateSession(context.Background(), token)
	if err != nil {
		t.Fatalf("live validate session failed: %v", err)
	}

	orgID := valueOrDefault("LIVE_CONTROL_BACKEND_ORG_ID", identity.OrgID)
	networkID := strings.TrimSpace(os.Getenv("LIVE_CONTROL_BACKEND_NETWORK_ID"))
	if requireRoute && networkID == "" {
		t.Skip("SKIP (live env not configured): LIVE_CONTROL_BACKEND_NETWORK_ID is required for route/subscription tests")
	}

	harness := &liveHarness{
		Endpoint: endpoint,
		Adapter:  adapter,
		Token:    token,
		Identity: identity,
		Scope: controlbackend.SubscriptionScope{
			OrgID:     orgID,
			NetworkID: networkID,
		},
		PolicyAllow: parseBoolOrDefault("LIVE_CONTROL_BACKEND_EXPECT_POLICY_ALLOW", true),
	}

	if !requireRoute {
		return harness
	}

	serverNodeID := strings.TrimSpace(os.Getenv("LIVE_CONTROL_BACKEND_SERVER_NODE_ID"))
	if serverNodeID == "" {
		t.Skip("SKIP (live env not configured): LIVE_CONTROL_BACKEND_SERVER_NODE_ID is required for route/subscription tests")
	}

	remotePortRaw := strings.TrimSpace(os.Getenv("LIVE_CONTROL_BACKEND_REMOTE_PORT"))
	if remotePortRaw == "" {
		t.Skip("SKIP (live env not configured): LIVE_CONTROL_BACKEND_REMOTE_PORT is required for route/subscription tests")
	}
	remotePortValue, err := strconv.ParseUint(remotePortRaw, 10, 16)
	if err != nil || remotePortValue == 0 {
		t.Fatalf("invalid LIVE_CONTROL_BACKEND_REMOTE_PORT=%q: must be integer 1..65535", remotePortRaw)
	}

	harness.RouteKey = controlbackend.RouteKey{
		OrgID:        orgID,
		NetworkID:    networkID,
		ServerNodeID: strings.ToLower(serverNodeID),
		RemotePort:   uint16(remotePortValue),
	}
	harness.Advertiser = valueOrDefault("LIVE_CONTROL_BACKEND_ADVERTISER", harness.RouteKey.ServerNodeID)

	return harness
}

func (h *liveHarness) contractFixture() contract.SuiteFixture {
	invalidToken := valueOrDefault("LIVE_CONTROL_BACKEND_INVALID_TOKEN", "invalid-live-token")
	return contract.SuiteFixture{
		ValidToken:     h.Token,
		InvalidToken:   invalidToken,
		ExpectedOrgID:  h.Identity.OrgID,
		RouteKey:       h.RouteKey,
		PolicyIdentity: controlbackend.Identity{OrgID: h.RouteKey.OrgID, Subject: h.Identity.Subject},
		ExpectedPolicy: h.PolicyAllow,
		ActivePort:     controlbackend.ActivePort{Key: h.RouteKey, Advertiser: h.Advertiser, LeaseID: uniqueLeaseID("contract")},
		LeaseRenewal:   controlbackend.LeaseRenewal{LeaseID: uniqueLeaseID("contract-renew"), NodeID: h.Identity.NodeID, TTLSecond: 30},
		SubscriptionScope: controlbackend.SubscriptionScope{
			OrgID:     h.Scope.OrgID,
			NetworkID: h.Scope.NetworkID,
		},
	}
}

func uniqueLeaseID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}

func valueOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return strings.TrimSpace(fallback)
	}
	return value
}

func parseBoolOrDefault(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return parsed
}

func waitForLiveEvent(t *testing.T, stream <-chan controlbackend.Event, timeout time.Duration) controlbackend.Event {
	t.Helper()

	select {
	case event := <-stream:
		return event
	case <-time.After(timeout):
		t.Fatalf("timed out waiting for live event")
		return controlbackend.Event{}
	}
}
