package runtime

import (
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"
)

type trackingConn struct {
	net.Conn
	mu              sync.Mutex
	closeReadCalls  int
	closeWriteCalls int
}

func (c *trackingConn) CloseRead() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closeReadCalls++
	return nil
}

func (c *trackingConn) CloseWrite() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closeWriteCalls++
	return nil
}

func TestBridgeStreamsTransfersBothDirections(t *testing.T) {
	localApp, localBridgeRaw := net.Pipe()
	remoteApp, remoteBridgeRaw := net.Pipe()
	left := &trackingConn{Conn: localBridgeRaw}
	right := &trackingConn{Conn: remoteBridgeRaw}
	defer localApp.Close()
	defer remoteApp.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- BridgeStreams(ctx, left, right)
	}()
	_, _ = localApp.Write([]byte("hello"))
	_, _ = remoteApp.Write([]byte("world"))

	buf := make([]byte, 5)
	if _, err := io.ReadFull(remoteApp, buf); err != nil {
		t.Fatalf("read from remote app failed: %v", err)
	}
	if string(buf) != "hello" {
		t.Fatalf("unexpected payload on remote side: %q", string(buf))
	}

	if _, err := io.ReadFull(localApp, buf); err != nil {
		t.Fatalf("read from local app failed: %v", err)
	}
	if string(buf) != "world" {
		t.Fatalf("unexpected payload on local side: %q", string(buf))
	}

	_ = localApp.Close()
	_ = remoteApp.Close()

	err := <-errCh
	if err != nil {
		t.Fatalf("bridge returned error: %v", err)
	}

	left.mu.Lock()
	right.mu.Lock()
	if left.closeReadCalls == 0 && left.closeWriteCalls == 0 {
		t.Fatalf("expected half-close calls on left")
	}
	if right.closeReadCalls == 0 && right.closeWriteCalls == 0 {
		t.Fatalf("expected half-close calls on right")
	}
	right.mu.Unlock()
	left.mu.Unlock()
}

type errEndpoint struct{}

func (e *errEndpoint) Read(_ []byte) (int, error)  { return 0, io.ErrUnexpectedEOF }
func (e *errEndpoint) Write(_ []byte) (int, error) { return 0, nil }
func (e *errEndpoint) Close() error                { return nil }

type sinkEndpoint struct{}

func (s *sinkEndpoint) Read(_ []byte) (int, error)  { return 0, io.EOF }
func (s *sinkEndpoint) Write(p []byte) (int, error) { return len(p), nil }
func (s *sinkEndpoint) Close() error                { return nil }

func TestBridgeStreamsPropagatesCopyErrors(t *testing.T) {
	err := BridgeStreams(context.Background(), &errEndpoint{}, &sinkEndpoint{})
	if err == nil {
		t.Fatalf("expected copy error")
	}
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("expected io.ErrUnexpectedEOF, got %v", err)
	}
}
