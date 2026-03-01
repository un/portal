package relay

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
	"github.com/un/portal/packages/control-backend/mock"
)

func TestServiceOpenStreamEndpointAllowsAuthorizedOpen(t *testing.T) {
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

	service := newTestServiceWithBackend(t, backend)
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

	res, body := postOpenStream(t, service, "token_client", openStreamRequestJSON{
		SessionID: clientSession.SessionID,
		RouteKey: routeKeyJSON{
			OrgID:        key.OrgID,
			NetworkID:    key.NetworkID,
			ServerNodeID: key.ServerNodeID,
			RemotePort:   key.RemotePort,
		},
		Direction: string(StreamDirectionClientToServer),
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d body=%s", res.StatusCode, body)
	}

	var payload openStreamResponseJSON
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.ToSessionID != serverSession.SessionID {
		t.Fatalf("expected to_session_id=%q got %q", serverSession.SessionID, payload.ToSessionID)
	}

	audits := service.OpenStreamAudits()
	if len(audits) != 1 {
		t.Fatalf("expected one audit event, got %d", len(audits))
	}
	if audits[0].Outcome != "allow" {
		t.Fatalf("expected allow audit, got %q", audits[0].Outcome)
	}
}

func TestServiceOpenStreamEndpointReturnsTypedPolicyDeny(t *testing.T) {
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

	service := newTestServiceWithBackend(t, backend)
	clientSession := service.sessions.Add(AuthSession{
		SessionID: "session_client",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"},
		TenantID:  "org_01",
	}, time.Minute)
	if err := service.routes.Upsert(RouteEntry{Key: key, TenantID: "org_01", SessionID: "session_server", TargetID: "db"}); err != nil {
		t.Fatalf("upsert route: %v", err)
	}
	service.sessions.Add(AuthSession{
		SessionID: "session_server",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_server", Subject: "subject_server"},
		TenantID:  "org_01",
	}, time.Minute)

	res, body := postOpenStream(t, service, "token_client", openStreamRequestJSON{
		SessionID: clientSession.SessionID,
		RouteKey: routeKeyJSON{
			OrgID:        key.OrgID,
			NetworkID:    key.NetworkID,
			ServerNodeID: key.ServerNodeID,
			RemotePort:   key.RemotePort,
		},
		Direction: string(StreamDirectionClientToServer),
	})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d body=%s", res.StatusCode, body)
	}

	var envelope errorEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("decode error envelope: %v", err)
	}
	if envelope.Error.Code != controlbackend.ErrorPolicyDenied {
		t.Fatalf("expected POLICY_DENIED code, got %s", envelope.Error.Code)
	}

	audits := service.OpenStreamAudits()
	if len(audits) != 1 {
		t.Fatalf("expected one audit event, got %d", len(audits))
	}
	if audits[0].Outcome != "deny" || audits[0].Reason != "policy_denied" {
		t.Fatalf("unexpected deny audit event: %+v", audits[0])
	}
}

func newTestServiceWithBackend(t *testing.T, backend controlbackend.ControlBackend) *Service {
	t.Helper()

	cfg := DefaultConfig()
	cfg.BindAddr = "127.0.0.1:0"
	cfg.MetricsAddr = "127.0.0.1:0"

	service, err := NewServiceWithDeps(cfg, LifecycleHooks{}, ServiceDeps{Backend: backend})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	if err := service.Start(context.Background()); err != nil {
		t.Fatalf("start service: %v", err)
	}
	t.Cleanup(func() {
		_ = service.Shutdown(context.Background())
	})

	return service
}

func postOpenStream(t *testing.T, service *Service, token string, request openStreamRequestJSON) (*http.Response, []byte) {
	t.Helper()

	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	httpReq, err := http.NewRequest(http.MethodPost, "http://"+service.RelayAddr()+"/v1/relay/open-stream", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 2 * time.Second}
	res, err := client.Do(httpReq)
	if err != nil {
		t.Fatalf("open stream request failed: %v", err)
	}
	t.Cleanup(func() {
		_ = res.Body.Close()
	})

	payload, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	return res, payload
}
