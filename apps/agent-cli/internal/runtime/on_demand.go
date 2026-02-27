package runtime

import (
	"context"
	"fmt"
	"time"
)

const (
	defaultFirstConnectTimeout = 1800 * time.Millisecond
	defaultReconnectBaseDelay  = 50 * time.Millisecond
	defaultReconnectMaxDelay   = 350 * time.Millisecond
	defaultReconnectFactor     = 1.8
	defaultReconnectJitter     = 0.2
)

type RemotePathDialer interface {
	OpenPath(ctx context.Context, mapping Mapping) error
}

type OnDemandConnector struct {
	Dialer     RemotePathDialer
	Timeout    time.Duration
	WarmIdle   *WarmIdleLifecycle
	WarmWindow time.Duration
	Reconnect  *Reconnector
}

func NewOnDemandConnector(dialer RemotePathDialer, timeout time.Duration) *OnDemandConnector {
	if timeout <= 0 {
		timeout = defaultFirstConnectTimeout
	}
	return &OnDemandConnector{Dialer: dialer, Timeout: timeout, WarmWindow: 15 * time.Minute}
}

func (c *OnDemandConnector) Connect(ctx context.Context, mapping Mapping) error {
	if c == nil || c.Dialer == nil {
		return fmt.Errorf("on-demand connector is not configured")
	}
	if mapping.ID == "" {
		return fmt.Errorf("mapping id is required")
	}
	if c.WarmIdle == nil {
		c.WarmIdle = NewWarmIdleLifecycle(c.WarmWindow)
	}
	if c.Reconnect == nil {
		c.Reconnect = NewReconnector(BackoffConfig{
			Base:   defaultReconnectBaseDelay,
			Max:    defaultReconnectMaxDelay,
			Factor: defaultReconnectFactor,
			Jitter: defaultReconnectJitter,
		})
	}
	_ = c.WarmIdle.ExpireIdle()

	shouldDial := c.WarmIdle.OnConnect(mapping.ID)
	if !shouldDial {
		return nil
	}

	connectCtx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()

	if err := c.Reconnect.Run(connectCtx, func(opCtx context.Context) error {
		return c.Dialer.OpenPath(opCtx, mapping)
	}); err != nil {
		c.WarmIdle.Disconnect(mapping.ID)
		return fmt.Errorf("open on-demand path: %w", err)
	}
	return nil
}

func (c *OnDemandConnector) MarkCold(mappingID string) {
	if c.WarmIdle == nil {
		return
	}
	c.WarmIdle.Disconnect(mappingID)
}

func (c *OnDemandConnector) OnStreamClosed(mappingID string) {
	if c.WarmIdle == nil {
		c.WarmIdle = NewWarmIdleLifecycle(c.WarmWindow)
	}
	c.WarmIdle.OnStreamClosed(mappingID)
}
