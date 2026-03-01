package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/un/portal/apps/agent-cli/internal/credentials"
	"github.com/un/portal/apps/agent-cli/internal/enroll"
	controlbackend "github.com/un/portal/packages/control-backend"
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
	Discovery         *ServerPortDiscovery
	LeaseScheduler    *LeaseRenewScheduler
	HeartbeatInterval time.Duration
	DrainSignals      <-chan struct{}
	RevocationEvents  <-chan controlbackend.Event
	Drainer           *DrainController
	Auditor           RevocationAuditor
	HealthStore       credentials.Store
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
	r.writeHealth(ctx, func(model *RuntimeHealthModel) {
		model.ConnectionState = string(controlbackend.StateConnecting)
		model.Backend = ComponentHealth{Ready: true, Degraded: false, Message: "preflight passed"}
		model.Subscription = ComponentHealth{Ready: true, Degraded: false, Message: "server loop ready"}
	})

	session, err := r.Registry.RegisterServerSession(ctx, identity)
	if err != nil {
		return fmt.Errorf("register server session: %w", err)
	}
	r.writeHealth(ctx, func(model *RuntimeHealthModel) {
		model.ConnectionState = string(controlbackend.StateActive)
		model.Streams = RuntimeStreamsHealth{Active: 0, Draining: 0}
	})
	defer func() {
		_ = session.Close(context.Background())
		r.writeHealth(context.Background(), func(model *RuntimeHealthModel) {
			model.ConnectionState = string(controlbackend.StateDisconnected)
			model.Streams = RuntimeStreamsHealth{Active: 0, Draining: 0}
		})
	}()

	heartbeatErr := make(chan error, 1)
	go r.runHeartbeat(ctx, session, heartbeatErr)

	discoveryErr := make(chan error, 1)
	if r.Discovery != nil {
		go r.runDiscoveryLoop(ctx, discoveryErr)
	}

	leaseErr := make(chan error, 1)
	if r.LeaseScheduler != nil {
		previous := r.LeaseScheduler.OnResult
		r.LeaseScheduler.OnResult = func(result LeaseRenewResult) {
			if previous != nil {
				previous(result)
			}
			r.recordLeaseResult(result)
		}
		go func() {
			leaseErr <- r.LeaseScheduler.Run(ctx)
		}()
	}

	var wg sync.WaitGroup
	defer wg.Wait()

	type acceptResult struct {
		stream ServerStream
		err    error
	}

	for {
		acceptCtx, cancelAccept := context.WithCancel(ctx)
		acceptCh := make(chan acceptResult, 1)
		go func() {
			stream, err := r.Source.AcceptStream(acceptCtx)
			acceptCh <- acceptResult{stream: stream, err: err}
		}()

		select {
		case <-ctx.Done():
			cancelAccept()
			return r.finalizeShutdown("context.cancel")
		case <-r.DrainSignals:
			cancelAccept()
			if r.Auditor != nil {
				r.Auditor.RecordRevocation(RevocationAuditEvent{
					SchemaVersion: "audit.event.v1",
					Component:     "runtime",
					Topic:         "drain.signal",
					Action:        "start_drain",
					Outcome:       "allow",
					Reason:        normalizeRuntimeAuditReason("drain.signal"),
					At:            time.Now().UTC(),
				})
			}
			return r.finalizeShutdown("drain.signal")
		case event, ok := <-r.RevocationEvents:
			cancelAccept()
			if !ok {
				r.RevocationEvents = nil
				continue
			}
			if !shouldDrainForTopic(event.Topic) {
				continue
			}
			if r.Auditor != nil {
				r.Auditor.RecordRevocation(RevocationAuditEvent{
					SchemaVersion: "audit.event.v1",
					Component:     "runtime",
					Topic:         strings.ToLower(strings.TrimSpace(event.Topic)),
					Action:        "start_drain",
					Outcome:       "allow",
					Reason:        normalizeRuntimeAuditReason(event.Topic),
					Version:       strings.TrimSpace(event.Version),
					At:            time.Now().UTC(),
				})
			}
			return r.finalizeShutdown(event.Topic)
		case err := <-heartbeatErr:
			cancelAccept()
			if err != nil {
				return err
			}
		case err := <-discoveryErr:
			cancelAccept()
			if err == nil {
				continue
			}
			r.writeHealth(ctx, func(model *RuntimeHealthModel) {
				model.Binds = RuntimeBindHealth{ComponentHealth: ComponentHealth{Ready: false, Degraded: true, Message: err.Error()}, ConflictCount: model.Binds.ConflictCount}
			})
			continue
		case err := <-leaseErr:
			cancelAccept()
			if err == nil {
				continue
			}
			r.writeHealth(ctx, func(model *RuntimeHealthModel) {
				model.Lease = RuntimeLeaseHealth{ComponentHealth: ComponentHealth{Ready: false, Degraded: true, Message: err.Error()}, RenewSuccessTotal: model.Lease.RenewSuccessTotal, RenewFailureTotal: model.Lease.RenewFailureTotal, LastRenewAt: model.Lease.LastRenewAt}
			})
			continue
		case result := <-acceptCh:
			cancelAccept()
			if result.err != nil {
				if errors.Is(result.err, context.Canceled) {
					if ctx.Err() != nil {
						return nil
					}
					continue
				}
				return fmt.Errorf("accept stream: %w", result.err)
			}
			if err := r.Drainer.BeginStream(); err != nil {
				continue
			}
			r.writeHealth(ctx, func(model *RuntimeHealthModel) {
				model.Streams = RuntimeStreamsHealth{Active: 1, Draining: 0}
			})

			wg.Add(1)
			go func(stream ServerStream) {
				defer wg.Done()
				defer r.Drainer.EndStream()
				defer r.writeHealth(context.Background(), func(model *RuntimeHealthModel) {
					model.Streams = RuntimeStreamsHealth{Active: 0, Draining: 0}
				})
				_ = r.Handler.HandleServerStream(ctx, stream)
			}(result.stream)
		}
	}
}

func (r *ServerRuntime) writeHealth(ctx context.Context, mutate func(*RuntimeHealthModel)) {
	if r == nil || r.HealthStore == nil {
		return
	}

	model, ok, err := LoadRuntimeHealth(ctx, r.HealthStore)
	if err != nil || !ok {
		model = DefaultRuntimeHealth("server")
	}
	model.Mode = "server"
	if mutate != nil {
		mutate(&model)
	}
	_ = SaveRuntimeHealth(ctx, r.HealthStore, model)
}

func (r *ServerRuntime) recordLeaseResult(result LeaseRenewResult) {
	if result.Err != nil {
		r.writeHealth(context.Background(), func(model *RuntimeHealthModel) {
			model.Lease = RuntimeLeaseHealth{ComponentHealth: ComponentHealth{Ready: false, Degraded: true, Message: result.Err.Error()}, RenewSuccessTotal: model.Lease.RenewSuccessTotal, RenewFailureTotal: model.Lease.RenewFailureTotal + 1, LastRenewAt: model.Lease.LastRenewAt}
		})
		return
	}

	r.writeHealth(context.Background(), func(model *RuntimeHealthModel) {
		model.Lease = RuntimeLeaseHealth{ComponentHealth: ComponentHealth{Ready: true, Degraded: false, Message: "lease renew healthy"}, RenewSuccessTotal: model.Lease.RenewSuccessTotal + 1, RenewFailureTotal: model.Lease.RenewFailureTotal, LastRenewAt: time.Now().UTC()}
	})
}

func (r *ServerRuntime) finalizeShutdown(reason string) error {
	if r.Drainer != nil {
		r.Drainer.StartDrain()
		r.writeHealth(context.Background(), func(model *RuntimeHealthModel) {
			model.ConnectionState = string(controlbackend.StateDraining)
			model.Streams = RuntimeStreamsHealth{Active: 0, Draining: 1}
			model.DrainReason = reason
		})

		waitCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := r.Drainer.Wait(waitCtx); err != nil {
			return err
		}
	}

	r.writeHealth(context.Background(), func(model *RuntimeHealthModel) {
		model.ConnectionState = string(controlbackend.StateDisconnected)
		model.Streams = RuntimeStreamsHealth{Active: 0, Draining: 0}
	})
	return nil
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

func (r *ServerRuntime) runDiscoveryLoop(ctx context.Context, out chan<- error) {
	if r == nil || r.Discovery == nil {
		return
	}

	for {
		err := r.Discovery.Run(ctx)
		if err == nil {
			return
		}

		select {
		case out <- err:
		default:
		}

		timer := time.NewTimer(250 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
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
