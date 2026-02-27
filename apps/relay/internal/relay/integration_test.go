package relay

import (
	"bytes"
	"context"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
	"github.com/remcode/l4-tunnel/packages/control-backend/mock"
)

func TestRelayIntegrationSingleTenantForwarding(t *testing.T) {
	t.Parallel()

	routeKey := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 5432}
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
	clientSession := sessions.Add(AuthSession{
		SessionID: "client_session",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"},
		TenantID:  "org_01",
	}, time.Minute)
	serverSession := sessions.Add(AuthSession{
		SessionID: "server_session",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_server", Subject: "subject_server"},
		TenantID:  "org_01",
	}, time.Minute)

	routes := NewRouteTable()
	if err := routes.Upsert(RouteEntry{Key: routeKey, TenantID: "org_01", SessionID: serverSession.SessionID, TargetID: "db"}); err != nil {
		t.Fatalf("upsert route: %v", err)
	}

	openHandler := NewOpenStreamHandler(storage, sessions, routes)
	openHandler.random = strings.NewReader("abcdefghijkl")
	openResult, err := openHandler.Open(context.Background(), OpenStreamRequest{
		SessionID: clientSession.SessionID,
		RouteKey:  routeKey,
		Direction: StreamDirectionClientToServer,
	})
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	if openResult.ToSessionID != serverSession.SessionID {
		t.Fatalf("expected route to server session")
	}

	clientConn, relayLeft := net.Pipe()
	serverConn, relayRight := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- NewDataForwarder().Forward(ctx, relayLeft, relayRight)
	}()

	clientPayload := []byte("select 1")
	serverPayload := []byte("ok")

	readServer := make(chan []byte, 1)
	go func() {
		buf := make([]byte, len(clientPayload))
		_, _ = io.ReadFull(serverConn, buf)
		readServer <- buf
	}()

	readClient := make(chan []byte, 1)
	go func() {
		buf := make([]byte, len(serverPayload))
		_, _ = io.ReadFull(clientConn, buf)
		readClient <- buf
	}()

	_, _ = clientConn.Write(clientPayload)
	_, _ = serverConn.Write(serverPayload)

	if got := <-readServer; !bytes.Equal(got, clientPayload) {
		t.Fatalf("server got %q want %q", string(got), string(clientPayload))
	}
	if got := <-readClient; !bytes.Equal(got, serverPayload) {
		t.Fatalf("client got %q want %q", string(got), string(serverPayload))
	}

	cancel()
	_ = <-errCh
}

func TestRelayIntegrationMultiTenantPortOverlap(t *testing.T) {
	t.Parallel()

	keyA := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_shared", RemotePort: 8080}
	keyB := controlbackend.RouteKey{OrgID: "org_02", NetworkID: "net_01", ServerNodeID: "node_shared", RemotePort: 8080}

	storage, err := mock.NewStorageFromFixture(mock.Fixture{
		Policies: []mock.PolicyFixture{
			{Subject: "subject_a", Route: keyA, Policy: controlbackend.Policy{Allow: true, Scope: "network"}},
			{Subject: "subject_b", Route: keyB, Policy: controlbackend.Policy{Allow: true, Scope: "network"}},
		},
	})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}

	sessions := NewSessionRegistry(SessionRegistryConfig{HeartbeatTimeout: time.Minute})
	clientA := sessions.Add(AuthSession{SessionID: "client_a", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "n1", Subject: "subject_a"}, TenantID: "org_01"}, time.Minute)
	serverA := sessions.Add(AuthSession{SessionID: "server_a", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_shared", Subject: "svc_a"}, TenantID: "org_01"}, time.Minute)
	clientB := sessions.Add(AuthSession{SessionID: "client_b", Identity: controlbackend.Identity{OrgID: "org_02", NodeID: "n2", Subject: "subject_b"}, TenantID: "org_02"}, time.Minute)
	serverB := sessions.Add(AuthSession{SessionID: "server_b", Identity: controlbackend.Identity{OrgID: "org_02", NodeID: "node_shared", Subject: "svc_b"}, TenantID: "org_02"}, time.Minute)

	routes := NewRouteTable()
	if err := routes.Upsert(RouteEntry{Key: keyA, TenantID: "org_01", SessionID: serverA.SessionID, TargetID: "svc_a"}); err != nil {
		t.Fatalf("upsert A: %v", err)
	}
	if err := routes.Upsert(RouteEntry{Key: keyB, TenantID: "org_02", SessionID: serverB.SessionID, TargetID: "svc_b"}); err != nil {
		t.Fatalf("upsert B: %v", err)
	}

	handler := NewOpenStreamHandler(storage, sessions, routes)
	handler.random = strings.NewReader("abcdefghijklmnopqrstuvwx")

	resA, err := handler.Open(context.Background(), OpenStreamRequest{SessionID: clientA.SessionID, RouteKey: keyA, Direction: StreamDirectionClientToServer})
	if err != nil {
		t.Fatalf("open A: %v", err)
	}
	if resA.ToSessionID != serverA.SessionID {
		t.Fatalf("expected tenant A to route to server A")
	}

	resB, err := handler.Open(context.Background(), OpenStreamRequest{SessionID: clientB.SessionID, RouteKey: keyB, Direction: StreamDirectionClientToServer})
	if err != nil {
		t.Fatalf("open B: %v", err)
	}
	if resB.ToSessionID != serverB.SessionID {
		t.Fatalf("expected tenant B to route to server B")
	}

	_, err = handler.Open(context.Background(), OpenStreamRequest{SessionID: clientA.SessionID, RouteKey: keyB, Direction: StreamDirectionClientToServer})
	if err == nil {
		t.Fatalf("expected cross-tenant open to fail")
	}
}
