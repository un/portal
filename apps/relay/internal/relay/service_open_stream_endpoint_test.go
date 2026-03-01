package relay

import (
	"bytes"
	"context"
	"encoding/base64"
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

func TestServiceStreamDataEndpointForwardsAndCloses(t *testing.T) {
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

	dataRes, dataBody := postStreamData(t, service, "token_client", streamDataRequestJSON{
		SessionID:   clientSession.SessionID,
		StreamID:    openPayload.StreamID,
		Direction:   string(StreamDirectionClientToServer),
		PayloadBase: base64.StdEncoding.EncodeToString([]byte("hello-server")),
	})
	if dataRes.StatusCode != http.StatusOK {
		t.Fatalf("data status=%d body=%s", dataRes.StatusCode, dataBody)
	}

	var dataPayload streamDataResponseJSON
	if err := json.Unmarshal(dataBody, &dataPayload); err != nil {
		t.Fatalf("decode data response: %v", err)
	}
	forwarded, err := base64.StdEncoding.DecodeString(dataPayload.PayloadBase)
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	if string(forwarded) != "hello-server" {
		t.Fatalf("expected forwarded hello-server, got %q", string(forwarded))
	}

	closeRes, closeBody := postStreamClose(t, service, "token_client", streamCloseRequestJSON{
		SessionID: clientSession.SessionID,
		StreamID:  openPayload.StreamID,
		Reason:    "normal",
	})
	if closeRes.StatusCode != http.StatusOK {
		t.Fatalf("close status=%d body=%s", closeRes.StatusCode, closeBody)
	}

	service.streamMu.Lock()
	_, stillActive := service.activeStreams[openPayload.StreamID]
	service.streamMu.Unlock()
	if stillActive {
		t.Fatalf("stream should be removed from active set")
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

func postStreamData(t *testing.T, service *Service, token string, request streamDataRequestJSON) (*http.Response, []byte) {
	t.Helper()

	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal stream data request: %v", err)
	}

	httpReq, err := http.NewRequest(http.MethodPost, "http://"+service.RelayAddr()+"/v1/relay/stream/data", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("new data request: %v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 2 * time.Second}
	res, err := client.Do(httpReq)
	if err != nil {
		t.Fatalf("stream data request failed: %v", err)
	}
	t.Cleanup(func() {
		_ = res.Body.Close()
	})

	payload, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read data response: %v", err)
	}
	return res, payload
}

func postStreamClose(t *testing.T, service *Service, token string, request streamCloseRequestJSON) (*http.Response, []byte) {
	t.Helper()

	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal stream close request: %v", err)
	}

	httpReq, err := http.NewRequest(http.MethodPost, "http://"+service.RelayAddr()+"/v1/relay/stream/close", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("new close request: %v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 2 * time.Second}
	res, err := client.Do(httpReq)
	if err != nil {
		t.Fatalf("stream close request failed: %v", err)
	}
	t.Cleanup(func() {
		_ = res.Body.Close()
	})

	payload, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read close response: %v", err)
	}
	return res, payload
}
