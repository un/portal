package relay

import (
	"errors"
	"fmt"
	"sync"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

var ErrRouteTenantMismatch = errors.New("route tenant mismatch")

type RouteEntry struct {
	Key          controlbackend.RouteKey
	CanonicalKey string
	TenantID     string
	SessionID    string
	TargetID     string
	UpdatedAt    time.Time
}

type RouteTable struct {
	mu          sync.RWMutex
	now         func() time.Time
	byCanonical map[string]RouteEntry
}

func NewRouteTable() *RouteTable {
	return &RouteTable{
		now:         time.Now,
		byCanonical: map[string]RouteEntry{},
	}
}

func (t *RouteTable) Upsert(entry RouteEntry) error {
	prepared, err := t.prepareEntry(entry)
	if err != nil {
		return err
	}

	t.mu.Lock()
	t.byCanonical[prepared.CanonicalKey] = prepared
	t.mu.Unlock()

	return nil
}

func (t *RouteTable) Get(key controlbackend.RouteKey, tenantID string) (RouteEntry, bool, error) {
	canonical, err := controlbackend.CanonicalRouteKey(key)
	if err != nil {
		return RouteEntry{}, false, err
	}

	t.mu.RLock()
	entry, ok := t.byCanonical[canonical]
	t.mu.RUnlock()
	if !ok {
		return RouteEntry{}, false, nil
	}

	if tenantID != "" && tenantID != entry.TenantID {
		return RouteEntry{}, false, ErrRouteTenantMismatch
	}

	return entry, true, nil
}

func (t *RouteTable) Delete(key controlbackend.RouteKey, tenantID string) error {
	canonical, err := controlbackend.CanonicalRouteKey(key)
	if err != nil {
		return err
	}

	t.mu.Lock()
	entry, ok := t.byCanonical[canonical]
	if !ok {
		t.mu.Unlock()
		return nil
	}
	if tenantID != "" && tenantID != entry.TenantID {
		t.mu.Unlock()
		return ErrRouteTenantMismatch
	}
	delete(t.byCanonical, canonical)
	t.mu.Unlock()

	return nil
}

func (t *RouteTable) ReplaceForSession(sessionID string, entries []RouteEntry) error {
	preparedEntries := make([]RouteEntry, 0, len(entries))
	for _, entry := range entries {
		entry.SessionID = sessionID
		prepared, err := t.prepareEntry(entry)
		if err != nil {
			return err
		}
		preparedEntries = append(preparedEntries, prepared)
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	next := make(map[string]RouteEntry, len(t.byCanonical)+len(preparedEntries))
	for canonical, existing := range t.byCanonical {
		if existing.SessionID == sessionID {
			continue
		}
		next[canonical] = existing
	}

	for _, prepared := range preparedEntries {
		next[prepared.CanonicalKey] = prepared
	}

	t.byCanonical = next
	return nil
}

func (t *RouteTable) prepareEntry(entry RouteEntry) (RouteEntry, error) {
	normalizedKey, err := controlbackend.NormalizeRouteKey(entry.Key)
	if err != nil {
		return RouteEntry{}, err
	}

	tenantID := entry.TenantID
	if tenantID == "" {
		tenantID = normalizedKey.OrgID
	}
	if tenantID != normalizedKey.OrgID {
		return RouteEntry{}, fmt.Errorf("tenant %q does not match route org %q: %w", tenantID, normalizedKey.OrgID, ErrRouteTenantMismatch)
	}

	canonical, err := controlbackend.CanonicalRouteKey(normalizedKey)
	if err != nil {
		return RouteEntry{}, err
	}

	entry.Key = normalizedKey
	entry.CanonicalKey = canonical
	entry.TenantID = tenantID
	entry.UpdatedAt = t.now().UTC()

	return entry, nil
}
