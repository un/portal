package cli

import (
	"net"
	"testing"
	"time"
)

func TestShouldRetryBindFailureWhenPortOccupied(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() {
		_ = listener.Close()
	}()

	port := listener.Addr().(*net.TCPAddr).Port
	if !shouldRetryBindFailure(1, "", 40*time.Millisecond, 2*time.Second, port) {
		t.Fatal("expected occupied port to trigger bind-failure retry")
	}
}

func TestShouldRetryBindFailureRespectsStartupWindow(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() {
		_ = listener.Close()
	}()

	port := listener.Addr().(*net.TCPAddr).Port
	if shouldRetryBindFailure(1, "", 5*time.Second, 100*time.Millisecond, port) {
		t.Fatal("expected runtime beyond startup window to disable retry")
	}
}

func TestShouldRetryBindFailureRequiresSignal(t *testing.T) {
	if shouldRetryBindFailure(0, "listen tcp :3000: bind: address already in use", 10*time.Millisecond, time.Second, 3000) {
		t.Fatal("expected exit code zero to disable retry")
	}
	if shouldRetryBindFailure(1, "random failure", 10*time.Millisecond, time.Second, 0) {
		t.Fatal("expected non-bind failure to avoid retry")
	}
}
