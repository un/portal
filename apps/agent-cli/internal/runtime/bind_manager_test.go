package runtime

import (
	"context"
	"net"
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
