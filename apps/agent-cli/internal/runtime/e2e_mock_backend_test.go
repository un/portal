package runtime

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/auth"
	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
	mockbackend "github.com/remcode/l4-tunnel/packages/control-backend/mock"
)

type mockStorageControlPlane struct {
	storage *mockbackend.Storage
	scope   controlbackend.SubscriptionScope

	mu       sync.Mutex
	revision uint64
	last     map[string]Mapping
}

func newMockStorageControlPlane(storage *mockbackend.Storage, scope controlbackend.SubscriptionScope) *mockStorageControlPlane {
	return &mockStorageControlPlane{storage: storage, scope: scope, last: map[string]Mapping{}}
}

func (p *mockStorageControlPlane) ListMappings(ctx context.Context) ([]Mapping, error) {
	active, err := p.storage.ListActivePorts(ctx, p.scope)
	if err != nil {
		return nil, err
	}
	return activePortsToMappings(active), nil
}

func (p *mockStorageControlPlane) Subscribe(ctx context.Context) (<-chan MappingUpdate, error) {
	events, err := p.storage.Subscribe(ctx, p.scope)
	if err != nil {
		return nil, err
	}

	updates := make(chan MappingUpdate, 32)
	go func() {
		defer close(updates)
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-events:
				if !ok {
					return
				}
				if !strings.HasPrefix(event.Topic, "active-port.") {
					continue
				}
				next, err := p.ListMappings(ctx)
				if err != nil {
					continue
				}
				for _, update := range p.toUpdates(next) {
					select {
					case updates <- update:
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}()

	return updates, nil
}

func (p *mockStorageControlPlane) toUpdates(next []Mapping) []MappingUpdate {
	p.mu.Lock()
	defer p.mu.Unlock()

	nextMap := map[string]Mapping{}
	for _, mapping := range next {
		nextMap[mapping.ID] = mapping
	}

	ids := make([]string, 0, len(nextMap)+len(p.last))
	seen := map[string]struct{}{}
	for id := range nextMap {
		ids = append(ids, id)
		seen[id] = struct{}{}
	}
	for id := range p.last {
		if _, ok := seen[id]; ok {
			continue
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)

	updates := make([]MappingUpdate, 0, len(ids))
	for _, id := range ids {
		nextMapping, nextOK := nextMap[id]
		prevMapping, prevOK := p.last[id]
		if nextOK && prevOK && nextMapping.LocalPort == prevMapping.LocalPort {
			continue
		}
		p.revision++
		if !nextOK {
			updates = append(updates, MappingUpdate{ID: id, Deleted: true, Revision: p.revision})
			continue
		}
		updates = append(updates, MappingUpdate{ID: id, LocalPort: nextMapping.LocalPort, Revision: p.revision})
	}

	p.last = nextMap
	return updates
}

func activePortsToMappings(active []controlbackend.ActivePort) []Mapping {
	mappings := make([]Mapping, 0, len(active))
	for _, port := range active {
		canonical, err := controlbackend.CanonicalRouteKey(port.Key)
		if err != nil {
			continue
		}
		mappings = append(mappings, Mapping{ID: fmt.Sprintf("%s::%s", canonical, port.Advertiser), LocalPort: port.Key.RemotePort})
	}
	sort.Slice(mappings, func(i, j int) bool { return mappings[i].ID < mappings[j].ID })
	return mappings
}

func TestAgentE2EStaticLocalPortWithMockBackend(t *testing.T) {
	port := reserveTCPPort(t)
	storage, err := mockbackend.NewStorageFromFixture(mockbackend.Fixture{
		Active: []mockbackend.ActivePortFixture{{Port: controlbackend.ActivePort{Key: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: port}, Advertiser: "node_01", LeaseID: "lease_01"}}},
	})
	if err != nil {
		t.Fatalf("seed mock storage: %v", err)
	}

	controlPlane := newMockStorageControlPlane(storage, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	binds := NewLocalBindManager()
	runtime := &ClientRuntime{ControlPlane: controlPlane, BindManager: binds, SyncInterval: 20 * time.Millisecond}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		errCh <- runtime.Run(ctx, auth.Session{AccessToken: "token", Identity: controlbackend.Identity{Subject: "subject_01", OrgID: "org_01"}})
	}()

	waitForDialSuccess(t, port, 2*time.Second)

	cancel()
	if err := <-errCh; err != nil {
		t.Fatalf("client runtime returned error: %v", err)
	}
}

func TestAgentE2EDynamicPortUpdatesWithMockBackend(t *testing.T) {
	portA := reserveTCPPort(t)
	portB := reserveTCPPort(t)

	storage, err := mockbackend.NewStorageFromFixture(mockbackend.Fixture{
		Active: []mockbackend.ActivePortFixture{{Port: controlbackend.ActivePort{Key: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: portA}, Advertiser: "node_01", LeaseID: "lease_01"}}},
	})
	if err != nil {
		t.Fatalf("seed mock storage: %v", err)
	}

	controlPlane := newMockStorageControlPlane(storage, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	binds := NewLocalBindManager()
	runtime := &ClientRuntime{ControlPlane: controlPlane, BindManager: binds, SyncInterval: 250 * time.Millisecond}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		errCh <- runtime.Run(ctx, auth.Session{AccessToken: "token", Identity: controlbackend.Identity{Subject: "subject_01", OrgID: "org_01"}})
	}()

	waitForDialSuccess(t, portA, 2*time.Second)

	if err := storage.UpsertActivePort(context.Background(), controlbackend.ActivePort{Key: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: portB}, Advertiser: "node_01", LeaseID: "lease_02"}); err != nil {
		t.Fatalf("upsert dynamic active port: %v", err)
	}
	if err := storage.DeleteActivePort(context.Background(), controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: portA}, "node_01"); err != nil {
		t.Fatalf("delete old active port: %v", err)
	}

	waitForDialSuccess(t, portB, 2*time.Second)
	waitForDialFailure(t, portA, 2*time.Second)

	cancel()
	if err := <-errCh; err != nil {
		t.Fatalf("client runtime returned error: %v", err)
	}
}

func reserveTCPPort(t *testing.T) uint16 {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve port listen: %v", err)
	}
	defer listener.Close()

	addr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("unexpected listener addr type: %T", listener.Addr())
	}
	return uint16(addr.Port)
}

func waitForDialSuccess(t *testing.T, port uint16, timeout time.Duration) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 50*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for localhost port %d to accept connections", port)
}

func waitForDialFailure(t *testing.T, port uint16, timeout time.Duration) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 50*time.Millisecond)
		if err != nil {
			return
		}
		_ = conn.Close()
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for localhost port %d to close", port)
}
