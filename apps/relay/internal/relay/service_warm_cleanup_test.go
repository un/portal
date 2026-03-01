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

func TestOpenStreamUsesWarmIdleWhenRouteEntryMissing(t *testing.T) {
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

	service := newTestServiceWithBackendConfig(t, backend, ConfigMutator(func(cfg *Config) {
		cfg.WarmIdleTimeout = time.Minute
		cfg.CleanupInterval = 20 * time.Millisecond
		cfg.AbandonedStreamTT = time.Minute
	}))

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

	firstRes, firstBody := postOpenStream(t, service, "token_client", openStreamRequestJSON{
		SessionID: clientSession.SessionID,
		RouteKey:  routeKeyJSON{OrgID: key.OrgID, NetworkID: key.NetworkID, ServerNodeID: key.ServerNodeID, RemotePort: key.RemotePort},
		Direction: string(StreamDirectionClientToServer),
	})
	if firstRes.StatusCode != http.StatusOK {
		t.Fatalf("first open status=%d body=%s", firstRes.StatusCode, firstBody)
	}

	var firstOpen openStreamResponseJSON
	if err := json.Unmarshal(firstBody, &firstOpen); err != nil {
		t.Fatalf("decode first open: %v", err)
	}

	closeRes, closeBody := postStreamClose(t, service, "token_client", streamCloseRequestJSON{
		SessionID: clientSession.SessionID,
		StreamID:  firstOpen.StreamID,
		Reason:    "normal",
	})
	if closeRes.StatusCode != http.StatusOK {
		t.Fatalf("close first stream status=%d body=%s", closeRes.StatusCode, closeBody)
	}

	if err := service.routes.Delete(key, "org_01"); err != nil {
		t.Fatalf("delete route: %v", err)
	}

	secondRes, secondBody := postOpenStream(t, service, "token_client", openStreamRequestJSON{
		SessionID: clientSession.SessionID,
		RouteKey:  routeKeyJSON{OrgID: key.OrgID, NetworkID: key.NetworkID, ServerNodeID: key.ServerNodeID, RemotePort: key.RemotePort},
		Direction: string(StreamDirectionClientToServer),
	})
	if secondRes.StatusCode != http.StatusOK {
		t.Fatalf("second open via warm idle status=%d body=%s", secondRes.StatusCode, secondBody)
	}
}

func TestCleanupSchedulerEvictsWarmEntriesWithoutDroppingActiveStreams(t *testing.T) {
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

	service := newTestServiceWithBackendConfig(t, backend, ConfigMutator(func(cfg *Config) {
		cfg.WarmIdleTimeout = 40 * time.Millisecond
		cfg.CleanupInterval = 10 * time.Millisecond
		cfg.AbandonedStreamTT = 40 * time.Millisecond
	}))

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
		t.Fatalf("decode open payload: %v", err)
	}

	_, _ = postStreamData(t, service, "token_client", streamDataRequestJSON{
		SessionID:   clientSession.SessionID,
		StreamID:    openPayload.StreamID,
		Direction:   string(StreamDirectionClientToServer),
		PayloadBase: base64.StdEncoding.EncodeToString([]byte("ping")),
	})

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if service.warmIdle.Len() == 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if service.warmIdle.Len() != 0 {
		t.Fatalf("expected warm idle entries to be cleaned up")
	}

	service.streamMu.Lock()
	_, active := service.activeStreams[openPayload.StreamID]
	service.streamMu.Unlock()
	if !active {
		t.Fatalf("active stream should survive cleanup")
	}
}
