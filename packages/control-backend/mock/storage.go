package mock

import (
	"fmt"
	"sort"
	"sync"

	controlbackend "github.com/tidy-planet/l4-tunnel/packages/control-backend"
)

type IdentityFixture struct {
	Token    string
	Identity controlbackend.Identity
}

type RouteFixture struct {
	Route controlbackend.RouteMapping
}

type PolicyFixture struct {
	Subject string
	Route   controlbackend.RouteKey
	Policy  controlbackend.Policy
}

type ActivePortFixture struct {
	Port controlbackend.ActivePort
}

type LeaseFixture struct {
	Lease controlbackend.Lease
}

type Fixture struct {
	Identities []IdentityFixture
	Routes     []RouteFixture
	Policies   []PolicyFixture
	Active     []ActivePortFixture
	Leases     []LeaseFixture
	Events     []controlbackend.Event
}

type Storage struct {
	mu sync.RWMutex

	identities map[string]controlbackend.Identity
	routes     map[string]controlbackend.RouteMapping
	policies   map[string]controlbackend.Policy
	active     map[string]controlbackend.ActivePort
	leases     map[string]controlbackend.Lease
	events     []controlbackend.Event
}

func NewStorage() *Storage {
	return &Storage{
		identities: map[string]controlbackend.Identity{},
		routes:     map[string]controlbackend.RouteMapping{},
		policies:   map[string]controlbackend.Policy{},
		active:     map[string]controlbackend.ActivePort{},
		leases:     map[string]controlbackend.Lease{},
		events:     []controlbackend.Event{},
	}
}

func NewStorageFromFixture(fixture Fixture) (*Storage, error) {
	storage := NewStorage()
	if err := storage.LoadFixture(fixture); err != nil {
		return nil, err
	}
	return storage, nil
}

func (s *Storage) LoadFixture(fixture Fixture) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	identities := map[string]controlbackend.Identity{}
	routes := map[string]controlbackend.RouteMapping{}
	policies := map[string]controlbackend.Policy{}
	active := map[string]controlbackend.ActivePort{}
	leases := map[string]controlbackend.Lease{}
	events := append([]controlbackend.Event{}, fixture.Events...)

	for _, item := range fixture.Identities {
		if item.Token == "" {
			return fmt.Errorf("identity fixture token is required")
		}
		identities[item.Token] = item.Identity
	}

	for _, item := range fixture.Routes {
		canonical, err := controlbackend.CanonicalRouteKey(item.Route.Key)
		if err != nil {
			return fmt.Errorf("invalid route fixture key: %w", err)
		}
		routes[canonical] = item.Route
	}

	for _, item := range fixture.Policies {
		canonical, err := controlbackend.CanonicalRouteKey(item.Route)
		if err != nil {
			return fmt.Errorf("invalid policy fixture key: %w", err)
		}
		if item.Subject == "" {
			return fmt.Errorf("policy fixture subject is required")
		}
		policies[fmt.Sprintf("%s::%s", item.Subject, canonical)] = item.Policy
	}

	for _, item := range fixture.Active {
		canonical, err := controlbackend.CanonicalRouteKey(item.Port.Key)
		if err != nil {
			return fmt.Errorf("invalid active port fixture key: %w", err)
		}
		if item.Port.Advertiser == "" {
			return fmt.Errorf("active port fixture advertiser is required")
		}
		active[fmt.Sprintf("%s::%s", canonical, item.Port.Advertiser)] = item.Port
	}

	for _, item := range fixture.Leases {
		if item.Lease.LeaseID == "" {
			return fmt.Errorf("lease fixture lease_id is required")
		}
		leases[item.Lease.LeaseID] = item.Lease
	}

	s.identities = identities
	s.routes = routes
	s.policies = policies
	s.active = active
	s.leases = leases
	s.events = events

	return nil
}

func (s *Storage) Snapshot() Fixture {
	s.mu.RLock()
	defer s.mu.RUnlock()

	fixture := Fixture{}

	identityKeys := sortedKeysFromIdentityMap(s.identities)
	for _, token := range identityKeys {
		fixture.Identities = append(fixture.Identities, IdentityFixture{Token: token, Identity: s.identities[token]})
	}

	routeKeys := sortedKeysFromRouteMap(s.routes)
	for _, key := range routeKeys {
		fixture.Routes = append(fixture.Routes, RouteFixture{Route: s.routes[key]})
	}

	policyKeys := sortedKeysFromPolicyMap(s.policies)
	for _, key := range policyKeys {
		subject, routeKey := splitCompositeKey(key)
		fixture.Policies = append(fixture.Policies, PolicyFixture{Subject: subject, Route: routeKey, Policy: s.policies[key]})
	}

	activeKeys := sortedKeysFromActiveMap(s.active)
	for _, key := range activeKeys {
		fixture.Active = append(fixture.Active, ActivePortFixture{Port: s.active[key]})
	}

	leaseKeys := sortedKeysFromLeaseMap(s.leases)
	for _, key := range leaseKeys {
		fixture.Leases = append(fixture.Leases, LeaseFixture{Lease: s.leases[key]})
	}

	fixture.Events = append([]controlbackend.Event{}, s.events...)

	return fixture
}

func sortedKeysFromIdentityMap(values map[string]controlbackend.Identity) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedKeysFromRouteMap(values map[string]controlbackend.RouteMapping) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedKeysFromPolicyMap(values map[string]controlbackend.Policy) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedKeysFromActiveMap(values map[string]controlbackend.ActivePort) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedKeysFromLeaseMap(values map[string]controlbackend.Lease) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func splitCompositeKey(value string) (string, controlbackend.RouteKey) {
	for i := 0; i+1 < len(value); i++ {
		if value[i] == ':' && value[i+1] == ':' {
			subject := value[:i]
			route := value[i+2:]
			return subject, parseRouteKey(route)
		}
	}
	return value, controlbackend.RouteKey{}
}

func parseRouteKey(value string) controlbackend.RouteKey {
	parts := make([]string, 0, 4)
	start := 0
	for i := 0; i <= len(value); i++ {
		if i == len(value) || value[i] == '/' {
			parts = append(parts, value[start:i])
			start = i + 1
		}
	}

	if len(parts) != 4 {
		return controlbackend.RouteKey{}
	}

	var port uint16
	for _, c := range parts[3] {
		if c < '0' || c > '9' {
			return controlbackend.RouteKey{}
		}
		port = port*10 + uint16(c-'0')
	}

	return controlbackend.RouteKey{
		OrgID:        parts[0],
		NetworkID:    parts[1],
		ServerNodeID: parts[2],
		RemotePort:   port,
	}
}
