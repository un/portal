package runtime

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeDialer struct {
	mu      sync.Mutex
	calls   int
	block   time.Duration
	lastMap Mapping
}

func (d *fakeDialer) OpenPath(ctx context.Context, mapping Mapping) error {
	d.mu.Lock()
	d.calls++
	d.lastMap = mapping
	delay := d.block
	d.mu.Unlock()

	if delay > 0 {
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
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
