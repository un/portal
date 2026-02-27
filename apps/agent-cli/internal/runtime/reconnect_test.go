package runtime

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

func TestReconnectorBackoffCapsAtMax(t *testing.T) {
	r := NewReconnector(BackoffConfig{Base: 10 * time.Millisecond, Max: 25 * time.Millisecond, Factor: 2})

	delays := []time.Duration{}
	r.sleep = func(_ context.Context, d time.Duration) error {
		delays = append(delays, d)
		return nil
	}

	attempt := 0
	err := r.Run(context.Background(), func(context.Context) error {
		attempt++
		if attempt < 5 {
			return controlbackend.NewBackendError("subscribe", controlbackend.ErrorUnavailable, "transient", fmt.Errorf("boom"))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}

	if attempt != 5 {
		t.Fatalf("expected 5 attempts, got %d", attempt)
	}
	expected := []time.Duration{10 * time.Millisecond, 20 * time.Millisecond, 25 * time.Millisecond, 25 * time.Millisecond}
	if len(delays) != len(expected) {
		t.Fatalf("expected %d delays, got %d", len(expected), len(delays))
	}
	for i := range expected {
		if delays[i] != expected[i] {
			t.Fatalf("unexpected delay at %d: got %v want %v", i, delays[i], expected[i])
		}
	}
}

func TestReconnectorFailFastOnNeverRetry(t *testing.T) {
	r := NewReconnector(BackoffConfig{Base: 10 * time.Millisecond, Max: 20 * time.Millisecond, Factor: 2})
	slept := 0
	r.sleep = func(_ context.Context, _ time.Duration) error {
		slept++
		return nil
	}

	err := r.Run(context.Background(), func(context.Context) error {
		return controlbackend.NewBackendError("subscribe", controlbackend.ErrorAuthInvalidToken, "invalid token", errors.New("denied"))
	})
	if err == nil {
		t.Fatalf("expected fail-fast error")
	}
	if slept != 0 {
		t.Fatalf("expected no backoff sleep on non-retryable error")
	}
}

func TestReconnectorImmediateRetrySkipsBackoff(t *testing.T) {
	r := NewReconnector(BackoffConfig{Base: 10 * time.Millisecond, Max: 20 * time.Millisecond, Factor: 2})
	slept := 0
	r.sleep = func(_ context.Context, _ time.Duration) error {
		slept++
		return nil
	}

	attempt := 0
	err := r.Run(context.Background(), func(context.Context) error {
		attempt++
		if attempt == 1 {
			return controlbackend.NewBackendError("subscribe", controlbackend.ErrorConflict, "retry now", errors.New("conflict"))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}
	if attempt != 2 {
		t.Fatalf("expected 2 attempts, got %d", attempt)
	}
	if slept != 0 {
		t.Fatalf("expected immediate retry without sleep")
	}
}

func TestReconnectorJitterStaysWithinConfiguredBounds(t *testing.T) {
	r := NewReconnector(BackoffConfig{Base: 100 * time.Millisecond, Max: 100 * time.Millisecond, Factor: 2, Jitter: 0.2})

	var slept time.Duration
	r.sleep = func(_ context.Context, d time.Duration) error {
		slept = d
		return nil
	}
	r.random = func() float64 { return 0 }

	attempt := 0
	err := r.Run(context.Background(), func(context.Context) error {
		attempt++
		if attempt == 1 {
			return controlbackend.NewBackendError("subscribe", controlbackend.ErrorUnavailable, "retry", errors.New("temporary"))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}

	if slept != 80*time.Millisecond {
		t.Fatalf("expected jittered delay 80ms, got %v", slept)
	}
}
