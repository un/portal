package runtime

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type RemotePathDialer interface {
	OpenPath(ctx context.Context, mapping Mapping) error
}

type OnDemandConnector struct {
	Dialer  RemotePathDialer
	Timeout time.Duration

	mu   sync.Mutex
	warm map[string]bool
}

func NewOnDemandConnector(dialer RemotePathDialer, timeout time.Duration) *OnDemandConnector {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &OnDemandConnector{Dialer: dialer, Timeout: timeout, warm: map[string]bool{}}
}

func (c *OnDemandConnector) Connect(ctx context.Context, mapping Mapping) error {
	if c == nil || c.Dialer == nil {
		return fmt.Errorf("on-demand connector is not configured")
	}
	if mapping.ID == "" {
		return fmt.Errorf("mapping id is required")
	}

	c.mu.Lock()
	if c.warm[mapping.ID] {
		c.mu.Unlock()
		return nil
	}
	c.mu.Unlock()

	connectCtx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()

	if err := c.Dialer.OpenPath(connectCtx, mapping); err != nil {
		return fmt.Errorf("open on-demand path: %w", err)
	}

	c.mu.Lock()
	c.warm[mapping.ID] = true
	c.mu.Unlock()
	return nil
}

func (c *OnDemandConnector) MarkCold(mappingID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.warm, mappingID)
}
