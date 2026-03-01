package runtime

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	controlbackend "github.com/un/portal/packages/control-backend"
)

type BackendControlPlane struct {
	Backend controlbackend.ControlBackend
	Scope   controlbackend.SubscriptionScope

	mu       sync.Mutex
	last     map[string]Mapping
	revision uint64
}

func NewBackendControlPlane(backend controlbackend.ControlBackend, scope controlbackend.SubscriptionScope) *BackendControlPlane {
	return &BackendControlPlane{Backend: backend, Scope: normalizeSubscriptionScope(scope), last: map[string]Mapping{}}
}

func (p *BackendControlPlane) SetScope(scope controlbackend.SubscriptionScope) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Scope = normalizeSubscriptionScope(scope)
}

func (p *BackendControlPlane) ListMappings(ctx context.Context) ([]Mapping, error) {
	if p == nil || p.Backend == nil {
		return nil, fmt.Errorf("backend control plane is not configured")
	}
	scope := normalizeSubscriptionScope(p.Scope)
	if scope.OrgID == "" || scope.NetworkID == "" {
		return nil, fmt.Errorf("subscription scope requires org and network")
	}

	ports, err := p.Backend.ListActivePorts(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("list active ports: %w", err)
	}

	mappings := make([]Mapping, 0, len(ports))
	for _, port := range ports {
		mapping, ok := mappingFromActivePort(port)
		if !ok {
			continue
		}
		mappings = append(mappings, mapping)
	}

	sort.Slice(mappings, func(i, j int) bool {
		return mappings[i].ID < mappings[j].ID
	})

	return mappings, nil
}

func (p *BackendControlPlane) Subscribe(ctx context.Context, cursor string) (<-chan MappingUpdate, error) {
	if p == nil || p.Backend == nil {
		return nil, fmt.Errorf("backend control plane is not configured")
	}
	scope := normalizeSubscriptionScope(p.Scope)
	if scope.OrgID == "" || scope.NetworkID == "" {
		return nil, fmt.Errorf("subscription scope requires org and network")
	}

	events, err := p.subscribeFromCursor(ctx, scope, cursor)
	if err != nil {
		return nil, fmt.Errorf("subscribe control backend events: %w", err)
	}

	out := make(chan MappingUpdate, 64)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-events:
				if !ok {
					return
				}
				if shouldDrainForTopic(event.Topic) {
					update := MappingUpdate{Topic: event.Topic, Version: event.Version, Revision: parseEventRevision(event.Version), Drain: true}
					select {
					case out <- update:
					case <-ctx.Done():
						return
					}
					continue
				}
				if !strings.HasPrefix(event.Topic, "active-port.") {
					continue
				}

				mappings, listErr := p.ListMappings(ctx)
				if listErr != nil {
					continue
				}

				updates := p.toUpdates(mappings, event.Version)
				for _, update := range updates {
					select {
					case out <- update:
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}()

	return out, nil
}

func (p *BackendControlPlane) subscribeFromCursor(ctx context.Context, scope controlbackend.SubscriptionScope, cursor string) (<-chan controlbackend.Event, error) {
	cursor = strings.TrimSpace(cursor)

	type cursorSubscriber interface {
		SubscribeWithCursor(ctx context.Context, scope controlbackend.SubscriptionScope, cursor string) (<-chan controlbackend.Event, error)
	}
	if cursor != "" {
		if backend, ok := p.Backend.(cursorSubscriber); ok {
			return backend.SubscribeWithCursor(ctx, scope, cursor)
		}
	}

	type versionSubscriber interface {
		SubscribeFrom(ctx context.Context, scope controlbackend.SubscriptionScope, fromVersion uint64) (<-chan controlbackend.Event, error)
	}
	if cursor != "" {
		if backend, ok := p.Backend.(versionSubscriber); ok {
			version, err := strconv.ParseUint(cursor, 10, 64)
			if err != nil || version == 0 {
				return nil, ErrInvalidSubscriptionCursor
			}
			return backend.SubscribeFrom(ctx, scope, version)
		}
	}

	events, err := p.Backend.Subscribe(ctx, scope)
	if err != nil {
		return nil, err
	}
	return events, nil
}

func (p *BackendControlPlane) toUpdates(next []Mapping, version string) []MappingUpdate {
	p.mu.Lock()
	defer p.mu.Unlock()

	nextByID := map[string]Mapping{}
	for _, mapping := range next {
		nextByID[mapping.ID] = mapping
	}

	ids := make([]string, 0, len(nextByID)+len(p.last))
	seen := map[string]struct{}{}
	for id := range nextByID {
		ids = append(ids, id)
		seen[id] = struct{}{}
	}
	for id := range p.last {
		if _, ok := seen[id]; ok {
			continue
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)

	revision := p.nextRevisionLocked(version)
	updates := make([]MappingUpdate, 0, len(ids))
	for _, id := range ids {
		nextMapping, nextOK := nextByID[id]
		prevMapping, prevOK := p.last[id]
		if nextOK && prevOK && nextMapping.LocalPort == prevMapping.LocalPort {
			continue
		}

		if !nextOK {
			updates = append(updates, MappingUpdate{ID: id, Deleted: true, Revision: revision})
			continue
		}

		updates = append(updates, MappingUpdate{ID: id, LocalPort: nextMapping.LocalPort, Revision: revision})
	}

	p.last = nextByID
	return updates
}

func (p *BackendControlPlane) nextRevisionLocked(version string) uint64 {
	parsed, err := strconv.ParseUint(strings.TrimSpace(version), 10, 64)
	if err == nil && parsed > 0 {
		if parsed > p.revision {
			p.revision = parsed
		}
		return p.revision
	}

	p.revision++
	return p.revision
}

func mappingFromActivePort(port controlbackend.ActivePort) (Mapping, bool) {
	canonical, err := controlbackend.CanonicalRouteKey(port.Key)
	if err != nil {
		return Mapping{}, false
	}
	advertiser := strings.ToLower(strings.TrimSpace(port.Advertiser))
	if advertiser == "" {
		return Mapping{}, false
	}

	return Mapping{
		ID:        fmt.Sprintf("%s::%s", canonical, advertiser),
		LocalPort: port.Key.RemotePort,
	}, true
}

func normalizeSubscriptionScope(scope controlbackend.SubscriptionScope) controlbackend.SubscriptionScope {
	return controlbackend.SubscriptionScope{
		OrgID:     strings.ToLower(strings.TrimSpace(scope.OrgID)),
		NetworkID: strings.ToLower(strings.TrimSpace(scope.NetworkID)),
		NodeID:    strings.ToLower(strings.TrimSpace(scope.NodeID)),
	}
}

func parseEventRevision(version string) uint64 {
	value, err := strconv.ParseUint(strings.TrimSpace(version), 10, 64)
	if err != nil {
		return 0
	}
	return value
}
