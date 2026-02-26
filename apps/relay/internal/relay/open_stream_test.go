package relay

import (
	"context"
	"errors"
	"strings"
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
