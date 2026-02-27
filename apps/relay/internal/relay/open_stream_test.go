package relay

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
	"github.com/remcode/l4-tunnel/packages/control-backend/mock"
)

func TestOpenStreamHandlerAllowsValidOpen(t *testing.T) {
	t.Parallel()

	routeKey := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 3000}

	storage, err := mock.NewStorageFromFixture(mock.Fixture{
		Policies: []mock.PolicyFixture{{
			Subject: "subject_client",
			Route:   routeKey,
			Policy:  controlbackend.Policy{Allow: true, Scope: "network"},
		}},
	})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}

	sessions := NewSessionRegistry(SessionRegistryConfig{HeartbeatTimeout: time.Minute})
	now := time.Unix(4000, 0)
	sessions.now = func() time.Time { return now }

	client := sessions.Add(AuthSession{
		SessionID: "session_client",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"},
		TenantID:  "org_01",
	}, 2*time.Minute)

	server := sessions.Add(AuthSession{
		SessionID: "session_server",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_server", Subject: "subject_server"},
		TenantID:  "org_01",
	}, 2*time.Minute)

	routes := NewRouteTable()
	err = routes.Upsert(RouteEntry{
		Key:       routeKey,
		TenantID:  "org_01",
		SessionID: server.SessionID,
		TargetID:  "svc_ssh",
	})
	if err != nil {
		t.Fatalf("upsert route: %v", err)
	}

	handler := NewOpenStreamHandler(storage, sessions, routes)
	handler.now = func() time.Time { return now }
	handler.random = strings.NewReader("abcdefghijkl")

	result, err := handler.Open(context.Background(), OpenStreamRequest{
		SessionID: client.SessionID,
		RouteKey:  routeKey,
		Direction: StreamDirectionClientToServer,
	})
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}

	if result.ToSessionID != server.SessionID {
		t.Fatalf("expected target session %q, got %q", server.SessionID, result.ToSessionID)
	}
	if result.RequesterTenant != "org_01" {
		t.Fatalf("expected requester tenant org_01, got %q", result.RequesterTenant)
	}
}

func TestOpenStreamHandlerReturnsPolicyDenied(t *testing.T) {
	t.Parallel()

	routeKey := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 3000}

	storage, err := mock.NewStorageFromFixture(mock.Fixture{
		Policies: []mock.PolicyFixture{{
			Subject: "subject_client",
			Route:   routeKey,
			Policy:  controlbackend.Policy{Allow: false, Scope: "network"},
		}},
	})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}

	sessions := NewSessionRegistry(SessionRegistryConfig{HeartbeatTimeout: time.Minute})
	sessions.Add(AuthSession{
		SessionID: "session_client",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"},
		TenantID:  "org_01",
	}, time.Minute)
	sessions.Add(AuthSession{
		SessionID: "session_server",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_server", Subject: "subject_server"},
		TenantID:  "org_01",
	}, time.Minute)

	routes := NewRouteTable()
	err = routes.Upsert(RouteEntry{
		Key:       routeKey,
		TenantID:  "org_01",
		SessionID: "session_server",
	})
	if err != nil {
		t.Fatalf("upsert route: %v", err)
	}

	handler := NewOpenStreamHandler(storage, sessions, routes)
	_, err = handler.Open(context.Background(), OpenStreamRequest{
		SessionID: "session_client",
		RouteKey:  routeKey,
		Direction: StreamDirectionClientToServer,
	})
	if err == nil {
		t.Fatalf("expected open stream error")
	}

	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %T", err)
	}
	if backendErr.Code != controlbackend.ErrorPolicyDenied {
		t.Fatalf("expected policy denied code, got %s", backendErr.Code)
	}
}

func TestOpenStreamHandlerReturnsRouteNotFound(t *testing.T) {
	t.Parallel()

	storage := mock.NewStorage()
	sessions := NewSessionRegistry(SessionRegistryConfig{HeartbeatTimeout: time.Minute})
	sessions.Add(AuthSession{
		SessionID: "session_client",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"},
		TenantID:  "org_01",
	}, time.Minute)

	handler := NewOpenStreamHandler(storage, sessions, NewRouteTable())
	_, err := handler.Open(context.Background(), OpenStreamRequest{
		SessionID: "session_client",
		RouteKey:  controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 1234},
		Direction: StreamDirectionClientToServer,
	})
	if !errors.Is(err, ErrOpenRouteNotFound) {
		t.Fatalf("expected route not found, got %v", err)
	}
}

type captureOpenStreamAuditor struct {
	events []OpenStreamAuditEvent
}

func (a *captureOpenStreamAuditor) RecordOpenStreamAudit(event OpenStreamAuditEvent) {
	a.events = append(a.events, event)
}

func TestOpenStreamHandlerAuditsCrossTenantDeny(t *testing.T) {
	t.Parallel()

	keyOrg1 := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_shared", RemotePort: 8080}
	keyOrg2 := controlbackend.RouteKey{OrgID: "org_02", NetworkID: "net_01", ServerNodeID: "node_shared", RemotePort: 8080}

	storage, err := mock.NewStorageFromFixture(mock.Fixture{
		Policies: []mock.PolicyFixture{
			{Subject: "subject_a", Route: keyOrg1, Policy: controlbackend.Policy{Allow: true, Scope: "network"}},
			{Subject: "subject_b", Route: keyOrg2, Policy: controlbackend.Policy{Allow: true, Scope: "network"}},
		},
	})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}

	sessions := NewSessionRegistry(SessionRegistryConfig{HeartbeatTimeout: time.Minute})
	clientA := sessions.Add(AuthSession{SessionID: "client_a", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_a", Subject: "subject_a"}, TenantID: "org_01"}, time.Minute)
	serverA := sessions.Add(AuthSession{SessionID: "server_a", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_shared", Subject: "svc_a"}, TenantID: "org_01"}, time.Minute)
	serverB := sessions.Add(AuthSession{SessionID: "server_b", Identity: controlbackend.Identity{OrgID: "org_02", NodeID: "node_shared", Subject: "svc_b"}, TenantID: "org_02"}, time.Minute)

	routes := NewRouteTable()
	if err := routes.Upsert(RouteEntry{Key: keyOrg1, TenantID: "org_01", SessionID: serverA.SessionID, TargetID: "svc_a"}); err != nil {
		t.Fatalf("upsert org1 route: %v", err)
	}
	if err := routes.Upsert(RouteEntry{Key: keyOrg2, TenantID: "org_02", SessionID: serverB.SessionID, TargetID: "svc_b"}); err != nil {
		t.Fatalf("upsert org2 route: %v", err)
	}

	auditor := &captureOpenStreamAuditor{}
	handler := NewOpenStreamHandler(storage, sessions, routes)
	handler.SetAuditor(auditor)

	_, err = handler.Open(context.Background(), OpenStreamRequest{SessionID: clientA.SessionID, RouteKey: keyOrg2, Direction: StreamDirectionClientToServer})
	if !errors.Is(err, ErrOpenTenantMismatch) {
		t.Fatalf("expected tenant mismatch, got %v", err)
	}

	if len(auditor.events) != 1 {
		t.Fatalf("expected one audit event, got %d", len(auditor.events))
	}
	if auditor.events[0].Outcome != "deny" {
		t.Fatalf("expected deny audit outcome, got %q", auditor.events[0].Outcome)
	}
	if auditor.events[0].Reason != "route_tenant_mismatch" {
		t.Fatalf("expected route_tenant_mismatch reason, got %q", auditor.events[0].Reason)
	}
}

func TestOpenStreamHandlerAuditsPolicyBypassDeny(t *testing.T) {
	t.Parallel()

	routeKey := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 3000}

	storage, err := mock.NewStorageFromFixture(mock.Fixture{
		Policies: []mock.PolicyFixture{{
			Subject: "subject_client",
			Route:   routeKey,
			Policy:  controlbackend.Policy{Allow: false, Scope: "network"},
		}},
	})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}

	sessions := NewSessionRegistry(SessionRegistryConfig{HeartbeatTimeout: time.Minute})
	client := sessions.Add(AuthSession{SessionID: "session_client", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"}, TenantID: "org_01"}, time.Minute)
	sessions.Add(AuthSession{SessionID: "session_server", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_server", Subject: "subject_server"}, TenantID: "org_01"}, time.Minute)

	routes := NewRouteTable()
	if err := routes.Upsert(RouteEntry{Key: routeKey, TenantID: "org_01", SessionID: "session_server"}); err != nil {
		t.Fatalf("upsert route: %v", err)
	}

	auditor := &captureOpenStreamAuditor{}
	handler := NewOpenStreamHandler(storage, sessions, routes)
	handler.SetAuditor(auditor)

	_, err = handler.Open(context.Background(), OpenStreamRequest{SessionID: client.SessionID, RouteKey: routeKey, Direction: StreamDirectionClientToServer})
	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != controlbackend.ErrorPolicyDenied {
		t.Fatalf("expected policy denied, got %s", backendErr.Code)
	}

	if len(auditor.events) != 1 {
		t.Fatalf("expected one audit event, got %d", len(auditor.events))
	}
	if auditor.events[0].Outcome != "deny" {
		t.Fatalf("expected deny audit outcome, got %q", auditor.events[0].Outcome)
	}
	if auditor.events[0].Reason != "policy_denied" {
		t.Fatalf("expected policy_denied reason, got %q", auditor.events[0].Reason)
	}
}

type mutablePolicyReader struct {
	mu    sync.RWMutex
	allow bool
}

func (m *mutablePolicyReader) GetPolicy(_ context.Context, _ controlbackend.Identity, _ controlbackend.RouteKey) (controlbackend.Policy, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return controlbackend.Policy{Allow: m.allow, Scope: "network"}, nil
}

func (m *mutablePolicyReader) SetAllow(allow bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.allow = allow
}

func TestOpenStreamHandlerPolicyRevocationDeniesImmediately(t *testing.T) {
	t.Parallel()

	routeKey := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 3000}
	sessions := NewSessionRegistry(SessionRegistryConfig{HeartbeatTimeout: time.Minute})
	client := sessions.Add(AuthSession{SessionID: "session_client", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"}, TenantID: "org_01"}, time.Minute)
	server := sessions.Add(AuthSession{SessionID: "session_server", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_server", Subject: "subject_server"}, TenantID: "org_01"}, time.Minute)

	routes := NewRouteTable()
	if err := routes.Upsert(RouteEntry{Key: routeKey, TenantID: "org_01", SessionID: server.SessionID, TargetID: "svc"}); err != nil {
		t.Fatalf("upsert route: %v", err)
	}

	policy := &mutablePolicyReader{allow: true}
	auditor := &captureOpenStreamAuditor{}
	handler := NewOpenStreamHandler(policy, sessions, routes)
	handler.random = strings.NewReader("abcdefghijklmnopqrstuvwx")
	handler.SetAuditor(auditor)

	if _, err := handler.Open(context.Background(), OpenStreamRequest{SessionID: client.SessionID, RouteKey: routeKey, Direction: StreamDirectionClientToServer}); err != nil {
		t.Fatalf("expected initial open to allow: %v", err)
	}

	policy.SetAllow(false)
	_, err := handler.Open(context.Background(), OpenStreamRequest{SessionID: client.SessionID, RouteKey: routeKey, Direction: StreamDirectionClientToServer})
	if err == nil {
		t.Fatalf("expected policy-revoked open to be denied")
	}

	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != controlbackend.ErrorPolicyDenied {
		t.Fatalf("expected policy denied code, got %s", backendErr.Code)
	}

	if len(auditor.events) != 2 {
		t.Fatalf("expected allow and deny audit events, got %d", len(auditor.events))
	}
	if auditor.events[1].Outcome != "deny" || auditor.events[1].Reason != "policy_denied" {
		t.Fatalf("expected policy revoke deny audit event, got %+v", auditor.events[1])
	}
}
