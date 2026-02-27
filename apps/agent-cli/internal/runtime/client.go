package runtime

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/auth"
)

type Mapping struct {
	ID        string
	LocalPort uint16
}

type ClientControlPlane interface {
	ListMappings(ctx context.Context) ([]Mapping, error)
	Subscribe(ctx context.Context) (<-chan MappingUpdate, error)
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
	if closer, ok := r.BindManager.(interface{ Close() error }); ok {
		defer func() {
			_ = closer.Close()
		}()
	}

	events, err := r.subscribeWithReconnect(ctx)
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}

	ticker := time.NewTicker(r.SyncInterval)
	defer ticker.Stop()

	if err := r.syncSnapshot(ctx); err != nil && !errors.Is(err, context.Canceled) {
		// keep loop alive
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := r.syncSnapshot(ctx); err != nil && !errors.Is(err, context.Canceled) {
				// keep loop alive to remain resilient against transient control errors
			}
		case update, ok := <-events:
			if !ok {
				var subscribeErr error
				events, subscribeErr = r.subscribeWithReconnect(ctx)
				if subscribeErr != nil {
					if errors.Is(subscribeErr, context.Canceled) {
						return nil
					}
					return subscribeErr
				}
				continue
			}
			snapshot, changed := r.Applier.ApplyUpdate(update)
			if !changed {
				continue
			}
			if err := r.BindManager.ApplyMappings(ctx, snapshot); err != nil && !errors.Is(err, context.Canceled) {
				// keep loop alive
			}
		}
	}
}

func (r *ClientRuntime) subscribeWithReconnect(ctx context.Context) (<-chan MappingUpdate, error) {
	var events <-chan MappingUpdate
	err := r.Reconnector.Run(ctx, func(opCtx context.Context) error {
		ch, err := r.ControlPlane.Subscribe(opCtx)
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

type StaticControlPlane struct {
	Mappings []Mapping
}

func (p *StaticControlPlane) ListMappings(_ context.Context) ([]Mapping, error) {
	return append([]Mapping{}, p.Mappings...), nil
}

func (p *StaticControlPlane) Subscribe(ctx context.Context) (<-chan MappingUpdate, error) {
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
