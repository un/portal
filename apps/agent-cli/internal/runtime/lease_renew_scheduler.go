package runtime

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
)

type LeaseRenewResult struct {
	Renewal controlbackend.LeaseRenewal
	Attempt int
	Lease   controlbackend.Lease
	Err     error
}

type LeaseRenewScheduler struct {
	LeaseManager controlbackend.LeaseManager
	Renewals     func() []controlbackend.LeaseRenewal

	Interval     time.Duration
	RetryBackoff time.Duration
	MaxAttempts  int
	Jitter       float64

	OnResult func(LeaseRenewResult)

	randFn func() float64
	sleep  func(context.Context, time.Duration) error
}

func NewLeaseRenewScheduler(manager controlbackend.LeaseManager, renewals func() []controlbackend.LeaseRenewal) *LeaseRenewScheduler {
	return &LeaseRenewScheduler{
		LeaseManager: manager,
		Renewals:     renewals,
		Interval:     20 * time.Second,
		RetryBackoff: 250 * time.Millisecond,
		MaxAttempts:  3,
		Jitter:       0.2,
		randFn:       rand.Float64,
		sleep: func(ctx context.Context, delay time.Duration) error {
			timer := time.NewTimer(delay)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
				return nil
			}
		},
	}
}

func (s *LeaseRenewScheduler) Run(ctx context.Context) error {
	if s == nil || s.LeaseManager == nil || s.Renewals == nil {
		return fmt.Errorf("lease scheduler dependencies are required")
	}
	if s.Interval <= 0 {
		s.Interval = 20 * time.Second
	}
	if s.RetryBackoff <= 0 {
		s.RetryBackoff = 250 * time.Millisecond
	}
	if s.MaxAttempts <= 0 {
		s.MaxAttempts = 3
	}
	if s.Jitter < 0 {
		s.Jitter = 0
	}
	if s.Jitter > 1 {
		s.Jitter = 1
	}

	ticker := time.NewTicker(s.Interval)
	defer ticker.Stop()

	for {
		if err := s.renewOnce(ctx); err != nil {
			return err
		}

		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (s *LeaseRenewScheduler) renewOnce(ctx context.Context) error {
	renewals := s.Renewals()
	for _, renewal := range renewals {
		attempt := 0
		for {
			attempt++
			lease, err := s.LeaseManager.RenewLease(ctx, renewal)
			if s.OnResult != nil {
				s.OnResult(LeaseRenewResult{Renewal: renewal, Attempt: attempt, Lease: lease, Err: err})
			}
			if err == nil {
				break
			}
			if attempt >= s.MaxAttempts {
				break
			}
			delay := jitterDuration(s.RetryBackoff, s.Jitter, s.randFn)
			if err := s.sleep(ctx, delay); err != nil {
				return err
			}
		}
	}

	return nil
}

func jitterDuration(base time.Duration, jitter float64, randFn func() float64) time.Duration {
	if base <= 0 || jitter <= 0 {
		return base
	}
	if randFn == nil {
		randFn = rand.Float64
	}
	multiplier := 1 - jitter + (2 * jitter * randFn())
	if multiplier < 0 {
		multiplier = 0
	}
	out := time.Duration(float64(base) * multiplier)
	if out <= 0 {
		return time.Millisecond
	}
	return out
}
