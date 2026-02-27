package runtime

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

type fakeAddr struct{}

func (a fakeAddr) Network() string { return "tcp" }
func (a fakeAddr) String() string  { return "127.0.0.1:0" }

type fakeListener struct {
	addr   net.Addr
	closed bool
}

func (l *fakeListener) Accept() (net.Conn, error) { return nil, nil }
func (l *fakeListener) Close() error {
	l.closed = true
	return nil
}
func (l *fakeListener) Addr() net.Addr { return l.addr }

func TestLocalBindManagerDefaultsToLoopback(t *testing.T) {
	manager := NewLocalBindManager()
	calledAddress := ""
	manager.listen = func(_ string, address string) (net.Listener, error) {
		calledAddress = address
		return &fakeListener{addr: fakeAddr{}}, nil
	}

	if err := manager.ApplyMappings(context.Background(), []Mapping{{ID: "map-1", LocalPort: 3000}}); err != nil {
		t.Fatalf("apply mappings failed: %v", err)
	}
	if calledAddress != "127.0.0.1:3000" {
		t.Fatalf("expected loopback bind, got %q", calledAddress)
	}
}

func TestLocalBindManagerBindsAndUnbinds(t *testing.T) {
	manager := NewLocalBindManager()
	listeners := map[string]*fakeListener{}
	manager.listen = func(_ string, address string) (net.Listener, error) {
		listener := &fakeListener{addr: fakeAddr{}}
		listeners[address] = listener
		return listener, nil
	}

	if err := manager.ApplyMappings(context.Background(), []Mapping{{ID: "a", LocalPort: 3001}, {ID: "b", LocalPort: 3002}}); err != nil {
		t.Fatalf("initial apply failed: %v", err)
	}

	if err := manager.ApplyMappings(context.Background(), []Mapping{{ID: "b", LocalPort: 3002}}); err != nil {
		t.Fatalf("second apply failed: %v", err)
	}

	time.Sleep(10 * time.Millisecond)
	if !listeners["127.0.0.1:3001"].closed {
		t.Fatalf("expected removed port listener to close")
	}
	if listeners["127.0.0.1:3002"].closed {
		t.Fatalf("expected kept port listener to remain open")
	}
}

func TestLocalBindManagerFailPolicyReturnsConflict(t *testing.T) {
	manager := NewLocalBindManager()
	manager.listen = func(_ string, address string) (net.Listener, error) {
		if strings.HasSuffix(address, ":3001") {
			return nil, errors.New("bind: address already in use")
		}
		return &fakeListener{addr: fakeAddr{}}, nil
	}

	err := manager.ApplyMappings(context.Background(), []Mapping{{ID: "map-a", LocalPort: 3001}})
	if !errors.Is(err, ErrLocalPortConflict) {
		t.Fatalf("expected local conflict error, got %v", err)
	}

	conflicts := manager.LastConflicts()
	if len(conflicts) != 1 {
		t.Fatalf("expected one conflict diagnostic, got %d", len(conflicts))
	}
	if conflicts[0].MappingID != "map-a" || conflicts[0].RequestedPort != 3001 || conflicts[0].Policy != PortConflictPolicyFail {
		t.Fatalf("unexpected conflict details: %+v", conflicts[0])
	}
}

func TestLocalBindManagerSkipPolicySkipsConflictingMapping(t *testing.T) {
	manager := NewLocalBindManager()
	manager.ConflictPolicy = PortConflictPolicySkip
	manager.listen = func(_ string, address string) (net.Listener, error) {
		if strings.HasSuffix(address, ":3001") {
			return nil, errors.New("bind: address already in use")
		}
		return &fakeListener{addr: fakeAddr{}}, nil
	}

	err := manager.ApplyMappings(context.Background(), []Mapping{{ID: "map-a", LocalPort: 3001}, {ID: "map-b", LocalPort: 3002}})
	if err != nil {
		t.Fatalf("expected skip policy to continue, got %v", err)
	}

	if _, ok := manager.listeners[3001]; ok {
		t.Fatalf("expected conflicting port not to be bound")
	}
	if _, ok := manager.listeners[3002]; !ok {
		t.Fatalf("expected non-conflicting port to be bound")
	}

	conflicts := manager.LastConflicts()
	if len(conflicts) != 1 || conflicts[0].Policy != PortConflictPolicySkip {
		t.Fatalf("expected one skip conflict diagnostic, got %+v", conflicts)
	}
}

func TestLocalBindManagerRemapPolicyUsesConfiguredRange(t *testing.T) {
	manager := NewLocalBindManager()
	manager.ConflictPolicy = PortConflictPolicyRemap
	manager.RemapRangeStart = 4000
	manager.RemapRangeFinish = 4002
	listenCalls := map[string]int{}
	manager.listen = func(_ string, address string) (net.Listener, error) {
		listenCalls[address]++
		switch {
		case strings.HasSuffix(address, ":3001"):
			return nil, errors.New("bind: address already in use")
		case strings.HasSuffix(address, ":4000"):
			return nil, errors.New("bind: address already in use")
		default:
			return &fakeListener{addr: fakeAddr{}}, nil
		}
	}

	err := manager.ApplyMappings(context.Background(), []Mapping{{ID: "map-a", LocalPort: 3001}})
	if err != nil {
		t.Fatalf("expected remap to recover conflict, got %v", err)
	}

	if _, ok := manager.listeners[4001]; !ok {
		t.Fatalf("expected mapping to remap onto first free configured port")
	}

	conflicts := manager.LastConflicts()
	if len(conflicts) != 1 || conflicts[0].AssignedPort != 4001 || conflicts[0].Policy != PortConflictPolicyRemap {
		t.Fatalf("unexpected remap conflict details: %+v", conflicts)
	}

	firstRemapCalls := listenCalls["127.0.0.1:4001"]
	err = manager.ApplyMappings(context.Background(), []Mapping{{ID: "map-a", LocalPort: 3001}})
	if err != nil {
		t.Fatalf("second apply failed: %v", err)
	}
	if listenCalls["127.0.0.1:4001"] != firstRemapCalls {
		t.Fatalf("expected stable remap binding without rebinding on unchanged mapping")
	}
}
