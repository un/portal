package relay

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"strconv"
	"sync"
	"testing"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

func TestRelayResilienceDisconnectRecovery(t *testing.T) {
	t.Parallel()

	clientConn, relayLeft := net.Pipe()
	serverConn, relayRight := net.Pipe()
	defer clientConn.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- NewDataForwarder().Forward(ctx, relayLeft, relayRight)
	}()

	payload := bytes.Repeat([]byte("x"), 1024)
	go func() {
		_, _ = clientConn.Write(payload)
	}()

	buf := make([]byte, len(payload))
	_, _ = io.ReadFull(serverConn, buf)

	_ = serverConn.Close()
	cancel()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("unexpected forwarder error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("forwarder did not exit after disconnect")
	}
}

func TestRelayResilienceReconnectStorm(t *testing.T) {
	t.Parallel()

	now := time.Unix(13000, 0)
	registry := NewSessionRegistry(SessionRegistryConfig{HeartbeatTimeout: 5 * time.Second})
	registry.now = func() time.Time { return now }

	var wg sync.WaitGroup
	workers := 10
	perWorker := 40

	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				sessionID := "storm_" + strconv.Itoa(worker) + "_" + strconv.Itoa(i)
				registry.Add(AuthSession{
					SessionID: sessionID,
					Identity: controlbackend.Identity{
						OrgID:   "org_01",
						NodeID:  "node_" + strconv.Itoa(worker),
						Subject: "subject_" + strconv.Itoa(worker),
					},
					TenantID: "org_01",
				}, 10*time.Second)

				_ = registry.Touch(sessionID, 10*time.Second)
				registry.Remove(sessionID)
			}
		}(worker)
	}

	wg.Wait()
	if sessions := registry.List(); len(sessions) != 0 {
		t.Fatalf("expected no residual sessions after reconnect storm, got %d", len(sessions))
	}
}

func TestRelayResilienceStaleSessionCleanupDeterministic(t *testing.T) {
	t.Parallel()

	now := time.Unix(14000, 0)
	registry := NewSessionRegistry(SessionRegistryConfig{HeartbeatTimeout: 30 * time.Second})
	registry.now = func() time.Time { return now }

	for i := 0; i < 20; i++ {
		registry.Add(AuthSession{
			SessionID: "stale_" + strconv.Itoa(i),
			Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_stale", Subject: "subject_stale"},
			TenantID:  "org_01",
		}, 10*time.Second)
	}

	active := registry.Add(AuthSession{
		SessionID: "active_keep",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_active", Subject: "subject_active"},
		TenantID:  "org_01",
	}, time.Minute)

	now = now.Add(20 * time.Second)
	if err := registry.Touch(active.SessionID, time.Minute); err != nil {
		t.Fatalf("touch active: %v", err)
	}

	now = now.Add(20 * time.Second)

	scheduler := NewCleanupScheduler(CleanupSchedulerConfig{AbandonedStreamTTL: time.Minute}, registry, nil, nil)
	stats := scheduler.Sweep()

	if stats.EvictedSessions != 20 {
		t.Fatalf("expected 20 stale sessions evicted, got %d", stats.EvictedSessions)
	}
	if _, ok := registry.Get(active.SessionID); !ok {
		t.Fatalf("active session should survive cleanup")
	}
}
