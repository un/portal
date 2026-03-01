package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/un/portal/apps/agent-cli/internal/auth"
	"github.com/un/portal/apps/agent-cli/internal/credentials"
	controlbackend "github.com/un/portal/packages/control-backend"
)

type fakeControlPlane struct {
	mu               sync.Mutex
	calls            int
	firstError       error
	mappings         []Mapping
	events           chan MappingUpdate
	subscribeCalls   int
	subscribeCursors []string
	subscribeErrors  []error
	closeOnCall      int
}

func (f *fakeControlPlane) ListMappings(_ context.Context) ([]Mapping, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.calls == 1 && f.firstError != nil {
		return nil, f.firstError
	}
	return append([]Mapping{}, f.mappings...), nil
}

func (f *fakeControlPlane) Subscribe(ctx context.Context, cursor string) (<-chan MappingUpdate, error) {
	f.mu.Lock()
	f.subscribeCalls++
	f.subscribeCursors = append(f.subscribeCursors, cursor)
	call := f.subscribeCalls
	if len(f.subscribeErrors) > 0 {
		err := f.subscribeErrors[0]
		f.subscribeErrors = f.subscribeErrors[1:]
		f.mu.Unlock()
		return nil, err
	}
	f.mu.Unlock()

	ch := make(chan MappingUpdate, 2)
	f.mu.Lock()
	f.events = ch
	closeFirst := f.closeOnCall > 0 && call == f.closeOnCall
	f.mu.Unlock()

	go func() {
		if closeFirst {
			time.Sleep(2 * time.Millisecond)
			close(ch)
			return
		}
		<-ctx.Done()
		close(ch)
	}()
	return ch, nil
}

type fakeBindManager struct {
	mu       sync.Mutex
	applied  int
	lastSize int
}

type scriptedControlPlane struct {
	mu       sync.Mutex
	calls    int
	cursors  []string
	mappings []Mapping
}

type replayControlPlane struct {
	mu      sync.Mutex
	calls   int
	cursors []string
}

func (p *replayControlPlane) ListMappings(_ context.Context) ([]Mapping, error) {
	return []Mapping{}, nil
}

func (p *replayControlPlane) Subscribe(ctx context.Context, cursor string) (<-chan MappingUpdate, error) {
	p.mu.Lock()
	p.calls++
	call := p.calls
	p.cursors = append(p.cursors, cursor)
	p.mu.Unlock()

	ch := make(chan MappingUpdate, 4)
	go func() {
		defer close(ch)
		switch call {
		case 1:
			ch <- MappingUpdate{ID: "map-replay", LocalPort: 3000, Revision: 1}
			return
		case 2:
			ch <- MappingUpdate{ID: "map-replay", LocalPort: 3000, Revision: 1}
			ch <- MappingUpdate{ID: "map-replay", LocalPort: 3001, Revision: 2}
			<-ctx.Done()
		}
	}()
	return ch, nil
}

type captureBindManager struct {
	mu        sync.Mutex
	snapshots [][]Mapping
}

type captureAuditor struct {
	mu     sync.Mutex
	events []RevocationAuditEvent
}

func (a *captureAuditor) RecordRevocation(event RevocationAuditEvent) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = append(a.events, event)
}

func (m *captureBindManager) ApplyMappings(_ context.Context, mappings []Mapping) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	copySnapshot := make([]Mapping, len(mappings))
	copy(copySnapshot, mappings)
	m.snapshots = append(m.snapshots, copySnapshot)
	return nil
}

func (p *scriptedControlPlane) ListMappings(_ context.Context) ([]Mapping, error) {
	return append([]Mapping{}, p.mappings...), nil
}

func (p *scriptedControlPlane) Subscribe(ctx context.Context, cursor string) (<-chan MappingUpdate, error) {
	p.mu.Lock()
	p.calls++
	call := p.calls
	p.cursors = append(p.cursors, cursor)
	p.mu.Unlock()

	ch := make(chan MappingUpdate, 4)
	go func() {
		defer close(ch)
		if call == 1 {
			ch <- MappingUpdate{ID: "map-cursor", LocalPort: 3100, Revision: 5}
			return
		}
		<-ctx.Done()
	}()
	return ch, nil
}

func (m *fakeBindManager) ApplyMappings(_ context.Context, mappings []Mapping) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.applied++
	m.lastSize = len(mappings)
	return nil
}

func TestClientRuntimeRecoversFromTransientSyncErrors(t *testing.T) {
	control := &fakeControlPlane{
		firstError: fmt.Errorf("transient unavailable"),
		mappings: []Mapping{{
			ID:        "map-1",
			LocalPort: 3000,
		}},
	}
	binder := &fakeBindManager{}
	runtime := &ClientRuntime{ControlPlane: control, BindManager: binder, SyncInterval: 5 * time.Millisecond}

	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Millisecond)
	defer cancel()

	err := runtime.Run(ctx, auth.Session{AccessToken: "token", RefreshToken: "refresh", Identity: controlbackend.Identity{Subject: "user-1"}})
	if err != nil {
		t.Fatalf("run returned unexpected error: %v", err)
	}

	binder.mu.Lock()
	defer binder.mu.Unlock()
	if binder.applied == 0 {
		t.Fatalf("expected mappings to eventually apply")
	}
}

func TestClientRuntimeFailsWhenControlPlaneUnavailable(t *testing.T) {
	subscribeErr := controlbackend.NewBackendError("subscribe", controlbackend.ErrorUnavailable, "control-plane unavailable", errors.New("dial failed"))
	subscribeErr.Retry = controlbackend.RetryNever

	control := &fakeControlPlane{
		firstError:      fmt.Errorf("control-plane unavailable"),
		subscribeErrors: []error{subscribeErr},
	}
	binder := &fakeBindManager{}
	reconnector := NewReconnector(BackoffConfig{Base: time.Millisecond, Max: 2 * time.Millisecond, Factor: 2})
	reconnector.sleep = func(_ context.Context, _ time.Duration) error { return nil }
	runtime := &ClientRuntime{ControlPlane: control, BindManager: binder, SyncInterval: 5 * time.Millisecond, Reconnector: reconnector}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	err := runtime.Run(ctx, auth.Session{AccessToken: "token", RefreshToken: "refresh", Identity: controlbackend.Identity{Subject: "user-1"}})
	if err == nil {
		t.Fatalf("expected runtime failure when control plane is unavailable")
	}
	if !strings.Contains(err.Error(), "subscribe mappings") {
		t.Fatalf("expected subscribe failure context, got %v", err)
	}

	binder.mu.Lock()
	defer binder.mu.Unlock()
	if binder.applied != 0 {
		t.Fatalf("expected no fallback mapping apply during outage, got %d", binder.applied)
	}
}

func TestClientRuntimeOnLocalConnectionUsesOnDemandConnector(t *testing.T) {
	dialer := &fakeDialer{}
	runtime := &ClientRuntime{Connector: NewOnDemandConnector(dialer, 50*time.Millisecond)}
	if err := runtime.OnLocalConnection(context.Background(), Mapping{ID: "map-1", LocalPort: 3000}); err != nil {
		t.Fatalf("on local connection failed: %v", err)
	}

	dialer.mu.Lock()
	defer dialer.mu.Unlock()
	if dialer.calls != 1 {
		t.Fatalf("expected one dial call, got %d", dialer.calls)
	}
}

func TestClientRuntimeReconnectsSubscriptionAfterDrop(t *testing.T) {
	control := &fakeControlPlane{
		mappings: []Mapping{{ID: "map-1", LocalPort: 3000}},
		subscribeErrors: []error{
			controlbackend.NewBackendError("subscribe", controlbackend.ErrorUnavailable, "transient", fmt.Errorf("temporary")),
		},
		closeOnCall: 2,
	}
	binder := &fakeBindManager{}
	reconnector := NewReconnector(BackoffConfig{Base: time.Millisecond, Max: 2 * time.Millisecond, Factor: 2})
	reconnector.sleep = func(_ context.Context, _ time.Duration) error { return nil }
	runtime := &ClientRuntime{ControlPlane: control, BindManager: binder, SyncInterval: 50 * time.Millisecond, Reconnector: reconnector}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	err := runtime.Run(ctx, auth.Session{AccessToken: "token", RefreshToken: "refresh", Identity: controlbackend.Identity{Subject: "user-1"}})
	if err != nil {
		t.Fatalf("run returned unexpected error: %v", err)
	}

	control.mu.Lock()
	defer control.mu.Unlock()
	if control.subscribeCalls < 3 {
		t.Fatalf("expected subscribe retries and reconnect, got %d subscribe calls", control.subscribeCalls)
	}
}

func TestClientRuntimePersistsCursorAndReusesOnReconnect(t *testing.T) {
	store := credentials.NewMemoryStore()
	cursorStore := NewCredentialCursorStore(store)

	plane := &scriptedControlPlane{mappings: []Mapping{{ID: "map-cursor", LocalPort: 3000}}}
	binder := &fakeBindManager{}
	runtime := &ClientRuntime{ControlPlane: plane, BindManager: binder, SyncInterval: 50 * time.Millisecond, CursorStore: cursorStore}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	err := runtime.Run(ctx, auth.Session{AccessToken: "token", RefreshToken: "refresh", Identity: controlbackend.Identity{Subject: "user-1"}})
	if err != nil {
		t.Fatalf("run returned unexpected error: %v", err)
	}

	cursor, err := cursorStore.Load(context.Background())
	if err != nil {
		t.Fatalf("load cursor failed: %v", err)
	}
	if cursor != "5" {
		t.Fatalf("expected persisted cursor 5, got %q", cursor)
	}

	plane.mu.Lock()
	defer plane.mu.Unlock()
	if len(plane.cursors) < 2 {
		t.Fatalf("expected reconnect subscribe calls, got %d", len(plane.cursors))
	}
	if plane.cursors[1] != "5" {
		t.Fatalf("expected reconnect to use cursor 5, got %q", plane.cursors[1])
	}
}

func TestClientRuntimeReconnectReplayRecoversMissedUpdatesWithoutDuplicates(t *testing.T) {
	store := credentials.NewMemoryStore()
	cursorStore := NewCredentialCursorStore(store)

	plane := &replayControlPlane{}
	binder := &captureBindManager{}
	runtime := &ClientRuntime{ControlPlane: plane, BindManager: binder, SyncInterval: 50 * time.Millisecond, CursorStore: cursorStore}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	err := runtime.Run(ctx, auth.Session{AccessToken: "token", RefreshToken: "refresh", Identity: controlbackend.Identity{Subject: "user-1"}})
	if err != nil {
		t.Fatalf("run returned unexpected error: %v", err)
	}

	plane.mu.Lock()
	if len(plane.cursors) < 2 {
		plane.mu.Unlock()
		t.Fatalf("expected reconnect subscribe calls, got %d", len(plane.cursors))
	}
	if plane.cursors[1] != "1" {
		plane.mu.Unlock()
		t.Fatalf("expected reconnect cursor 1, got %q", plane.cursors[1])
	}
	plane.mu.Unlock()

	binder.mu.Lock()
	defer binder.mu.Unlock()
	if len(binder.snapshots) != 3 {
		t.Fatalf("expected 3 mapping apply calls (initial + rev1 + rev2), got %d", len(binder.snapshots))
	}
	last := binder.snapshots[len(binder.snapshots)-1]
	if len(last) != 1 || last[0].LocalPort != 3001 {
		t.Fatalf("expected final replayed mapping at local port 3001, got %+v", last)
	}
}

func TestClientRuntimeRevocationEventTriggersDrainAndBlocksNewStreams(t *testing.T) {
	plane := &fakeControlPlane{mappings: []Mapping{{ID: "map-revoke", LocalPort: 3200}}}
	binder := &fakeBindManager{}
	drainer := NewDrainController()
	auditor := &captureAuditor{}

	runtime := &ClientRuntime{ControlPlane: plane, BindManager: binder, SyncInterval: 50 * time.Millisecond, Drainer: drainer, Auditor: auditor}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- runtime.Run(ctx, auth.Session{AccessToken: "token", RefreshToken: "refresh", Identity: controlbackend.Identity{Subject: "user-1"}})
	}()

	deadline := time.Now().Add(100 * time.Millisecond)
	for {
		plane.mu.Lock()
		if plane.subscribeCalls > 0 {
			if plane.events != nil {
				plane.events <- MappingUpdate{Topic: "token.revoke", Version: "9", Revision: 9, Drain: true}
			}
			plane.mu.Unlock()
			break
		}
		plane.mu.Unlock()
		if time.Now().After(deadline) {
			cancel()
			t.Fatalf("runtime did not subscribe before deadline")
		}
		time.Sleep(time.Millisecond)
	}

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("runtime returned error: %v", err)
		}
	case <-time.After(100 * time.Millisecond):
		cancel()
		t.Fatalf("runtime did not exit after revocation event")
	}

	err := runtime.OnLocalConnection(context.Background(), Mapping{ID: "map-revoke", LocalPort: 3200})
	if !errors.Is(err, ErrDraining) {
		t.Fatalf("expected ErrDraining after revocation, got %v", err)
	}

	auditor.mu.Lock()
	defer auditor.mu.Unlock()
	if len(auditor.events) == 0 {
		t.Fatalf("expected revocation audit event")
	}
	if auditor.events[0].Topic != "token.revoke" {
		t.Fatalf("unexpected audit topic: %+v", auditor.events[0])
	}
	if auditor.events[0].SchemaVersion != "audit.event.v1" || auditor.events[0].Component != "runtime" || auditor.events[0].Reason != "token.revoke" {
		t.Fatalf("unexpected audit schema fields: %+v", auditor.events[0])
	}
}

func TestClientRuntimeContextCancelFinalizesDrainState(t *testing.T) {
	plane := &fakeControlPlane{mappings: []Mapping{{ID: "map-cancel", LocalPort: 3300}}}
	binder := &fakeBindManager{}
	drainer := NewDrainController()
	runtime := &ClientRuntime{ControlPlane: plane, BindManager: binder, SyncInterval: 50 * time.Millisecond, Drainer: drainer}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- runtime.Run(ctx, auth.Session{AccessToken: "token", RefreshToken: "refresh", Identity: controlbackend.Identity{Subject: "user-1"}})
	}()

	deadline := time.Now().Add(100 * time.Millisecond)
	for {
		plane.mu.Lock()
		calls := plane.subscribeCalls
		plane.mu.Unlock()
		if calls > 0 {
			break
		}
		if time.Now().After(deadline) {
			cancel()
			t.Fatalf("runtime did not subscribe before deadline")
		}
		time.Sleep(time.Millisecond)
	}

	cancel()

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("runtime returned error: %v", err)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatalf("runtime did not exit on context cancel")
	}

	if state := drainer.State(); state != controlbackend.StateDisconnected {
		t.Fatalf("expected disconnected state after shutdown drain, got %s", state)
	}
}
