package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/un/portal/apps/agent-cli/internal/credentials"
	controlbackend "github.com/un/portal/packages/control-backend"
)

const RuntimeHealthStoreKey = "agent/runtime-health"

type ComponentHealth struct {
	Ready    bool   `json:"ready"`
	Degraded bool   `json:"degraded"`
	Message  string `json:"message,omitempty"`
}

type RuntimeReconnectHealth struct {
	AttemptsTotal int       `json:"attempts_total"`
	LastReason    string    `json:"last_reason,omitempty"`
	LastAttemptAt time.Time `json:"last_attempt_at,omitempty"`
}

type RuntimeStreamsHealth struct {
	Active   int `json:"active"`
	Draining int `json:"draining"`
}

type RuntimeBindHealth struct {
	ComponentHealth
	ConflictCount int `json:"conflict_count"`
}

type RuntimeLeaseHealth struct {
	ComponentHealth
	RenewSuccessTotal int       `json:"renew_success_total"`
	RenewFailureTotal int       `json:"renew_failure_total"`
	LastRenewAt       time.Time `json:"last_renew_at,omitempty"`
}

type RuntimeHealthModel struct {
	Mode            string                 `json:"mode"`
	ConnectionState string                 `json:"connection_state"`
	Backend         ComponentHealth        `json:"backend"`
	Binds           RuntimeBindHealth      `json:"binds"`
	Lease           RuntimeLeaseHealth     `json:"lease"`
	Subscription    ComponentHealth        `json:"subscription"`
	Streams         RuntimeStreamsHealth   `json:"streams"`
	Reconnect       RuntimeReconnectHealth `json:"reconnect"`
	LastCursor      string                 `json:"last_cursor,omitempty"`
	DrainReason     string                 `json:"drain_reason,omitempty"`
	UpdatedAt       time.Time              `json:"updated_at"`
}

func DefaultRuntimeHealth(mode string) RuntimeHealthModel {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		mode = "client"
	}

	return RuntimeHealthModel{
		Mode:            mode,
		ConnectionState: string(controlbackend.StateDisconnected),
		Backend:         ComponentHealth{Ready: false, Degraded: true, Message: "backend preflight pending"},
		Binds:           RuntimeBindHealth{ComponentHealth: ComponentHealth{Ready: true}},
		Lease:           RuntimeLeaseHealth{ComponentHealth: ComponentHealth{Ready: true, Degraded: false, Message: "lease renew idle"}},
		Subscription:    ComponentHealth{Ready: false, Degraded: true, Message: "subscription not connected"},
		Streams:         RuntimeStreamsHealth{},
		Reconnect:       RuntimeReconnectHealth{},
		UpdatedAt:       time.Now().UTC(),
	}
}

func SaveRuntimeHealth(ctx context.Context, store credentials.Store, health RuntimeHealthModel) error {
	if store == nil {
		return nil
	}
	health.UpdatedAt = time.Now().UTC()
	payload, err := json.Marshal(health)
	if err != nil {
		return fmt.Errorf("marshal runtime health: %w", err)
	}
	if err := store.Save(ctx, RuntimeHealthStoreKey, string(payload)); err != nil {
		return fmt.Errorf("save runtime health: %w", err)
	}
	return nil
}

func LoadRuntimeHealth(ctx context.Context, store credentials.Store) (RuntimeHealthModel, bool, error) {
	if store == nil {
		return RuntimeHealthModel{}, false, nil
	}

	payload, err := store.Load(ctx, RuntimeHealthStoreKey)
	if err != nil {
		if errors.Is(err, credentials.ErrNotFound) {
			return RuntimeHealthModel{}, false, nil
		}
		return RuntimeHealthModel{}, false, fmt.Errorf("load runtime health: %w", err)
	}

	model := RuntimeHealthModel{}
	if err := json.Unmarshal([]byte(payload), &model); err != nil {
		return RuntimeHealthModel{}, false, fmt.Errorf("decode runtime health: %w", err)
	}

	if strings.TrimSpace(model.ConnectionState) == "" {
		model.ConnectionState = string(controlbackend.StateDisconnected)
	}
	model.Mode = strings.ToLower(strings.TrimSpace(model.Mode))
	if model.Mode == "" {
		model.Mode = "client"
	}

	return model, true, nil
}
