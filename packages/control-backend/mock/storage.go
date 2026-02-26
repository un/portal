package mock

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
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

type EnrollmentFixture struct {
	NodeID   string
	Enrolled bool
}

type Fixture struct {
	Identities  []IdentityFixture
	Routes      []RouteFixture
	Policies    []PolicyFixture
	Active      []ActivePortFixture
	Leases      []LeaseFixture
	Enrollments []EnrollmentFixture
	Events      []controlbackend.Event
}

type Storage struct {
	mu sync.RWMutex

	identities map[string]controlbackend.Identity
	routes     map[string]controlbackend.RouteMapping
	policies   map[string]controlbackend.Policy
	active     map[string]controlbackend.ActivePort
	leases     map[string]controlbackend.Lease
	enrollment map[string]bool
	events     []controlbackend.Event

	nextEventVersion uint64
	nextSubscriberID uint64
	subscribers      map[uint64]chan controlbackend.Event
}

func NewStorage() *Storage {
	return &Storage{
		identities:  map[string]controlbackend.Identity{},
		routes:      map[string]controlbackend.RouteMapping{},
		policies:    map[string]controlbackend.Policy{},
		active:      map[string]controlbackend.ActivePort{},
		leases:      map[string]controlbackend.Lease{},
		enrollment:  map[string]bool{},
		events:      []controlbackend.Event{},
		subscribers: map[uint64]chan controlbackend.Event{},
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
	enrollment := map[string]bool{}
	events := append([]controlbackend.Event{}, fixture.Events...)
	var maxVersion uint64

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

	for _, item := range fixture.Enrollments {
		nodeID := strings.ToLower(strings.TrimSpace(item.NodeID))
		if nodeID == "" {
			return fmt.Errorf("enrollment fixture node_id is required")
		}
		enrollment[nodeID] = item.Enrolled
	}

	for _, event := range events {
		if version, ok := parseEventVersion(event); ok && version > maxVersion {
			maxVersion = version
		}
	}

	s.identities = identities
	s.routes = routes
	s.policies = policies
	s.active = active
	s.leases = leases
	s.enrollment = enrollment
	s.events = events
	s.nextEventVersion = maxVersion
	s.nextSubscriberID = 0
	s.subscribers = map[uint64]chan controlbackend.Event{}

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

	enrollmentKeys := sortedKeysFromEnrollmentMap(s.enrollment)
	for _, nodeID := range enrollmentKeys {
		fixture.Enrollments = append(fixture.Enrollments, EnrollmentFixture{NodeID: nodeID, Enrolled: s.enrollment[nodeID]})
	}

	fixture.Events = append([]controlbackend.Event{}, s.events...)

	return fixture
}

func (s *Storage) ValidateSession(_ context.Context, token string) (controlbackend.Identity, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return controlbackend.Identity{}, controlbackend.NewBackendError("mock.validateSession", controlbackend.ErrorAuthInvalidToken, "token is required", nil)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	identity, ok := s.identities[token]
	if !ok {
		return controlbackend.Identity{}, controlbackend.NewBackendError("mock.validateSession", controlbackend.ErrorAuthInvalidToken, "token is invalid", nil)
	}

	return identity, nil
}

func (s *Storage) GetRoute(_ context.Context, key controlbackend.RouteKey) (controlbackend.RouteMapping, error) {
	canonical, err := controlbackend.CanonicalRouteKey(key)
	if err != nil {
		return controlbackend.RouteMapping{}, controlbackend.NewBackendError("mock.getRoute", controlbackend.ErrorRouteNotFound, "invalid route key", err)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	route, ok := s.routes[canonical]
	if !ok {
		return controlbackend.RouteMapping{}, controlbackend.NewBackendError("mock.getRoute", controlbackend.ErrorRouteNotFound, "route mapping not found", nil)
	}

	return route, nil
}

func (s *Storage) ListRoutesByNetwork(_ context.Context, orgID, networkID string) ([]controlbackend.RouteMapping, error) {
	orgID = strings.ToLower(strings.TrimSpace(orgID))
	networkID = strings.ToLower(strings.TrimSpace(networkID))
	if orgID == "" || networkID == "" {
		return nil, controlbackend.NewBackendError("mock.listRoutesByNetwork", controlbackend.ErrorUnknown, "org_id and network_id are required", nil)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	routes := make([]controlbackend.RouteMapping, 0)
	for _, canonical := range sortedKeysFromRouteMap(s.routes) {
		route := s.routes[canonical]
		if route.Key.OrgID == orgID && route.Key.NetworkID == networkID {
			routes = append(routes, route)
		}
	}

	return routes, nil
}

func (s *Storage) GetPolicy(_ context.Context, identity controlbackend.Identity, key controlbackend.RouteKey) (controlbackend.Policy, error) {
	normalizedKey, err := controlbackend.NormalizeRouteKey(key)
	if err != nil {
		return controlbackend.Policy{}, controlbackend.NewBackendError("mock.getPolicy", controlbackend.ErrorPolicyDenied, "invalid route key", err)
	}
	if identity.OrgID != normalizedKey.OrgID {
		return controlbackend.Policy{}, controlbackend.NewBackendError("mock.getPolicy", controlbackend.ErrorPolicyDenied, "cross-tenant policy lookup denied", nil)
	}

	canonical, err := controlbackend.CanonicalRouteKey(normalizedKey)
	if err != nil {
		return controlbackend.Policy{}, controlbackend.NewBackendError("mock.getPolicy", controlbackend.ErrorPolicyDenied, "invalid route key", err)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	policy, ok := s.policies[fmt.Sprintf("%s::%s", identity.Subject, canonical)]
	if !ok {
		return controlbackend.Policy{Allow: false, Scope: "default-deny"}, nil
	}

	return policy, nil
}

func (s *Storage) ListActivePorts(_ context.Context, scope controlbackend.SubscriptionScope) ([]controlbackend.ActivePort, error) {
	orgID := strings.ToLower(strings.TrimSpace(scope.OrgID))
	networkID := strings.ToLower(strings.TrimSpace(scope.NetworkID))
	nodeID := strings.ToLower(strings.TrimSpace(scope.NodeID))
	if orgID == "" || networkID == "" {
		return nil, controlbackend.NewBackendError("mock.listActivePorts", controlbackend.ErrorUnknown, "org_id and network_id are required", nil)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	active := make([]controlbackend.ActivePort, 0)
	for _, key := range sortedKeysFromActiveMap(s.active) {
		port := s.active[key]
		if port.Key.OrgID != orgID || port.Key.NetworkID != networkID {
			continue
		}
		if nodeID != "" && port.Key.ServerNodeID != nodeID {
			continue
		}
		active = append(active, port)
	}

	return active, nil
}

func (s *Storage) UpsertActivePort(_ context.Context, activePort controlbackend.ActivePort) error {
	canonical, err := controlbackend.CanonicalRouteKey(activePort.Key)
	if err != nil {
		return controlbackend.NewBackendError("mock.upsertActivePort", controlbackend.ErrorUnknown, "invalid active port key", err)
	}
	if strings.TrimSpace(activePort.Advertiser) == "" {
		return controlbackend.NewBackendError("mock.upsertActivePort", controlbackend.ErrorUnknown, "advertiser is required", nil)
	}

	advertiser := strings.ToLower(strings.TrimSpace(activePort.Advertiser))
	activePort.Advertiser = advertiser

	s.mu.Lock()
	defer s.mu.Unlock()

	s.active[fmt.Sprintf("%s::%s", canonical, advertiser)] = activePort
	s.appendEventLocked("active-port.upsert", nil)
	return nil
}

func (s *Storage) DeleteActivePort(_ context.Context, key controlbackend.RouteKey, advertiser string) error {
	canonical, err := controlbackend.CanonicalRouteKey(key)
	if err != nil {
		return controlbackend.NewBackendError("mock.deleteActivePort", controlbackend.ErrorUnknown, "invalid active port key", err)
	}
	advertiser = strings.ToLower(strings.TrimSpace(advertiser))
	if advertiser == "" {
		return controlbackend.NewBackendError("mock.deleteActivePort", controlbackend.ErrorUnknown, "advertiser is required", nil)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.active, fmt.Sprintf("%s::%s", canonical, advertiser))
	s.appendEventLocked("active-port.delete", nil)
	return nil
}

func (s *Storage) RenewLease(_ context.Context, renewal controlbackend.LeaseRenewal) (controlbackend.Lease, error) {
	if strings.TrimSpace(renewal.LeaseID) == "" {
		return controlbackend.Lease{}, controlbackend.NewBackendError("mock.renewLease", controlbackend.ErrorLeaseExpired, "lease_id is required", nil)
	}
	if renewal.TTLSecond <= 0 {
		return controlbackend.Lease{}, controlbackend.NewBackendError("mock.renewLease", controlbackend.ErrorLeaseExpired, "ttl_seconds must be positive", nil)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	leaseID := strings.TrimSpace(renewal.LeaseID)
	lease := s.leases[leaseID]
	lease.LeaseID = leaseID
	lease.ExpiresAtMS = lease.ExpiresAtMS + renewal.TTLSecond*1000
	if lease.ExpiresAtMS == 0 {
		lease.ExpiresAtMS = renewal.TTLSecond * 1000
	}

	s.leases[leaseID] = lease
	s.appendEventLocked("lease.renew", nil)

	return lease, nil
}

func (s *Storage) RevokeLease(_ context.Context, leaseID string) error {
	leaseID = strings.TrimSpace(leaseID)
	if leaseID == "" {
		return controlbackend.NewBackendError("mock.revokeLease", controlbackend.ErrorUnknown, "lease_id is required", nil)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.leases, leaseID)
	s.appendEventLocked("lease.revoke", nil)
	return nil
}

func (s *Storage) SetEnrollmentState(nodeID string, enrolled bool) error {
	nodeID = strings.ToLower(strings.TrimSpace(nodeID))
	if nodeID == "" {
		return controlbackend.NewBackendError("mock.setEnrollmentState", controlbackend.ErrorUnknown, "node_id is required", nil)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.enrollment[nodeID] = enrolled
	s.appendEventLocked("enrollment.update", nil)
	return nil
}

func (s *Storage) Subscribe(ctx context.Context, scope controlbackend.SubscriptionScope) (<-chan controlbackend.Event, error) {
	return s.SubscribeFrom(ctx, scope, 0)
}

func (s *Storage) SubscribeFrom(ctx context.Context, _ controlbackend.SubscriptionScope, fromVersion uint64) (<-chan controlbackend.Event, error) {
	s.mu.Lock()
	history := make([]controlbackend.Event, 0)
	for _, event := range s.events {
		version, ok := parseEventVersion(event)
		if !ok || version > fromVersion {
			history = append(history, event)
		}
	}

	bufferSize := len(history) + 16
	if bufferSize < 16 {
		bufferSize = 16
	}

	ch := make(chan controlbackend.Event, bufferSize)
	for _, event := range history {
		ch <- event
	}

	s.nextSubscriberID++
	subscriberID := s.nextSubscriberID
	s.subscribers[subscriberID] = ch
	s.mu.Unlock()

	go func() {
		<-ctx.Done()
		s.mu.Lock()
		defer s.mu.Unlock()

		if subscriber, ok := s.subscribers[subscriberID]; ok {
			delete(s.subscribers, subscriberID)
			close(subscriber)
		}
	}()

	return ch, nil
}

func (s *Storage) PublishPolicyChange() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.appendEventLocked("policy.change", nil)
}

func (s *Storage) PublishTokenRevocation() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.appendEventLocked("token.revoke", nil)
}

func (s *Storage) appendEventLocked(topic string, payload []byte) {
	s.nextEventVersion++
	event := controlbackend.Event{
		Topic:   topic,
		Version: strconv.FormatUint(s.nextEventVersion, 10),
		Payload: payload,
	}

	s.events = append(s.events, event)
	for _, subscriber := range s.subscribers {
		subscriber <- event
	}
}

func parseEventVersion(event controlbackend.Event) (uint64, bool) {
	if event.Version == "" {
		return 0, false
	}

	version, err := strconv.ParseUint(event.Version, 10, 64)
	if err != nil {
		return 0, false
	}

	return version, true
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

func sortedKeysFromEnrollmentMap(values map[string]bool) []string {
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
