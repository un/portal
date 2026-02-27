package relay

import (
	"errors"
	"testing"
	"time"
)

func TestLimitGuardEnforcesSessionConcurrency(t *testing.T) {
	t.Parallel()

	guard := NewLimitGuard(LimitConfig{MaxConcurrentPerSession: 1})
	release, err := guard.TryAcquire("subject_a", "org_01", "session_01")
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}

	_, err = guard.TryAcquire("subject_a", "org_01", "session_01")
	if err == nil {
		t.Fatalf("expected session cap error")
	}

	var limitErr *LimitError
	if !errors.As(err, &limitErr) {
		t.Fatalf("expected limit error, got %T", err)
	}
	if limitErr.Violation.Kind != LimitKindSessionStreams {
		t.Fatalf("expected session stream violation, got %s", limitErr.Violation.Kind)
	}

	release()
}

func TestLimitGuardEnforcesTenantAndGlobalCaps(t *testing.T) {
	t.Parallel()

	guard := NewLimitGuard(LimitConfig{MaxConcurrentGlobal: 2, MaxConcurrentPerTenant: 1})
	releaseA, err := guard.TryAcquire("subject_a", "org_01", "session_a")
	if err != nil {
		t.Fatalf("acquire A: %v", err)
	}

	_, err = guard.TryAcquire("subject_b", "org_01", "session_b")
	if err == nil {
		t.Fatalf("expected tenant cap error")
	}

	releaseB, err := guard.TryAcquire("subject_c", "org_02", "session_c")
	if err != nil {
		t.Fatalf("acquire B: %v", err)
	}

	_, err = guard.TryAcquire("subject_d", "org_03", "session_d")
	if err == nil {
		t.Fatalf("expected global cap error")
	}

	releaseA()
	releaseB()
}

func TestLimitGuardEnforcesIdentityRate(t *testing.T) {
	t.Parallel()

	now := time.Unix(10000, 0)
	guard := NewLimitGuard(LimitConfig{MaxOpenPerMinuteIdentity: 2})
	guard.now = func() time.Time { return now }

	releaseA, err := guard.TryAcquire("subject_a", "org_01", "session_01")
	if err != nil {
		t.Fatalf("acquire A: %v", err)
	}
	releaseA()

	releaseB, err := guard.TryAcquire("subject_a", "org_01", "session_01")
	if err != nil {
		t.Fatalf("acquire B: %v", err)
	}
	releaseB()

	_, err = guard.TryAcquire("subject_a", "org_01", "session_01")
	if err == nil {
		t.Fatalf("expected rate limit error")
	}

	violations := guard.Violations()
	if len(violations) == 0 {
		t.Fatalf("expected recorded violations")
	}
	if violations[len(violations)-1].Kind != LimitKindIdentityRate {
		t.Fatalf("expected identity rate violation, got %s", violations[len(violations)-1].Kind)
	}

	now = now.Add(time.Minute)
	releaseC, err := guard.TryAcquire("subject_a", "org_01", "session_01")
	if err != nil {
		t.Fatalf("expected new minute to reset rate, got %v", err)
	}
	releaseC()
}
