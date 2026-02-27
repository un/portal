package runtime

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/auth"
	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type fakeControlPlane struct {
	mu              sync.Mutex
	calls           int
	firstError      error
	mappings        []Mapping
	events          chan MappingUpdate
	subscribeCalls  int
	subscribeErrors []error
	closeOnCall     int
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

func (f *fakeControlPlane) Subscribe(ctx context.Context) (<-chan MappingUpdate, error) {
	f.mu.Lock()
	f.subscribeCalls++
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
