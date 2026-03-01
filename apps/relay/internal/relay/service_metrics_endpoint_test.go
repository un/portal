package relay

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
	"github.com/un/portal/packages/control-backend/mock"
)

func TestMetricsEndpointExposesRelaySeries(t *testing.T) {
	t.Parallel()

	allowKey := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 5432}
	denyKey := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 5433}

	backend, err := mock.NewStorageFromFixture(mock.Fixture{
		Identities: []mock.IdentityFixture{{
			Token:    "token_client",
			Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"},
		}},
		Policies: []mock.PolicyFixture{
			{Subject: "subject_client", Route: allowKey, Policy: controlbackend.Policy{Allow: true, Scope: "network"}},
			{Subject: "subject_client", Route: denyKey, Policy: controlbackend.Policy{Allow: false, Scope: "network"}},
		},
	})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}

	service := newTestServiceWithBackendConfig(t, backend, nil)
	clientSession := service.sessions.Add(AuthSession{
		SessionID: "session_client",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"},
		TenantID:  "org_01",
	}, time.Minute)
	serverSession := service.sessions.Add(AuthSession{
		SessionID: "session_server",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_server", Subject: "subject_server"},
		TenantID:  "org_01",
	}, time.Minute)
	if err := service.routes.Upsert(RouteEntry{Key: allowKey, TenantID: "org_01", SessionID: serverSession.SessionID, TargetID: "db"}); err != nil {
		t.Fatalf("upsert allow route: %v", err)
	}
	if err := service.routes.Upsert(RouteEntry{Key: denyKey, TenantID: "org_01", SessionID: serverSession.SessionID, TargetID: "db"}); err != nil {
		t.Fatalf("upsert deny route: %v", err)
	}

	openRes, openBody := postOpenStream(t, service, "token_client", openStreamRequestJSON{
		SessionID: clientSession.SessionID,
		RouteKey:  routeKeyJSON{OrgID: allowKey.OrgID, NetworkID: allowKey.NetworkID, ServerNodeID: allowKey.ServerNodeID, RemotePort: allowKey.RemotePort},
		Direction: string(StreamDirectionClientToServer),
	})
	if openRes.StatusCode != http.StatusOK {
		t.Fatalf("open status=%d body=%s", openRes.StatusCode, openBody)
	}

	var openPayload openStreamResponseJSON
	if err := json.Unmarshal(openBody, &openPayload); err != nil {
		t.Fatalf("decode open payload: %v", err)
	}

	closeRes, closeBody := postStreamClose(t, service, "token_client", streamCloseRequestJSON{
		SessionID: clientSession.SessionID,
		StreamID:  openPayload.StreamID,
		Reason:    "normal",
	})
	if closeRes.StatusCode != http.StatusOK {
		t.Fatalf("close status=%d body=%s", closeRes.StatusCode, closeBody)
	}

	denyRes, denyBody := postOpenStream(t, service, "token_client", openStreamRequestJSON{
		SessionID: clientSession.SessionID,
		RouteKey:  routeKeyJSON{OrgID: denyKey.OrgID, NetworkID: denyKey.NetworkID, ServerNodeID: denyKey.ServerNodeID, RemotePort: denyKey.RemotePort},
		Direction: string(StreamDirectionClientToServer),
	})
	if denyRes.StatusCode != http.StatusForbidden {
		t.Fatalf("deny status=%d body=%s", denyRes.StatusCode, denyBody)
	}

	metricsRes, metricsBody := getMetrics(t, service, http.MethodGet)
	if metricsRes.StatusCode != http.StatusOK {
		t.Fatalf("metrics status=%d body=%s", metricsRes.StatusCode, metricsBody)
	}

	expectedLines := []string{
		"relay_open_total",
		"relay_close_total",
		"relay_error_total",
		"relay_open_latency_seconds_bucket",
		"relay_reconnect_total",
		"relay_cleanup_evicted_sessions_total",
		"relay_cleanup_evicted_warm_entries_total",
		"tunnel_policy_deny_total{reason=\"policy_denied\"}",
	}
	for _, expected := range expectedLines {
		if !strings.Contains(metricsBody, expected) {
			t.Fatalf("expected metrics output to contain %q, got:\n%s", expected, metricsBody)
		}
	}
}

func TestMetricsEndpointRejectsUnsupportedMethod(t *testing.T) {
	t.Parallel()

	backend := mock.NewStorage()
	service := newTestServiceWithBackendConfig(t, backend, nil)

	res, _ := getMetrics(t, service, http.MethodPost)
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for unsupported metrics method, got %d", res.StatusCode)
	}
}

func getMetrics(t *testing.T, service *Service, method string) (*http.Response, string) {
	t.Helper()

	req, err := http.NewRequest(method, "http://"+service.MetricsAddr()+"/metrics", nil)
	if err != nil {
		t.Fatalf("new metrics request: %v", err)
	}

	client := &http.Client{Timeout: 2 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("metrics request failed: %v", err)
	}
	t.Cleanup(func() {
		_ = res.Body.Close()
	})

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read metrics response: %v", err)
	}

	return res, string(body)
}
