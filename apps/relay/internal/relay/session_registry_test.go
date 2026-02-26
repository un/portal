package relay

import (
	"errors"
	"testing"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

func TestSessionRegistryAddGetRemove(t *testing.T) {
	t.Parallel()

	now := time.Unix(500, 0)
	registry := NewSessionRegistry(SessionRegistryConfig{HeartbeatTimeout: time.Minute})
	registry.now = func() time.Time { return now }

	authSession := AuthSession{
		SessionID: "session_01",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_01", Subject: "subject_a"},
		TenantID:  "org_01",
	}

	added := registry.Add(authSession, 30*time.Second)
	if added.SessionID != "session_01" {
		t.Fatalf("expected session_01, got %q", added.SessionID)
	}

	stored, ok := registry.Get("session_01")
	if !ok {
		t.Fatalf("expected session to exist")
	}
	if stored.TenantID != "org_01" {
		t.Fatalf("expected tenant org_01, got %q", stored.TenantID)
	}

	registry.Remove("session_01")
	if _, ok := registry.Get("session_01"); ok {
		t.Fatalf("expected session to be removed")
	}
}

func TestSessionRegistryTouchUpdatesHeartbeatAndLease(t *testing.T) {
	t.Parallel()

	now := time.Unix(1000, 0)
	registry := NewSessionRegistry(SessionRegistryConfig{HeartbeatTimeout: 30 * time.Second})
	registry.now = func() time.Time { return now }

	registry.Add(AuthSession{
		SessionID: "session_01",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_01", Subject: "subject_a"},
		TenantID:  "org_01",
	}, 30*time.Second)

	now = now.Add(5 * time.Second)
	if err := registry.Touch("session_01", time.Minute); err != nil {
		t.Fatalf("touch: %v", err)
	}

	session, ok := registry.Get("session_01")
	if !ok {
		t.Fatalf("expected session")
	}
	if !session.LeaseExpiresAt.Equal(now.Add(time.Minute)) {
		t.Fatalf("expected lease expiry %v, got %v", now.Add(time.Minute), session.LeaseExpiresAt)
	}
}

func TestSessionRegistryTouchMissingSession(t *testing.T) {
	t.Parallel()

	registry := NewSessionRegistry(SessionRegistryConfig{})
	err := registry.Touch("missing", 0)
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("expected ErrSessionNotFound, got %v", err)
	}
}

func TestSessionRegistryEvictStale(t *testing.T) {
	t.Parallel()

	now := time.Unix(2000, 0)
	registry := NewSessionRegistry(SessionRegistryConfig{HeartbeatTimeout: 10 * time.Second})
	registry.now = func() time.Time { return now }

	registry.Add(AuthSession{
		SessionID: "active",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_01", Subject: "subject_active"},
		TenantID:  "org_01",
	}, 30*time.Second)

	registry.Add(AuthSession{
		SessionID: "stale_lease",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_02", Subject: "subject_stale"},
		TenantID:  "org_01",
	}, 5*time.Second)

	registry.Add(AuthSession{
		SessionID: "stale_heartbeat",
		Identity:  controlbackend.Identity{OrgID: "org_01", NodeID: "node_03", Subject: "subject_hb"},
		TenantID:  "org_01",
	}, 30*time.Second)

	now = now.Add(8 * time.Second)
	if err := registry.Touch("active", 0); err != nil {
		t.Fatalf("touch active: %v", err)
	}

	now = now.Add(7 * time.Second)
	evicted := registry.EvictStale()
	if len(evicted) != 2 {
		t.Fatalf("expected 2 evicted sessions, got %d", len(evicted))
	}

	if _, ok := registry.Get("active"); !ok {
		t.Fatalf("expected active session to stay")
	}
	if _, ok := registry.Get("stale_lease"); ok {
		t.Fatalf("expected stale_lease to be evicted")
	}
	if _, ok := registry.Get("stale_heartbeat"); ok {
		t.Fatalf("expected stale_heartbeat to be evicted")
	}
}
