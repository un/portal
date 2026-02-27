package relay

import (
	"testing"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

func TestWarmIdleCacheReusesWithinWindow(t *testing.T) {
	t.Parallel()

	now := time.Unix(5000, 0)
	cache := NewWarmIdleCache(15 * time.Minute)
	cache.now = func() time.Time { return now }

	routeKey := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 8080}
	if _, err := cache.Put(routeKey, "session_server"); err != nil {
		t.Fatalf("put: %v", err)
	}

	now = now.Add(10 * time.Minute)
	entry, ok, err := cache.Acquire(routeKey)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	if !ok {
		t.Fatalf("expected warm entry to be reused")
	}
	if entry.ReuseCount != 1 {
		t.Fatalf("expected reuse count 1, got %d", entry.ReuseCount)
	}
}

func TestWarmIdleCacheExpiresAfterTimeout(t *testing.T) {
	t.Parallel()

	now := time.Unix(6000, 0)
	cache := NewWarmIdleCache(time.Minute)
	cache.now = func() time.Time { return now }

	routeKey := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 9090}
	if _, err := cache.Put(routeKey, "session_server"); err != nil {
		t.Fatalf("put: %v", err)
	}

	now = now.Add(90 * time.Second)
	_, ok, err := cache.Acquire(routeKey)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	if ok {
		t.Fatalf("expected warm entry to expire")
	}
}

func TestWarmIdleCacheEvictExpired(t *testing.T) {
	t.Parallel()

	now := time.Unix(7000, 0)
	cache := NewWarmIdleCache(2 * time.Minute)
	cache.now = func() time.Time { return now }

	routeA := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_a", RemotePort: 1000}
	routeB := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_b", RemotePort: 1001}

	if _, err := cache.Put(routeA, "session_a"); err != nil {
		t.Fatalf("put routeA: %v", err)
	}
	if _, err := cache.Put(routeB, "session_b"); err != nil {
		t.Fatalf("put routeB: %v", err)
	}

	now = now.Add(3 * time.Minute)
	evicted := cache.EvictExpired()
	if len(evicted) != 2 {
		t.Fatalf("expected 2 evicted entries, got %d", len(evicted))
	}
	if cache.Len() != 0 {
		t.Fatalf("expected cache to be empty")
	}
}
