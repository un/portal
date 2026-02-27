package runtime

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type fakeDialer struct {
	mu      sync.Mutex
	calls   int
	block   time.Duration
	errs    []error
	lastMap Mapping
}

func (d *fakeDialer) OpenPath(ctx context.Context, mapping Mapping) error {
	d.mu.Lock()
	d.calls++
	d.lastMap = mapping
	delay := d.block
	var err error
	if len(d.errs) > 0 {
		err = d.errs[0]
		d.errs = d.errs[1:]
	}
	d.mu.Unlock()

	if delay > 0 {
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return err
}

func TestOnDemandConnectorConnectsOnlyWhenCold(t *testing.T) {
	dialer := &fakeDialer{}
	connector := NewOnDemandConnector(dialer, 100*time.Millisecond)
	mapping := Mapping{ID: "map-1", LocalPort: 3000}

	if err := connector.Connect(context.Background(), mapping); err != nil {
		t.Fatalf("first connect failed: %v", err)
	}
	connector.OnStreamClosed(mapping.ID)
	if err := connector.Connect(context.Background(), mapping); err != nil {
		t.Fatalf("second connect should reuse warm path: %v", err)
	}

	dialer.mu.Lock()
	calls := dialer.calls
	dialer.mu.Unlock()
	if calls != 1 {
		t.Fatalf("expected single dial for warm reuse, got %d", calls)
	}
}

func TestOnDemandConnectorTimeoutIsBounded(t *testing.T) {
	dialer := &fakeDialer{block: 200 * time.Millisecond}
	connector := NewOnDemandConnector(dialer, 20*time.Millisecond)

	err := connector.Connect(context.Background(), Mapping{ID: "map-timeout", LocalPort: 3001})
	if err == nil {
		t.Fatalf("expected timeout error")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}

func TestOnDemandConnectorRetriesTransientDialFailure(t *testing.T) {
	dialer := &fakeDialer{errs: []error{controlbackend.NewBackendError("open", controlbackend.ErrorUnavailable, "temporary", errors.New("unavailable"))}}
	connector := NewOnDemandConnector(dialer, 100*time.Millisecond)
	connector.Reconnect = NewReconnector(BackoffConfig{Base: time.Millisecond, Max: 2 * time.Millisecond, Factor: 2})
	connector.Reconnect.sleep = func(_ context.Context, _ time.Duration) error { return nil }

	if err := connector.Connect(context.Background(), Mapping{ID: "map-retry", LocalPort: 3002}); err != nil {
		t.Fatalf("expected reconnect flow to recover, got %v", err)
	}

	dialer.mu.Lock()
	defer dialer.mu.Unlock()
	if dialer.calls != 2 {
		t.Fatalf("expected 2 dial attempts, got %d", dialer.calls)
	}
}
