package runtime

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/enroll"
)

type ServerStream struct {
	ID string
}

type ServerStreamSource interface {
	AcceptStream(ctx context.Context) (ServerStream, error)
}

type ServerStreamHandler interface {
	HandleServerStream(ctx context.Context, stream ServerStream) error
}

type ServerSession interface {
	Heartbeat(ctx context.Context) error
	Close(ctx context.Context) error
}

type ServerSessionRegistry interface {
	RegisterServerSession(ctx context.Context, identity enroll.NodeIdentity) (ServerSession, error)
}

type ServerRunner interface {
	Run(ctx context.Context, identity enroll.NodeIdentity) error
}

type ServerRuntime struct {
	Registry          ServerSessionRegistry
	Source            ServerStreamSource
	Handler           ServerStreamHandler
	HeartbeatInterval time.Duration
	DrainSignals      <-chan struct{}
	Drainer           *DrainController
}

func (r *ServerRuntime) Run(ctx context.Context, identity enroll.NodeIdentity) error {
	if identity.NodeID == "" {
		return fmt.Errorf("node identity is required")
	}
	if r.Registry == nil || r.Source == nil || r.Handler == nil {
		return fmt.Errorf("server runtime dependencies are required")
	}
	if r.HeartbeatInterval <= 0 {
		r.HeartbeatInterval = 10 * time.Second
	}
	if r.Drainer == nil {
		r.Drainer = NewDrainController()
	}

	session, err := r.Registry.RegisterServerSession(ctx, identity)
	if err != nil {
		return fmt.Errorf("register server session: %w", err)
	}
	defer func() {
		_ = session.Close(context.Background())
	}()

	heartbeatErr := make(chan error, 1)
	go r.runHeartbeat(ctx, session, heartbeatErr)

	var wg sync.WaitGroup
	defer wg.Wait()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-r.DrainSignals:
			r.Drainer.StartDrain()
			if err := r.Drainer.Wait(ctx); err != nil && !errors.Is(err, context.Canceled) {
				return err
			}
			return nil
		case err := <-heartbeatErr:
			if err != nil {
				return err
			}
		default:
		}

		stream, err := r.Source.AcceptStream(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			return fmt.Errorf("accept stream: %w", err)
		}
		if err := r.Drainer.BeginStream(); err != nil {
			continue
		}

		wg.Add(1)
		go func(stream ServerStream) {
			defer wg.Done()
			defer r.Drainer.EndStream()
			_ = r.Handler.HandleServerStream(ctx, stream)
		}(stream)
	}
}

func (r *ServerRuntime) runHeartbeat(ctx context.Context, session ServerSession, out chan<- error) {
	ticker := time.NewTicker(r.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			out <- nil
			return
		case <-ticker.C:
			if err := session.Heartbeat(ctx); err != nil {
				out <- fmt.Errorf("heartbeat failed: %w", err)
				return
			}
		}
	}
}

type MemoryServerSessionRegistry struct {
	mu         sync.Mutex
	registered []enroll.NodeIdentity
}

func NewMemoryServerSessionRegistry() *MemoryServerSessionRegistry {
	return &MemoryServerSessionRegistry{}
}

func (r *MemoryServerSessionRegistry) RegisterServerSession(_ context.Context, identity enroll.NodeIdentity) (ServerSession, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.registered = append(r.registered, identity)
	return &memoryServerSession{}, nil
}

type memoryServerSession struct{}

func (s *memoryServerSession) Heartbeat(_ context.Context) error {
	return nil
}

func (s *memoryServerSession) Close(_ context.Context) error {
	return nil
}

type BlockingStreamSource struct{}

func (s *BlockingStreamSource) AcceptStream(ctx context.Context) (ServerStream, error) {
	<-ctx.Done()
	return ServerStream{}, context.Canceled
}

type DiscardStreamHandler struct{}

func (h *DiscardStreamHandler) HandleServerStream(_ context.Context, _ ServerStream) error {
	return nil
}
