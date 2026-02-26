package convex

import (
	"context"
	"fmt"
	"strings"
	"sync"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type FunctionStore struct {
	mu sync.RWMutex

	sessions    map[string]controlbackend.Identity
	memberships map[string]bool
	routes      map[string]controlbackend.RouteMapping
	policies    map[string]controlbackend.Policy
	activePorts map[string]controlbackend.ActivePort
	leases      map[string]controlbackend.Lease
}

func NewFunctionStore() *FunctionStore {
	return &FunctionStore{
		sessions:    map[string]controlbackend.Identity{},
		memberships: map[string]bool{},
		routes:      map[string]controlbackend.RouteMapping{},
		policies:    map[string]controlbackend.Policy{},
		activePorts: map[string]controlbackend.ActivePort{},
		leases:      map[string]controlbackend.Lease{},
	}
}

func (s *FunctionStore) SeedSession(token string, identity controlbackend.Identity) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[strings.TrimSpace(token)] = identity
}

func (s *FunctionStore) SeedMembership(orgID, subject string, allowed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.memberships[membershipKey(orgID, subject)] = allowed
}

func (s *FunctionStore) SeedRoute(route controlbackend.RouteMapping) error {
	canonical, err := controlbackend.CanonicalRouteKey(route.Key)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.routes[canonical] = route
	return nil
}

func (s *FunctionStore) SeedPolicy(subject string, key controlbackend.RouteKey, policy controlbackend.Policy) error {
	canonical, err := controlbackend.CanonicalRouteKey(key)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.policies[policyKey(subject, canonical)] = policy
	return nil
}

func (s *FunctionStore) ValidateSession(_ context.Context, token string) (controlbackend.Identity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	identity, ok := s.sessions[strings.TrimSpace(token)]
	if !ok {
		return controlbackend.Identity{}, controlbackend.NewBackendError("convex.validateSession", controlbackend.ErrorAuthInvalidToken, "invalid token", nil)
	}

	return identity, nil
}

func (s *FunctionStore) HasMembership(_ context.Context, orgID, subject string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.memberships[membershipKey(orgID, subject)], nil
}

type Functions struct {
	store *FunctionStore
	authz MembershipAuthorizer
}

func NewFunctions(store *FunctionStore) *Functions {
	return &Functions{store: store, authz: NewMembershipAuthorizer(store)}
}

func (f *Functions) QueryMapping(ctx context.Context, token string, key controlbackend.RouteKey) (controlbackend.RouteMapping, error) {
	normalized, canonical, err := canonicalizeKey(key)
	if err != nil {
		return controlbackend.RouteMapping{}, controlbackend.NewBackendError("convex.queryMapping", controlbackend.ErrorRouteNotFound, "invalid route key", err)
	}
	if _, err := f.authz.RequireTokenMembership(ctx, token, normalized.OrgID); err != nil {
		return controlbackend.RouteMapping{}, err
	}

	f.store.mu.RLock()
	defer f.store.mu.RUnlock()

	route, ok := f.store.routes[canonical]
	if !ok {
		return controlbackend.RouteMapping{}, controlbackend.NewBackendError("convex.queryMapping", controlbackend.ErrorRouteNotFound, "route not found", nil)
	}

	return route, nil
}

func (f *Functions) QueryPolicy(ctx context.Context, token string, key controlbackend.RouteKey) (controlbackend.Policy, error) {
	normalized, canonical, err := canonicalizeKey(key)
	if err != nil {
		return controlbackend.Policy{}, controlbackend.NewBackendError("convex.queryPolicy", controlbackend.ErrorPolicyDenied, "invalid route key", err)
	}

	identity, err := f.authz.RequireTokenMembership(ctx, token, normalized.OrgID)
	if err != nil {
		return controlbackend.Policy{}, err
	}

	f.store.mu.RLock()
	defer f.store.mu.RUnlock()

	policy, ok := f.store.policies[policyKey(identity.Subject, canonical)]
	if !ok {
		return controlbackend.Policy{Allow: false, Scope: "default-deny"}, nil
	}

	return policy, nil
}

func (f *Functions) ListMappingsByNetwork(ctx context.Context, token, orgID, networkID string) ([]controlbackend.RouteMapping, error) {
	orgID = strings.ToLower(strings.TrimSpace(orgID))
	if _, err := f.authz.RequireTokenMembership(ctx, token, orgID); err != nil {
		return nil, err
	}

	networkID = strings.ToLower(strings.TrimSpace(networkID))
	if networkID == "" {
		return nil, controlbackend.NewBackendError("convex.listMappingsByNetwork", controlbackend.ErrorUnknown, "network_id is required", nil)
	}

	f.store.mu.RLock()
	defer f.store.mu.RUnlock()

	routes := make([]controlbackend.RouteMapping, 0)
	for _, route := range f.store.routes {
		if route.Key.OrgID == orgID && route.Key.NetworkID == networkID {
			routes = append(routes, route)
		}
	}
	return routes, nil
}

func (f *Functions) UpsertActivePort(ctx context.Context, token string, activePort controlbackend.ActivePort) error {
	normalized, canonical, err := canonicalizeKey(activePort.Key)
	if err != nil {
		return controlbackend.NewBackendError("convex.upsertActivePort", controlbackend.ErrorUnknown, "invalid route key", err)
	}
	if _, err := f.authz.RequireTokenMembership(ctx, token, normalized.OrgID); err != nil {
		return err
	}

	advertiser := strings.ToLower(strings.TrimSpace(activePort.Advertiser))
	if advertiser == "" {
		return controlbackend.NewBackendError("convex.upsertActivePort", controlbackend.ErrorUnknown, "advertiser is required", nil)
	}

	activePort.Key = normalized
	activePort.Advertiser = advertiser

	f.store.mu.Lock()
	defer f.store.mu.Unlock()
	f.store.activePorts[fmt.Sprintf("%s::%s", canonical, advertiser)] = activePort
	return nil
}

func (f *Functions) DeleteActivePort(ctx context.Context, token string, key controlbackend.RouteKey, advertiser string) error {
	normalized, canonical, err := canonicalizeKey(key)
	if err != nil {
		return controlbackend.NewBackendError("convex.deleteActivePort", controlbackend.ErrorUnknown, "invalid route key", err)
	}
	if _, err := f.authz.RequireTokenMembership(ctx, token, normalized.OrgID); err != nil {
		return err
	}

	advertiser = strings.ToLower(strings.TrimSpace(advertiser))
	if advertiser == "" {
		return controlbackend.NewBackendError("convex.deleteActivePort", controlbackend.ErrorUnknown, "advertiser is required", nil)
	}

	f.store.mu.Lock()
	defer f.store.mu.Unlock()
	delete(f.store.activePorts, fmt.Sprintf("%s::%s", canonical, advertiser))
	return nil
}

func (f *Functions) ListActivePorts(ctx context.Context, token string, scope controlbackend.SubscriptionScope) ([]controlbackend.ActivePort, error) {
	orgID := strings.ToLower(strings.TrimSpace(scope.OrgID))
	if _, err := f.authz.RequireTokenMembership(ctx, token, orgID); err != nil {
		return nil, err
	}

	networkID := strings.ToLower(strings.TrimSpace(scope.NetworkID))
	if networkID == "" {
		return nil, controlbackend.NewBackendError("convex.listActivePorts", controlbackend.ErrorUnknown, "network_id is required", nil)
	}
	nodeID := strings.ToLower(strings.TrimSpace(scope.NodeID))

	f.store.mu.RLock()
	defer f.store.mu.RUnlock()

	ports := make([]controlbackend.ActivePort, 0)
	for _, port := range f.store.activePorts {
		if port.Key.OrgID != orgID || port.Key.NetworkID != networkID {
			continue
		}
		if nodeID != "" && port.Key.ServerNodeID != nodeID {
			continue
		}
		ports = append(ports, port)
	}

	return ports, nil
}

func (f *Functions) RenewLease(ctx context.Context, token, orgID string, renewal controlbackend.LeaseRenewal) (controlbackend.Lease, error) {
	if _, err := f.authz.RequireTokenMembership(ctx, token, orgID); err != nil {
		return controlbackend.Lease{}, err
	}

	leaseID := strings.TrimSpace(renewal.LeaseID)
	if leaseID == "" {
		return controlbackend.Lease{}, controlbackend.NewBackendError("convex.renewLease", controlbackend.ErrorLeaseExpired, "lease_id is required", nil)
	}
	if renewal.TTLSecond <= 0 {
		return controlbackend.Lease{}, controlbackend.NewBackendError("convex.renewLease", controlbackend.ErrorLeaseExpired, "ttl_seconds must be positive", nil)
	}

	f.store.mu.Lock()
	defer f.store.mu.Unlock()

	lease := f.store.leases[leaseID]
	lease.LeaseID = leaseID
	lease.ExpiresAtMS += renewal.TTLSecond * 1000
	if lease.ExpiresAtMS == 0 {
		lease.ExpiresAtMS = renewal.TTLSecond * 1000
	}
	f.store.leases[leaseID] = lease

	return lease, nil
}

func canonicalizeKey(key controlbackend.RouteKey) (controlbackend.RouteKey, string, error) {
	normalized, err := controlbackend.NormalizeRouteKey(key)
	if err != nil {
		return controlbackend.RouteKey{}, "", err
	}

	canonical, err := controlbackend.CanonicalRouteKey(normalized)
	if err != nil {
		return controlbackend.RouteKey{}, "", err
	}

	return normalized, canonical, nil
}

func membershipKey(orgID, subject string) string {
	return strings.ToLower(strings.TrimSpace(orgID)) + "|" + strings.ToLower(strings.TrimSpace(subject))
}

func policyKey(subject, canonicalRoute string) string {
	return strings.ToLower(strings.TrimSpace(subject)) + "::" + canonicalRoute
}
