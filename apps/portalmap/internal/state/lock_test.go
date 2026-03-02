package state

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAcquireLockTimesOutUnderContention(t *testing.T) {
	lockFile := filepath.Join(t.TempDir(), "portalmap.state.lock")

	first, err := AcquireLock(lockFile, LockOptions{Timeout: 200 * time.Millisecond})
	if err != nil {
		t.Fatalf("acquire first lock: %v", err)
	}
	defer func() {
		_ = first.Release()
	}()

	_, err = AcquireLock(lockFile, LockOptions{
		Timeout:        80 * time.Millisecond,
		InitialBackoff: 5 * time.Millisecond,
		MaxBackoff:     10 * time.Millisecond,
		StaleAfter:     10 * time.Second,
	})
	if err == nil {
		t.Fatal("expected lock timeout error")
	}
	if ErrorCode(err) != CodeStateLockTimeout {
		t.Fatalf("expected %s, got %q (%v)", CodeStateLockTimeout, ErrorCode(err), err)
	}
}

func TestAcquireLockStealsStaleLockByAge(t *testing.T) {
	lockFile := filepath.Join(t.TempDir(), "portalmap.state.lock")
	startedAt := time.Now().UTC().Add(-2 * time.Minute)
	raw := `{"pid":999999,"host":"other-host","command":"portalmap run","started_at":"` + startedAt.Format(time.RFC3339Nano) + `"}`
	if err := os.WriteFile(lockFile, []byte(raw), 0o600); err != nil {
		t.Fatalf("seed stale lock: %v", err)
	}

	var warnings []string
	lock, err := AcquireLock(lockFile, LockOptions{
		Timeout:        500 * time.Millisecond,
		InitialBackoff: time.Millisecond,
		MaxBackoff:     3 * time.Millisecond,
		StaleAfter:     30 * time.Second,
		Warningf: func(format string, args ...any) {
			warnings = append(warnings, fmt.Sprintf(format, args...))
		},
	})
	if err != nil {
		t.Fatalf("acquire lock after stale lock: %v", err)
	}
	defer func() {
		_ = lock.Release()
	}()

	if len(warnings) == 0 {
		t.Fatal("expected stale-lock warning")
	}
	if !strings.Contains(warnings[0], "stealing stale state lock") {
		t.Fatalf("unexpected warning %q", warnings[0])
	}
}

func TestAcquireLockStealsDeadPIDOnSameHost(t *testing.T) {
	lockFile := filepath.Join(t.TempDir(), "portalmap.state.lock")
	host, err := os.Hostname()
	if err != nil {
		t.Fatalf("hostname: %v", err)
	}
	startedAt := time.Now().UTC()
	raw := `{"pid":999999,"host":"` + host + `","command":"portalmap run","started_at":"` + startedAt.Format(time.RFC3339Nano) + `"}`
	if err := os.WriteFile(lockFile, []byte(raw), 0o600); err != nil {
		t.Fatalf("seed lock file: %v", err)
	}

	lock, err := AcquireLock(lockFile, LockOptions{Timeout: 250 * time.Millisecond, StaleAfter: 5 * time.Minute})
	if err != nil {
		t.Fatalf("acquire lock with dead pid: %v", err)
	}
	defer func() {
		_ = lock.Release()
	}()
}
