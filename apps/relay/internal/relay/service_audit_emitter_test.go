package relay

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
	"github.com/un/portal/packages/control-backend/mock"
)

func TestAuditEmitterCapturesPolicyDenyReason(t *testing.T) {
	t.Parallel()

	key := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 5432}
	backend, err := mock.NewStorageFromFixture(mock.Fixture{
		Identities: []mock.IdentityFixture{{
			Token:    "token_client",
			Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"},
		}},
		Policies: []mock.PolicyFixture{{
			Subject: "subject_client",
			Route:   key,
			Policy:  controlbackend.Policy{Allow: false, Scope: "network"},
		}},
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
	service.sessions.Add(AuthSession{
		SessionID: "session_server",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_server", Subject: "subject_server"},
		TenantID:  "org_01",
	}, time.Minute)
	if err := service.routes.Upsert(RouteEntry{Key: key, TenantID: "org_01", SessionID: "session_server", TargetID: "db"}); err != nil {
		t.Fatalf("upsert route: %v", err)
	}

	res, body := postOpenStream(t, service, "token_client", openStreamRequestJSON{
		SessionID: clientSession.SessionID,
		RouteKey:  routeKeyJSON{OrgID: key.OrgID, NetworkID: key.NetworkID, ServerNodeID: key.ServerNodeID, RemotePort: key.RemotePort},
		Direction: string(StreamDirectionClientToServer),
	})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 deny, got %d body=%s", res.StatusCode, body)
	}

	events := service.AuditEvents()
	if len(events) == 0 {
		t.Fatalf("expected audit events")
	}
	latest := events[len(events)-1]
	if latest.Action != "open" || latest.Outcome != "deny" || latest.Reason != "policy_denied" {
		t.Fatalf("unexpected deny audit event: %+v", latest)
	}
	if latest.SchemaVersion != "audit.event.v1" || latest.Component != "relay" || latest.Topic != "open" {
		t.Fatalf("unexpected audit schema envelope: %+v", latest)
	}
	if latest.TenantHash == "" {
		t.Fatalf("expected tenant hash to be populated")
	}
	if strings.Contains(latest.TenantHash, "org_01") {
		t.Fatalf("expected tenant hash to avoid raw tenant id")
	}
}

func TestAuditEmitterCapturesOpenAndCloseLifecycle(t *testing.T) {
	t.Parallel()

	key := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 5432}
	backend, err := mock.NewStorageFromFixture(mock.Fixture{
		Identities: []mock.IdentityFixture{{
			Token:    "token_client",
			Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"},
		}},
		Policies: []mock.PolicyFixture{{
			Subject: "subject_client",
			Route:   key,
			Policy:  controlbackend.Policy{Allow: true, Scope: "network"},
		}},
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
	if err := service.routes.Upsert(RouteEntry{Key: key, TenantID: "org_01", SessionID: serverSession.SessionID, TargetID: "db"}); err != nil {
		t.Fatalf("upsert route: %v", err)
	}

	openRes, openBody := postOpenStream(t, service, "token_client", openStreamRequestJSON{
		SessionID: clientSession.SessionID,
		RouteKey:  routeKeyJSON{OrgID: key.OrgID, NetworkID: key.NetworkID, ServerNodeID: key.ServerNodeID, RemotePort: key.RemotePort},
		Direction: string(StreamDirectionClientToServer),
	})
	if openRes.StatusCode != http.StatusOK {
		t.Fatalf("open status=%d body=%s", openRes.StatusCode, openBody)
	}

	var openPayload openStreamResponseJSON
	if err := json.Unmarshal(openBody, &openPayload); err != nil {
		t.Fatalf("decode open response: %v", err)
	}

	closeRes, closeBody := postStreamClose(t, service, "token_client", streamCloseRequestJSON{SessionID: clientSession.SessionID, StreamID: openPayload.StreamID, Reason: "normal"})
	if closeRes.StatusCode != http.StatusOK {
		t.Fatalf("close status=%d body=%s", closeRes.StatusCode, closeBody)
	}

	events := service.AuditEvents()
	if len(events) < 2 {
		t.Fatalf("expected at least open+close audit events, got %d", len(events))
	}

	foundOpen := false
	foundClose := false
	for _, event := range events {
		if event.SchemaVersion != "audit.event.v1" || event.Component != "relay" {
			t.Fatalf("expected audit schema envelope, got %+v", event)
		}
		if event.Action == "open" && event.Outcome == "allow" {
			foundOpen = true
		}
		if event.Action == "close" && event.Outcome == "allow" && event.Reason == "normal" {
			foundClose = true
		}
	}
	if !foundOpen {
		t.Fatalf("expected open allow audit event")
	}
	if !foundClose {
		t.Fatalf("expected close audit event")
	}
}
