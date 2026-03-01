package runtime

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
)

type captureRevocationAuditor struct {
	mu     sync.Mutex
	events []RevocationAuditEvent
}

func (a *captureRevocationAuditor) RecordRevocation(event RevocationAuditEvent) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = append(a.events, event)
}

func (a *captureRevocationAuditor) snapshot() []RevocationAuditEvent {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]RevocationAuditEvent, len(a.events))
	copy(out, a.events)
	return out
}

func TestRevocationWatcherDrainsImmediatelyOnTokenRevoke(t *testing.T) {
	t.Parallel()

	drainer := NewDrainController()
	if err := drainer.BeginStream(); err != nil {
		t.Fatalf("begin stream: %v", err)
	}

	events := make(chan controlbackend.Event, 1)
	watcher := &RevocationWatcher{Drainer: drainer}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go watcher.Run(ctx, events)

	events <- controlbackend.Event{Topic: "token.revoke", Version: "1"}

	deadline := time.Now().Add(100 * time.Millisecond)
	for drainer.State() != controlbackend.StateDraining && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}

	if drainer.State() != controlbackend.StateDraining {
		t.Fatalf("expected draining state after token revoke, got %s", drainer.State())
	}

	err := drainer.BeginStream()
	if !errors.Is(err, ErrDraining) {
		t.Fatalf("expected ErrDraining for new stream after revoke, got %v", err)
	}
}

func TestRevocationWatcherPolicyChangeDrainIsDeterministic(t *testing.T) {
	t.Parallel()

	drainer := NewDrainController()
	if err := drainer.BeginStream(); err != nil {
		t.Fatalf("begin stream: %v", err)
	}

	events := make(chan controlbackend.Event, 1)
	watcher := &RevocationWatcher{Drainer: drainer}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go watcher.Run(ctx, events)

	events <- controlbackend.Event{Topic: "policy.change", Version: "2"}

	deadline := time.Now().Add(100 * time.Millisecond)
	for drainer.State() != controlbackend.StateDraining && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if drainer.State() != controlbackend.StateDraining {
		t.Fatalf("expected draining state after policy change, got %s", drainer.State())
	}

	waitDone := make(chan error, 1)
	go func() {
		waitDone <- drainer.Wait(context.Background())
	}()

	select {
	case <-waitDone:
		t.Fatalf("drain wait completed before in-flight stream ended")
	case <-time.After(10 * time.Millisecond):
	}

	drainer.EndStream()

	if err := <-waitDone; err != nil {
		t.Fatalf("expected drain wait to succeed, got %v", err)
	}
	if drainer.State() != controlbackend.StateDisconnected {
		t.Fatalf("expected disconnected state after drain completion, got %s", drainer.State())
	}
}

func TestRevocationWatcherAuditsRevokeAndPolicyDrain(t *testing.T) {
	t.Parallel()

	drainer := NewDrainController()
	auditor := &captureRevocationAuditor{}
	watcher := &RevocationWatcher{Drainer: drainer, Auditor: auditor}

	events := make(chan controlbackend.Event, 3)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go watcher.Run(ctx, events)

	events <- controlbackend.Event{Topic: "token.revoke", Version: "1"}
	events <- controlbackend.Event{Topic: "policy.change", Version: "2"}
	events <- controlbackend.Event{Topic: "active-port.upsert", Version: "3"}

	deadline := time.Now().Add(100 * time.Millisecond)
	for len(auditor.snapshot()) < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}

	auditEvents := auditor.snapshot()
	if len(auditEvents) != 2 {
		t.Fatalf("expected two revocation audit events, got %d", len(auditEvents))
	}
	if auditEvents[0].Topic != "token.revoke" || auditEvents[0].Action != "start_drain" {
		t.Fatalf("unexpected first audit event: %+v", auditEvents[0])
	}
	if auditEvents[0].SchemaVersion != "audit.event.v1" || auditEvents[0].Component != "runtime" || auditEvents[0].Reason != "token.revoke" {
		t.Fatalf("unexpected first audit schema fields: %+v", auditEvents[0])
	}
	if auditEvents[1].Topic != "policy.change" || auditEvents[1].Action != "start_drain" {
		t.Fatalf("unexpected second audit event: %+v", auditEvents[1])
	}
	if auditEvents[1].SchemaVersion != "audit.event.v1" || auditEvents[1].Component != "runtime" || auditEvents[1].Reason != "policy.change" {
		t.Fatalf("unexpected second audit schema fields: %+v", auditEvents[1])
	}
}
