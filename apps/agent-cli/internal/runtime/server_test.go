package runtime

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/un/portal/apps/agent-cli/internal/enroll"
	controlbackend "github.com/un/portal/packages/control-backend"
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

type blockingHandler struct {
	started chan struct{}
	release chan struct{}
	mu      sync.Mutex
	count   int
}

func (h *blockingHandler) HandleServerStream(_ context.Context, _ ServerStream) error {
	h.mu.Lock()
	h.count++
	h.mu.Unlock()
	select {
	case h.started <- struct{}{}:
	default:
	}
	<-h.release
	return nil
}

type controlledSource struct {
	mu     sync.Mutex
	count  int
	second chan struct{}
}

func (s *controlledSource) AcceptStream(ctx context.Context) (ServerStream, error) {
	s.mu.Lock()
	s.count++
	count := s.count
	s.mu.Unlock()

	if count == 1 {
		return ServerStream{ID: "stream-1"}, nil
	}

	if s.second != nil {
		close(s.second)
		s.second = nil
	}
	<-ctx.Done()
	return ServerStream{}, context.Canceled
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

func TestServerRuntimeDrainRejectsNewAndWaitsForInFlight(t *testing.T) {
	session := &fakeSession{}
	source := &controlledSource{second: make(chan struct{})}
	handler := &blockingHandler{started: make(chan struct{}, 1), release: make(chan struct{})}
	drain := make(chan struct{})

	runtime := &ServerRuntime{
		Registry:          &fakeRegistry{session: session},
		Source:            source,
		Handler:           handler,
		HeartbeatInterval: 20 * time.Millisecond,
		DrainSignals:      drain,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		errCh <- runtime.Run(ctx, enroll.NodeIdentity{NodeID: "node-1", OrgID: "org-1", NetworkID: "net-1"})
	}()

	select {
	case <-handler.started:
	case <-time.After(20 * time.Millisecond):
		t.Fatalf("expected first stream handler start")
	}

	close(drain)

	select {
	case err := <-errCh:
		t.Fatalf("runtime exited before in-flight stream finished: %v", err)
	case <-time.After(10 * time.Millisecond):
	}

	close(handler.release)

	if err := <-errCh; err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	select {
	case <-source.second:
		t.Fatalf("expected no second stream acceptance while draining")
	default:
	}
}

func TestServerRuntimeRevocationEventDrainsAndWaitsForInflight(t *testing.T) {
	session := &fakeSession{}
	source := &controlledSource{second: make(chan struct{})}
	handler := &blockingHandler{started: make(chan struct{}, 1), release: make(chan struct{})}
	revocations := make(chan controlbackend.Event, 1)

	runtime := &ServerRuntime{
		Registry:          &fakeRegistry{session: session},
		Source:            source,
		Handler:           handler,
		HeartbeatInterval: 20 * time.Millisecond,
		RevocationEvents:  revocations,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		errCh <- runtime.Run(ctx, enroll.NodeIdentity{NodeID: "node-1", OrgID: "org-1", NetworkID: "net-1"})
	}()

	select {
	case <-handler.started:
	case <-time.After(20 * time.Millisecond):
		t.Fatalf("expected first stream handler start")
	}

	revocations <- controlbackend.Event{Topic: "token.revoke", Version: "7"}

	select {
	case err := <-errCh:
		t.Fatalf("runtime exited before in-flight stream finished: %v", err)
	case <-time.After(10 * time.Millisecond):
	}

	close(handler.release)

	if err := <-errCh; err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	select {
	case <-source.second:
		t.Fatalf("expected no second stream acceptance while revocation drain active")
	default:
	}
}

func TestServerRuntimeContextCancelDrainsInflightStreams(t *testing.T) {
	session := &fakeSession{}
	source := &controlledSource{second: make(chan struct{})}
	handler := &blockingHandler{started: make(chan struct{}, 1), release: make(chan struct{})}

	runtime := &ServerRuntime{
		Registry:          &fakeRegistry{session: session},
		Source:            source,
		Handler:           handler,
		HeartbeatInterval: 20 * time.Millisecond,
	}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- runtime.Run(ctx, enroll.NodeIdentity{NodeID: "node-1", OrgID: "org-1", NetworkID: "net-1"})
	}()

	select {
	case <-handler.started:
	case <-time.After(20 * time.Millisecond):
		t.Fatalf("expected first stream handler start")
	}

	cancel()

	select {
	case err := <-errCh:
		t.Fatalf("runtime exited before in-flight stream completed: %v", err)
	case <-time.After(10 * time.Millisecond):
	}

	close(handler.release)

	if err := <-errCh; err != nil {
		t.Fatalf("run returned error: %v", err)
	}
}
