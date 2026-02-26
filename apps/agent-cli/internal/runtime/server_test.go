package runtime

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/enroll"
)

type fakeSession struct {
	mu         sync.Mutex
	heartbeats int
	closed     bool
}

func (s *fakeSession) Heartbeat(_ context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.heartbeats++
	return nil
}

func (s *fakeSession) Close(_ context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

type fakeRegistry struct {
	session *fakeSession
}

func (r *fakeRegistry) RegisterServerSession(_ context.Context, _ enroll.NodeIdentity) (ServerSession, error) {
	return r.session, nil
}

type fakeSource struct {
	one  bool
	done chan struct{}
}

func (s *fakeSource) AcceptStream(ctx context.Context) (ServerStream, error) {
	if !s.one {
		s.one = true
		return ServerStream{ID: "stream-1"}, nil
	}
	<-ctx.Done()
	close(s.done)
	return ServerStream{}, context.Canceled
}

type fakeHandler struct {
	mu      sync.Mutex
	streams []ServerStream
}

func (h *fakeHandler) HandleServerStream(_ context.Context, stream ServerStream) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.streams = append(h.streams, stream)
	return nil
}

func TestServerRuntimeRegistersSessionAndHandlesStreams(t *testing.T) {
	session := &fakeSession{}
	source := &fakeSource{done: make(chan struct{})}
	handler := &fakeHandler{}

	runtime := &ServerRuntime{
		Registry:          &fakeRegistry{session: session},
		Source:            source,
		Handler:           handler,
		HeartbeatInterval: 5 * time.Millisecond,
	}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- runtime.Run(ctx, enroll.NodeIdentity{NodeID: "node-1", OrgID: "org-1", NetworkID: "net-1"})
	}()

	time.Sleep(25 * time.Millisecond)
	cancel()
	<-source.done

	if err := <-errCh; err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	handler.mu.Lock()
	streamCount := len(handler.streams)
	handler.mu.Unlock()
	if streamCount == 0 {
		t.Fatalf("expected at least one handled stream")
	}

	session.mu.Lock()
	defer session.mu.Unlock()
	if session.heartbeats == 0 {
		t.Fatalf("expected heartbeat to be called")
	}
	if !session.closed {
		t.Fatalf("expected session close on shutdown")
	}
}
