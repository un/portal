package runtime

import (
	"context"
	"sync"
	"testing"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
)

type fakeLeaseManager struct {
	mu         sync.Mutex
	attempts   int
	failFirst  int
	lastRenew  controlbackend.LeaseRenewal
	successful int
}

func (m *fakeLeaseManager) RenewLease(_ context.Context, renewal controlbackend.LeaseRenewal) (controlbackend.Lease, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.attempts++
	m.lastRenew = renewal
	if m.attempts <= m.failFirst {
		return controlbackend.Lease{}, controlbackend.NewBackendError("lease.renew", controlbackend.ErrorUnavailable, "transient", nil)
	}
	m.successful++
	return controlbackend.Lease{LeaseID: renewal.LeaseID, ExpiresAtMS: renewal.TTLSecond * 1000}, nil
}

func (m *fakeLeaseManager) RevokeLease(_ context.Context, _ string) error {
	return nil
}

func TestLeaseRenewSchedulerRetriesAndEmitsResults(t *testing.T) {
	manager := &fakeLeaseManager{failFirst: 1}
	results := make([]LeaseRenewResult, 0)

	scheduler := NewLeaseRenewScheduler(manager, func() []controlbackend.LeaseRenewal {
		return []controlbackend.LeaseRenewal{{LeaseID: "lease-1", NodeID: "node-1", TTLSecond: 30}}
	})
	scheduler.Interval = 50 * time.Millisecond
	scheduler.RetryBackoff = time.Millisecond
	scheduler.MaxAttempts = 3
	scheduler.Jitter = 0
	scheduler.OnResult = func(result LeaseRenewResult) {
		results = append(results, result)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Millisecond)
	defer cancel()

	if err := scheduler.Run(ctx); err != nil {
		t.Fatalf("run scheduler failed: %v", err)
	}

	if len(results) < 2 {
		t.Fatalf("expected at least two results (retry + success), got %d", len(results))
	}
	if results[0].Err == nil {
		t.Fatalf("expected first renew result to fail")
	}
	if results[1].Err != nil {
		t.Fatalf("expected second renew result to succeed, got %v", results[1].Err)
	}
}
