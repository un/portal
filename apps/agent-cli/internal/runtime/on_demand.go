package runtime

import (
	"context"
	"fmt"
	"time"
)

type RemotePathDialer interface {
	OpenPath(ctx context.Context, mapping Mapping) error
}

type OnDemandConnector struct {
	Dialer     RemotePathDialer
	Timeout    time.Duration
	WarmIdle   *WarmIdleLifecycle
	WarmWindow time.Duration
}

func NewOnDemandConnector(dialer RemotePathDialer, timeout time.Duration) *OnDemandConnector {
	if timeout <= 0 {
		timeout = 2 * time.Second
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
	_ = c.WarmIdle.ExpireIdle()

	shouldDial := c.WarmIdle.OnConnect(mapping.ID)
	if !shouldDial {
		return nil
	}

	connectCtx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()

	if err := c.Dialer.OpenPath(connectCtx, mapping); err != nil {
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
