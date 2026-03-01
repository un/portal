package runtime

import (
	"context"
	goruntime "runtime"
	"sync"
	"testing"
	"time"

	"github.com/un/portal/apps/agent-cli/internal/auth"
	controlbackend "github.com/un/portal/packages/control-backend"
)

type flappingControlPlane struct {
	mu      sync.Mutex
	calls   int
	updates int
}

func (p *flappingControlPlane) ListMappings(_ context.Context) ([]Mapping, error) {
	return []Mapping{{ID: "map-soak", LocalPort: 3400}}, nil
}

func (p *flappingControlPlane) Subscribe(ctx context.Context, _ string) (<-chan MappingUpdate, error) {
	p.mu.Lock()
	p.calls++
	call := p.calls
	p.mu.Unlock()

	ch := make(chan MappingUpdate, 2)
	go func() {
		defer close(ch)
		if call%3 == 0 {
			ch <- MappingUpdate{ID: "map-soak", LocalPort: 3400 + uint16(call%5), Revision: uint64(call)}
		}
		timer := time.NewTimer(2 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
		case <-timer.C:
		}
	}()
	return ch, nil
}

func TestRuntimeSoakReconnectStormDeterministic(t *testing.T) {
	before := goruntime.NumGoroutine()

	runtimeRunner := &ClientRuntime{
		ControlPlane: &flappingControlPlane{},
		BindManager:  &fakeBindManager{},
		SyncInterval: 5 * time.Millisecond,
		Reconnector: &Reconnector{
			config: BackoffConfig{Base: time.Millisecond, Max: 2 * time.Millisecond, Factor: 2, Jitter: 0},
			sleep:  func(_ context.Context, _ time.Duration) error { return nil },
			random: func() float64 { return 0 },
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	if err := runtimeRunner.Run(ctx, auth.Session{AccessToken: "token", RefreshToken: "refresh", Identity: controlbackend.Identity{Subject: "user-1"}}); err != nil {
		t.Fatalf("runtime soak run failed: %v", err)
	}

	time.Sleep(10 * time.Millisecond)
	after := goruntime.NumGoroutine()
	if after-before > 25 {
		t.Fatalf("expected bounded goroutine growth, before=%d after=%d", before, after)
	}
}

func TestRuntimeSoakRevocationBurstDeterministic(t *testing.T) {
	plane := &fakeControlPlane{mappings: []Mapping{{ID: "map-soak-revoke", LocalPort: 3500}}}
	runner := &ClientRuntime{ControlPlane: plane, BindManager: &fakeBindManager{}, SyncInterval: 5 * time.Millisecond, Drainer: NewDrainController()}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		errCh <- runner.Run(ctx, auth.Session{AccessToken: "token", RefreshToken: "refresh", Identity: controlbackend.Identity{Subject: "user-1"}})
	}()

	deadline := time.Now().Add(100 * time.Millisecond)
	for {
		plane.mu.Lock()
		if plane.events != nil {
			for i := 0; i < 8; i++ {
				func() {
					defer func() {
						_ = recover()
					}()
					plane.events <- MappingUpdate{Topic: "token.revoke", Version: "12", Revision: 12, Drain: true}
				}()
			}
			plane.mu.Unlock()
			break
		}
		plane.mu.Unlock()
		if time.Now().After(deadline) {
			t.Fatalf("runtime did not subscribe before revocation burst")
		}
		time.Sleep(time.Millisecond)
	}

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("runtime failed under revocation burst: %v", err)
		}
	case <-time.After(120 * time.Millisecond):
		t.Fatalf("runtime did not complete under revocation burst")
	}
}

func TestRuntimeSoakRepeatedDrainCycles(t *testing.T) {
	for i := 0; i < 40; i++ {
		drainer := NewDrainController()
		if err := drainer.BeginStream(); err != nil {
			t.Fatalf("cycle %d begin stream failed: %v", i, err)
		}
		drainer.StartDrain()
		drainer.EndStream()
		if err := drainer.Wait(context.Background()); err != nil {
			t.Fatalf("cycle %d wait failed: %v", i, err)
		}
		if state := drainer.State(); state != controlbackend.StateDisconnected {
			t.Fatalf("cycle %d expected disconnected, got %s", i, state)
		}
	}
}
