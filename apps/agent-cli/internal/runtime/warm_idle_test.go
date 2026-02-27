package runtime

import (
	"testing"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

func TestWarmIdleLifecycleReuseAndExpiry(t *testing.T) {
	now := time.Date(2026, 2, 26, 12, 0, 0, 0, time.UTC)
	lifecycle := NewWarmIdleLifecycle(15 * time.Minute)
	lifecycle.now = func() time.Time { return now }

	shouldDial := lifecycle.OnConnect("map-1")
	if !shouldDial {
		t.Fatalf("first connect should require dialing")
	}
	lifecycle.OnStreamClosed("map-1")
	if lifecycle.State("map-1") != controlbackend.StateWarmIdle {
		t.Fatalf("expected warm idle state after stream closes")
	}

	now = now.Add(10 * time.Minute)
	shouldDial = lifecycle.OnConnect("map-1")
	if shouldDial {
		t.Fatalf("warm mapping should be reused before timeout")
	}
	lifecycle.OnStreamClosed("map-1")

	now = now.Add(16 * time.Minute)
	expired := lifecycle.ExpireIdle()
	if len(expired) != 1 || expired[0] != "map-1" {
		t.Fatalf("expected map-1 to expire, got %#v", expired)
	}
	if lifecycle.State("map-1") != controlbackend.StateDisconnected {
		t.Fatalf("expected disconnected state after idle expiration")
	}
}
