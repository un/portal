package relay

import (
	"testing"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

func TestCleanupSchedulerReclaimsIdleResources(t *testing.T) {
	t.Parallel()

	now := time.Unix(8000, 0)

	sessions := NewSessionRegistry(SessionRegistryConfig{HeartbeatTimeout: 10 * time.Second})
	sessions.now = func() time.Time { return now }
	sessions.Add(AuthSession{
		SessionID: "session_stale",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_01", Subject: "subject_a"},
		TenantID:  "org_01",
	}, 5*time.Second)

	warmIdle := NewWarmIdleCache(time.Minute)
	warmIdle.now = func() time.Time { return now }
	_, err := warmIdle.Put(controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 8080}, "session_stale")
	if err != nil {
		t.Fatalf("warm put: %v", err)
	}

	streams := NewStreamRegistry()
	streams.now = func() time.Time { return now }
	streams.Add("stream_abandoned", "session_stale")
	streams.MarkAbandoned("stream_abandoned")

	now = now.Add(2 * time.Minute)

	scheduler := NewCleanupScheduler(CleanupSchedulerConfig{
		Interval:           time.Second,
		AbandonedStreamTTL: time.Minute,
	}, sessions, warmIdle, streams)

	stats := scheduler.Sweep()
	if stats.EvictedWarmEntries != 1 {
		t.Fatalf("expected 1 warm entry evicted, got %d", stats.EvictedWarmEntries)
	}
	if stats.EvictedSessions != 1 {
		t.Fatalf("expected 1 session evicted, got %d", stats.EvictedSessions)
	}
	if stats.EvictedStreams != 1 {
		t.Fatalf("expected 1 stream evicted, got %d", stats.EvictedStreams)
	}
}

func TestCleanupSchedulerDoesNotDropActiveStreams(t *testing.T) {
	t.Parallel()

	now := time.Unix(9000, 0)
	streams := NewStreamRegistry()
	streams.now = func() time.Time { return now }
	streams.Add("stream_active", "session_active")

	now = now.Add(10 * time.Minute)

	scheduler := NewCleanupScheduler(CleanupSchedulerConfig{AbandonedStreamTTL: time.Minute}, nil, nil, streams)
	stats := scheduler.Sweep()

	if stats.EvictedStreams != 0 {
		t.Fatalf("expected no active stream eviction, got %d", stats.EvictedStreams)
	}
	if !streams.Exists("stream_active") {
		t.Fatalf("active stream should remain registered")
	}
}
