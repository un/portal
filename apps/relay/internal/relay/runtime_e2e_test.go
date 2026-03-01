package relay

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
	"github.com/un/portal/packages/control-backend/mock"
)

func TestRelayRuntimeE2EOpenForwardCloseDenyRevoke(t *testing.T) {
	t.Parallel()

	allowKey := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 5432}
	denyKey := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 5433}

	backend, err := mock.NewStorageFromFixture(mock.Fixture{
		Identities: []mock.IdentityFixture{
			{Token: "token_client", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"}},
			{Token: "token_server", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_server", Subject: "subject_server"}},
		},
		Policies: []mock.PolicyFixture{
			{Subject: "subject_client", Route: allowKey, Policy: controlbackend.Policy{Allow: true, Scope: "network"}},
			{Subject: "subject_client", Route: denyKey, Policy: controlbackend.Policy{Allow: false, Scope: "network"}},
		},
	})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}

	service := newTestServiceWithBackendConfig(t, backend, ConfigMutator(func(cfg *Config) {
		cfg.CleanupInterval = 20 * time.Millisecond
		cfg.SessionLeaseTTL = time.Minute
	}))

	clientSessionRes, clientSessionBody := postSessionOpen(t, service, "token_client", sessionOpenRequestJSON{})
	if clientSessionRes.StatusCode != http.StatusOK {
		t.Fatalf("open client session status=%d body=%s", clientSessionRes.StatusCode, clientSessionBody)
	}
	var clientSession sessionOpenResponseJSON
	if err := json.Unmarshal(clientSessionBody, &clientSession); err != nil {
		t.Fatalf("decode client session response: %v", err)
	}

	serverSessionRes, serverSessionBody := postSessionOpen(t, service, "token_server", sessionOpenRequestJSON{})
	if serverSessionRes.StatusCode != http.StatusOK {
		t.Fatalf("open server session status=%d body=%s", serverSessionRes.StatusCode, serverSessionBody)
	}
	var serverSession sessionOpenResponseJSON
	if err := json.Unmarshal(serverSessionBody, &serverSession); err != nil {
		t.Fatalf("decode server session response: %v", err)
	}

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
		t.Fatalf("open stream status=%d body=%s", openRes.StatusCode, openBody)
	}

	var openPayload openStreamResponseJSON
	if err := json.Unmarshal(openBody, &openPayload); err != nil {
		t.Fatalf("decode open response: %v", err)
	}

	dataRes, dataBody := postStreamData(t, service, "token_client", streamDataRequestJSON{
		SessionID:   clientSession.SessionID,
		StreamID:    openPayload.StreamID,
		Direction:   string(StreamDirectionClientToServer),
		PayloadBase: base64.StdEncoding.EncodeToString([]byte("hello-relay")),
	})
	if dataRes.StatusCode != http.StatusOK {
		t.Fatalf("forward data status=%d body=%s", dataRes.StatusCode, dataBody)
	}

	closeRes, closeBody := postStreamClose(t, service, "token_client", streamCloseRequestJSON{SessionID: clientSession.SessionID, StreamID: openPayload.StreamID, Reason: "normal"})
	if closeRes.StatusCode != http.StatusOK {
		t.Fatalf("close stream status=%d body=%s", closeRes.StatusCode, closeBody)
	}

	denyRes, denyBody := postOpenStream(t, service, "token_client", openStreamRequestJSON{
		SessionID: clientSession.SessionID,
		RouteKey:  routeKeyJSON{OrgID: denyKey.OrgID, NetworkID: denyKey.NetworkID, ServerNodeID: denyKey.ServerNodeID, RemotePort: denyKey.RemotePort},
		Direction: string(StreamDirectionClientToServer),
	})
	if denyRes.StatusCode != http.StatusForbidden {
		t.Fatalf("deny open status=%d body=%s", denyRes.StatusCode, denyBody)
	}

	backend.PublishTokenRevocation()

	deadline := time.Now().Add(800 * time.Millisecond)
	revoked := false
	for time.Now().Before(deadline) {
		revokeRes, _ := postOpenStream(t, service, "token_client", openStreamRequestJSON{
			SessionID: clientSession.SessionID,
			RouteKey:  routeKeyJSON{OrgID: allowKey.OrgID, NetworkID: allowKey.NetworkID, ServerNodeID: allowKey.ServerNodeID, RemotePort: allowKey.RemotePort},
			Direction: string(StreamDirectionClientToServer),
		})
		if revokeRes.StatusCode == http.StatusForbidden {
			revoked = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !revoked {
		t.Fatalf("expected revoke path to deny new stream opens")
	}

	events := service.AuditEvents()
	foundRevoke := false
	for _, event := range events {
		if event.Action == "revoke" && event.Reason == "token.revoke" {
			foundRevoke = true
			break
		}
	}
	if !foundRevoke {
		t.Fatalf("expected revoke audit event with token.revoke reason")
	}
}
