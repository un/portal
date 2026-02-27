package relay

import (
	"sync"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

const defaultWarmIdleTimeout = 15 * time.Minute

type WarmIdleEntry struct {
	RouteKey     controlbackend.RouteKey
	CanonicalKey string
	SessionID    string
	LastUsedAt   time.Time
	ExpiresAt    time.Time
	ReuseCount   int
}

type WarmIdleCache struct {
	mu          sync.RWMutex
	idleTimeout time.Duration
	now         func() time.Time
	entries     map[string]WarmIdleEntry
}

func NewWarmIdleCache(idleTimeout time.Duration) *WarmIdleCache {
	if idleTimeout <= 0 {
		idleTimeout = defaultWarmIdleTimeout
	}

	return &WarmIdleCache{
		idleTimeout: idleTimeout,
		now:         time.Now,
		entries:     map[string]WarmIdleEntry{},
	}
}

func (c *WarmIdleCache) Put(routeKey controlbackend.RouteKey, sessionID string) (WarmIdleEntry, error) {
	normalized, err := controlbackend.NormalizeRouteKey(routeKey)
	if err != nil {
		return WarmIdleEntry{}, err
	}
	canonical, err := controlbackend.CanonicalRouteKey(normalized)
	if err != nil {
		return WarmIdleEntry{}, err
	}

	now := c.now().UTC()

	c.mu.Lock()
	entry := WarmIdleEntry{
		RouteKey:     normalized,
		CanonicalKey: canonical,
		SessionID:    sessionID,
		LastUsedAt:   now,
		ExpiresAt:    now.Add(c.idleTimeout),
		ReuseCount:   0,
	}
	c.entries[canonical] = entry
	c.mu.Unlock()

	return entry, nil
}

func (c *WarmIdleCache) Acquire(routeKey controlbackend.RouteKey) (WarmIdleEntry, bool, error) {
	canonical, err := controlbackend.CanonicalRouteKey(routeKey)
	if err != nil {
		return WarmIdleEntry{}, false, err
	}

	now := c.now().UTC()

	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entries[canonical]
	if !ok {
		return WarmIdleEntry{}, false, nil
	}
	if !entry.ExpiresAt.After(now) {
		delete(c.entries, canonical)
		return WarmIdleEntry{}, false, nil
	}

	entry.ReuseCount++
	entry.LastUsedAt = now
	entry.ExpiresAt = now.Add(c.idleTimeout)
	c.entries[canonical] = entry

	return entry, true, nil
}

func (c *WarmIdleCache) EvictExpired() []WarmIdleEntry {
	now := c.now().UTC()

	c.mu.Lock()
	defer c.mu.Unlock()

	evicted := make([]WarmIdleEntry, 0)
	for canonical, entry := range c.entries {
		if !entry.ExpiresAt.After(now) {
			evicted = append(evicted, entry)
			delete(c.entries, canonical)
		}
	}

	return evicted
}

func (c *WarmIdleCache) Delete(routeKey controlbackend.RouteKey) error {
	canonical, err := controlbackend.CanonicalRouteKey(routeKey)
	if err != nil {
		return err
	}

	c.mu.Lock()
	delete(c.entries, canonical)
	c.mu.Unlock()

	return nil
}

func (c *WarmIdleCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}
