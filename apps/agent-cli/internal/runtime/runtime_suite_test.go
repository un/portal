package runtime

import (
	"context"
	"errors"
	"testing"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type fakePortScanner struct {
	ports []uint16
	calls int
}

func (s *fakePortScanner) ListOpenPorts(_ context.Context) ([]uint16, error) {
	s.calls++
	return append([]uint16{}, s.ports...), nil
}

func TestWarmIdleLifecycleTracksMultipleActiveStreams(t *testing.T) {
	lifecycle := NewWarmIdleLifecycle(15 * time.Minute)

	if !lifecycle.OnConnect("map-multi") {
		t.Fatalf("first connect should dial")
	}
	if lifecycle.OnConnect("map-multi") {
		t.Fatalf("second concurrent connect should reuse active path")
	}

	lifecycle.OnStreamClosed("map-multi")
	if state := lifecycle.State("map-multi"); state != controlbackend.StateActive {
		t.Fatalf("expected active while one stream remains, got %s", state)
	}

	lifecycle.OnStreamClosed("map-multi")
	if state := lifecycle.State("map-multi"); state != controlbackend.StateWarmIdle {
		t.Fatalf("expected warm idle after all streams close, got %s", state)
	}
}

func TestWarmIdleLifecycleDisconnectForcesFreshDial(t *testing.T) {
	lifecycle := NewWarmIdleLifecycle(15 * time.Minute)
	if !lifecycle.OnConnect("map-reset") {
		t.Fatalf("first connect should dial")
	}
	lifecycle.OnStreamClosed("map-reset")
	lifecycle.Disconnect("map-reset")

	if !lifecycle.OnConnect("map-reset") {
		t.Fatalf("connect after disconnect should force fresh dial")
	}
}

func TestDrainControllerImmediateDrainWithoutInFlight(t *testing.T) {
	d := NewDrainController()
	d.StartDrain()

	if state := d.State(); state != controlbackend.StateDisconnected {
		t.Fatalf("expected immediate disconnected state, got %s", state)
	}
	if err := d.Wait(context.Background()); err != nil {
		t.Fatalf("wait should return immediately when no in-flight streams: %v", err)
	}
}

func TestReconnectorReturnsContextCanceledDuringBackoff(t *testing.T) {
	r := NewReconnector(BackoffConfig{Base: 10 * time.Millisecond, Max: 10 * time.Millisecond, Factor: 2})
	r.sleep = func(ctx context.Context, _ time.Duration) error {
		<-ctx.Done()
		return ctx.Err()
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	attempt := 0
	errCh := make(chan error, 1)
	go func() {
		errCh <- r.Run(ctx, func(context.Context) error {
			attempt++
			return controlbackend.NewBackendError("sync", controlbackend.ErrorUnavailable, "retry", errors.New("temporary"))
		})
	}()

	time.Sleep(2 * time.Millisecond)
	cancel()
	err := <-errCh
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context canceled, got %v", err)
	}
	if attempt == 0 {
		t.Fatalf("expected at least one reconnect attempt")
	}
}

func TestMappingSyncApplierPreservesRevisionAcrossSnapshotReplace(t *testing.T) {
	applier := NewMappingSyncApplier()
	_, _ = applier.ApplyUpdate(MappingUpdate{ID: "map-rev", LocalPort: 3000, Revision: 5})

	applier.ReplaceSnapshot([]Mapping{{ID: "map-rev", LocalPort: 3000}})

	_, changed := applier.ApplyUpdate(MappingUpdate{ID: "map-rev", LocalPort: 3010, Revision: 4})
	if changed {
		t.Fatalf("stale update should remain ignored after snapshot replacement")
	}
}

func TestServerPortDiscoveryRunPollsUntilContextCancel(t *testing.T) {
	scanner := &fakePortScanner{ports: []uint16{8080}}
	publisher := &fakePortPublisher{}
	discovery := NewServerPortDiscovery(scanner, publisher)
	discovery.PollInterval = 5 * time.Millisecond
	discovery.DebounceWindow = 0

	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Millisecond)
	defer cancel()

	err := discovery.Run(ctx)
	if err != nil {
		t.Fatalf("run should stop cleanly on context cancel: %v", err)
	}
	if scanner.calls < 2 {
		t.Fatalf("expected repeated scans, got %d", scanner.calls)
	}
	if len(publisher.published) == 0 {
		t.Fatalf("expected at least one publication from run loop")
	}
}
