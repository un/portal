package runtime

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/un/portal/apps/agent-cli/internal/auth"
	"github.com/un/portal/apps/agent-cli/internal/credentials"
	controlbackend "github.com/un/portal/packages/control-backend"
)

type Mapping struct {
	ID        string
	LocalPort uint16
}

type ClientControlPlane interface {
	ListMappings(ctx context.Context) ([]Mapping, error)
	Subscribe(ctx context.Context, cursor string) (<-chan MappingUpdate, error)
}

type ClientBindManager interface {
	ApplyMappings(ctx context.Context, mappings []Mapping) error
}

type ClientRunner interface {
	Run(ctx context.Context, session auth.Session) error
}

type ClientRuntime struct {
	ControlPlane ClientControlPlane
	BindManager  ClientBindManager
	SyncInterval time.Duration
	Applier      *MappingSyncApplier
	Connector    *OnDemandConnector
	Reconnector  *Reconnector
	CursorStore  SubscriptionCursorStore
	Drainer      *DrainController
	Auditor      RevocationAuditor
	HealthStore  credentials.Store
}

func (r *ClientRuntime) Run(ctx context.Context, session auth.Session) error {
	if session.Identity.Subject == "" || session.AccessToken == "" {
		return fmt.Errorf("valid session is required")
	}
	if r.ControlPlane == nil || r.BindManager == nil {
		return fmt.Errorf("client runtime dependencies are required")
	}
	if r.SyncInterval <= 0 {
		r.SyncInterval = 10 * time.Second
	}
	if r.Applier == nil {
		r.Applier = NewMappingSyncApplier()
	}
	if r.Reconnector == nil {
		r.Reconnector = NewReconnector(BackoffConfig{})
	}
	if r.CursorStore == nil {
		r.CursorStore = NewCredentialCursorStore(nil)
	}
	if r.Drainer == nil {
		r.Drainer = NewDrainController()
	}
	r.writeHealth(ctx, "client", func(model *RuntimeHealthModel) {
		model.ConnectionState = string(controlbackend.StateConnecting)
		model.Subscription = ComponentHealth{Ready: false, Degraded: true, Message: "connecting"}
		model.Backend = ComponentHealth{Ready: true, Degraded: false, Message: "preflight passed"}
		model.Streams = RuntimeStreamsHealth{Active: 0, Draining: 0}
	})
	if closer, ok := r.BindManager.(interface{ Close() error }); ok {
		defer func() {
			_ = closer.Close()
		}()
	}

	cursor, cursorErr := r.CursorStore.Load(ctx)
	if cursorErr != nil && !errors.Is(cursorErr, ErrInvalidSubscriptionCursor) {
		return cursorErr
	}
	if errors.Is(cursorErr, ErrInvalidSubscriptionCursor) {
		cursor = ""
	}

	events, err := r.subscribeWithReconnect(ctx, cursor)
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}

	ticker := time.NewTicker(r.SyncInterval)
	defer ticker.Stop()

	if err := r.syncSnapshot(ctx); err != nil && !errors.Is(err, context.Canceled) {
		// keep loop alive
	}
	r.writeHealth(ctx, "client", func(model *RuntimeHealthModel) {
		model.ConnectionState = string(controlbackend.StateActive)
		model.Subscription = ComponentHealth{Ready: true, Degraded: false, Message: "connected"}
	})

	for {
		select {
		case <-ctx.Done():
			return r.shutdown(cursor, "context.cancel")
		case <-ticker.C:
			if err := r.syncSnapshot(ctx); err != nil && !errors.Is(err, context.Canceled) {
				// keep loop alive to remain resilient against transient control errors
			}
		case update, ok := <-events:
			if !ok {
				var subscribeErr error
				events, subscribeErr = r.subscribeWithReconnect(ctx, cursor)
				if subscribeErr != nil {
					if errors.Is(subscribeErr, context.Canceled) {
						return nil
					}
					return subscribeErr
				}
				continue
			}

			if update.Revision > 0 {
				nextCursor := strconv.FormatUint(update.Revision, 10)
				if nextCursor != cursor {
					if saveErr := r.CursorStore.Save(ctx, nextCursor); saveErr == nil {
						cursor = nextCursor
						r.writeHealth(ctx, "client", func(model *RuntimeHealthModel) {
							model.LastCursor = nextCursor
						})
					}
				}
			}
			if update.Drain {
				r.writeHealth(ctx, "client", func(model *RuntimeHealthModel) {
					model.Subscription = ComponentHealth{Ready: false, Degraded: true, Message: "revocation drain"}
				})
				if r.Auditor != nil {
					r.Auditor.RecordRevocation(RevocationAuditEvent{
						SchemaVersion: "audit.event.v1",
						Component:     "runtime",
						Topic:         strings.ToLower(strings.TrimSpace(update.Topic)),
						Action:        "start_drain",
						Outcome:       "allow",
						Reason:        normalizeRuntimeAuditReason(update.Topic),
						Version:       strconv.FormatUint(update.Revision, 10),
						At:            time.Now().UTC(),
					})
				}
				return r.shutdown(cursor, update.Topic)
			}
			snapshot, changed := r.Applier.ApplyUpdate(update)
			if !changed {
				continue
			}
			if err := r.BindManager.ApplyMappings(ctx, snapshot); err != nil && !errors.Is(err, context.Canceled) {
				// keep loop alive
				r.writeHealth(ctx, "client", func(model *RuntimeHealthModel) {
					model.Binds = RuntimeBindHealth{ComponentHealth: ComponentHealth{Ready: false, Degraded: true, Message: err.Error()}, ConflictCount: model.Binds.ConflictCount}
				})
			} else {
				r.writeHealth(ctx, "client", func(model *RuntimeHealthModel) {
					conflicts := 0
					if reporter, ok := r.BindManager.(interface{ LastConflicts() []PortConflict }); ok {
						conflicts = len(reporter.LastConflicts())
					}
					model.Binds = RuntimeBindHealth{ComponentHealth: ComponentHealth{Ready: true, Degraded: conflicts > 0, Message: "bindings applied"}, ConflictCount: conflicts}
				})
			}
		}
	}
}

func (r *ClientRuntime) shutdown(cursor string, reason string) error {
	if r.Drainer != nil {
		r.Drainer.StartDrain()
		r.writeHealth(context.Background(), "client", func(model *RuntimeHealthModel) {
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

	if r.CursorStore != nil {
		_ = r.CursorStore.Save(context.Background(), cursor)
	}

	r.writeHealth(context.Background(), "client", func(model *RuntimeHealthModel) {
		model.ConnectionState = string(controlbackend.StateDisconnected)
		model.Subscription = ComponentHealth{Ready: false, Degraded: false, Message: "stopped"}
		model.Streams = RuntimeStreamsHealth{Active: 0, Draining: 0}
	})

	return nil
}

func (r *ClientRuntime) subscribeWithReconnect(ctx context.Context, cursor string) (<-chan MappingUpdate, error) {
	var events <-chan MappingUpdate
	err := r.Reconnector.Run(ctx, func(opCtx context.Context) error {
		ch, err := r.ControlPlane.Subscribe(opCtx, cursor)
		if err != nil {
			return fmt.Errorf("subscribe mappings: %w", err)
		}
		events = ch
		return nil
	})
	if err != nil {
		return nil, err
	}
	return events, nil
}

func (r *ClientRuntime) OnLocalConnection(ctx context.Context, mapping Mapping) error {
	if r.Drainer != nil {
		if err := r.Drainer.BeginStream(); err != nil {
			return err
		}
		defer r.Drainer.EndStream()
	}
	if r.Connector == nil {
		return nil
	}
	return r.Connector.Connect(ctx, mapping)
}

func (r *ClientRuntime) syncSnapshot(ctx context.Context) error {
	mappings, err := r.ControlPlane.ListMappings(ctx)
	if err != nil {
		return fmt.Errorf("list mappings: %w", err)
	}
	mappings = r.Applier.ReplaceSnapshot(mappings)
	if err := r.BindManager.ApplyMappings(ctx, mappings); err != nil {
		return fmt.Errorf("apply mappings: %w", err)
	}
	return nil
}

func (r *ClientRuntime) writeHealth(ctx context.Context, mode string, mutate func(*RuntimeHealthModel)) {
	if r == nil || r.HealthStore == nil {
		return
	}

	model, ok, err := LoadRuntimeHealth(ctx, r.HealthStore)
	if err != nil || !ok {
		model = DefaultRuntimeHealth(mode)
	}
	model.Mode = mode
	if mutate != nil {
		mutate(&model)
	}
	_ = SaveRuntimeHealth(ctx, r.HealthStore, model)
}

type StaticControlPlane struct {
	Mappings []Mapping
}

func (p *StaticControlPlane) ListMappings(_ context.Context) ([]Mapping, error) {
	return append([]Mapping{}, p.Mappings...), nil
}

func (p *StaticControlPlane) Subscribe(ctx context.Context, _ string) (<-chan MappingUpdate, error) {
	ch := make(chan MappingUpdate)
	go func() {
		<-ctx.Done()
		close(ch)
	}()
	return ch, nil
}

type NoopBindManager struct{}

func (m *NoopBindManager) ApplyMappings(_ context.Context, _ []Mapping) error {
	return nil
}
