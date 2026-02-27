package convexclient

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestClientQueriesMutationsAndAuth(t *testing.T) {
	t.Parallel()

	transport := newFakeTransport()
	client := NewClient(transport)
	seedClientFixtures(t, transport)

	ctx := context.Background()

	identity, err := client.ValidateSession(ctx, "token_a")
	if err != nil {
		t.Fatalf("validate session failed: %v", err)
	}
	if identity.Subject != "subject_a" {
		t.Fatalf("unexpected subject: %s", identity.Subject)
	}

	key := RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}
	route, err := client.QueryMapping(ctx, "token_a", key)
	if err != nil {
		t.Fatalf("query mapping failed: %v", err)
	}
	if route.TargetID != "target_01" {
		t.Fatalf("unexpected target id: %s", route.TargetID)
	}

	policy, err := client.QueryPolicy(ctx, "token_a", key)
	if err != nil {
		t.Fatalf("query policy failed: %v", err)
	}
	if !policy.Allow {
		t.Fatalf("expected allow policy")
	}

	if err := client.UpsertActivePort(ctx, "token_a", ActivePort{Key: key, Advertiser: "node_01", LeaseID: "lease_01"}); err != nil {
		t.Fatalf("upsert active port failed: %v", err)
	}
	if err := client.UpsertActivePort(ctx, "token_a", ActivePort{Key: key, Advertiser: "node_01", LeaseID: "lease_01"}); err != nil {
		t.Fatalf("idempotent active port upsert failed: %v", err)
	}

	active, err := client.ListActivePorts(ctx, "token_a", SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("list active ports failed: %v", err)
	}
	if len(active) != 1 {
		t.Fatalf("expected one active port, got %d", len(active))
	}

	firstLease, err := client.RenewLease(ctx, "token_a", "org_01", LeaseRenewal{LeaseID: "lease_01", TTLSecond: 30})
	if err != nil {
		t.Fatalf("first lease renewal failed: %v", err)
	}
	secondLease, err := client.RenewLease(ctx, "token_a", "org_01", LeaseRenewal{LeaseID: "lease_01", TTLSecond: 30})
	if err != nil {
		t.Fatalf("second lease renewal failed: %v", err)
	}
	if secondLease.ExpiresAtMS <= firstLease.ExpiresAtMS {
		t.Fatalf("expected lease expiry to increase")
	}

	if err := client.PublishPolicyChange(ctx, "token_a", key); err != nil {
		t.Fatalf("publish policy change failed: %v", err)
	}
	if err := client.PublishTokenRevocation(ctx, "token_a", SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"}); err != nil {
		t.Fatalf("publish token revocation failed: %v", err)
	}
}

func TestClientSubscriptionReplayAndReconnect(t *testing.T) {
	t.Parallel()

	transport := newFakeTransport()
	client := NewClient(transport)
	seedClientFixtures(t, transport)

	key := RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}
	ctx := context.Background()

	if err := client.UpsertActivePort(ctx, "token_a", ActivePort{Key: key, Advertiser: "node_01"}); err != nil {
		t.Fatalf("seed event one failed: %v", err)
	}
	if err := client.PublishPolicyChange(ctx, "token_a", key); err != nil {
		t.Fatalf("seed event two failed: %v", err)
	}
	if err := client.PublishTokenRevocation(ctx, "token_a", SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"}); err != nil {
		t.Fatalf("seed event three failed: %v", err)
	}

	subCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := client.Subscribe(subCtx, "token_a", SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"}, "1")
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}

	replayOne := readEvent(t, stream)
	replayTwo := readEvent(t, stream)
	if replayOne.Version != "2" || replayOne.Topic != "policy.change" {
		t.Fatalf("unexpected first replay event: %+v", replayOne)
	}
	if replayTwo.Version != "3" || replayTwo.Topic != "token.revoke" {
		t.Fatalf("unexpected second replay event: %+v", replayTwo)
	}

	if err := client.DeleteActivePort(ctx, "token_a", key, "node_01"); err != nil {
		t.Fatalf("live event mutation failed: %v", err)
	}
	live := readEvent(t, stream)
	if live.Version != "4" || live.Topic != "active-port.delete" {
		t.Fatalf("unexpected live event: %+v", live)
	}
}

func TestClientMapsAuthError(t *testing.T) {
	t.Parallel()

	client := NewClient(newFakeTransport())
	_, err := client.ValidateSession(context.Background(), "bad-token")
	if err == nil {
		t.Fatalf("expected auth error")
	}

	clientErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected typed client error, got %T", err)
	}
	if clientErr.Code != ErrorAuthInvalidToken {
		t.Fatalf("expected %s, got %s", ErrorAuthInvalidToken, clientErr.Code)
	}
}

func TestParityChecklistMarkedComplete(t *testing.T) {
	t.Parallel()

	for _, item := range ParityChecklist() {
		if !item.Completed {
			t.Fatalf("parity item %q not complete", item.Name)
		}
	}
}

func readEvent(t *testing.T, stream <-chan Event) Event {
	t.Helper()
	select {
	case event := <-stream:
		return event
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for event")
		return Event{}
	}
}

func seedClientFixtures(t *testing.T, transport *fakeTransport) {
	t.Helper()
	transport.seedSession("token_a", Identity{OrgID: "org_01", Subject: "subject_a", NodeID: "node_01"})
	transport.seedMembership("org_01", "subject_a", true)

	key := RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}
	transport.seedRoute(RouteMapping{Key: key, TargetID: "target_01", LeaseID: "lease_01", IsEnabled: true})
	transport.seedPolicy("subject_a", key, Policy{Allow: true, Scope: "org"})
}

type fakeTransport struct {
	mu sync.Mutex

	sessions    map[string]Identity
	memberships map[string]bool
	routes      map[string]RouteMapping
	policies    map[string]Policy
	active      map[string]ActivePort
	leases      map[string]Lease
	events      []scopedEvent

	nextVersion   uint64
	nextSubID     uint64
	subscriptions map[uint64]subscription
}

type scopedEvent struct {
	scope SubscriptionScope
	event Event
}

type subscription struct {
	scope SubscriptionScope
	ch    chan Event
}

func newFakeTransport() *fakeTransport {
	return &fakeTransport{
		sessions:      map[string]Identity{},
		memberships:   map[string]bool{},
		routes:        map[string]RouteMapping{},
		policies:      map[string]Policy{},
		active:        map[string]ActivePort{},
		leases:        map[string]Lease{},
		events:        []scopedEvent{},
		subscriptions: map[uint64]subscription{},
	}
}

func (f *fakeTransport) Query(_ context.Context, name string, req any, resp any) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	switch name {
	case "auth.validateSession":
		request := req.(validateSessionRequest)
		identity, ok := f.sessions[strings.TrimSpace(request.Token)]
		if !ok {
			return NewError(ErrorAuthInvalidToken, "invalid token", nil)
		}
		*(resp.(*Identity)) = identity
		return nil
	case "mapping.get":
		request := req.(mappingRequest)
		if _, err := f.authorize(request.Token, request.Key.OrgID); err != nil {
			return err
		}
		canonical := canonicalRoute(request.Key)
		route, ok := f.routes[canonical]
		if !ok {
			return NewError(ErrorRouteNotFound, "route not found", nil)
		}
		*(resp.(*RouteMapping)) = route
		return nil
	case "mapping.listByNetwork":
		request := req.(listMappingRequest)
		if _, err := f.authorize(request.Token, request.OrgID); err != nil {
			return err
		}
		out := make([]RouteMapping, 0)
		for _, route := range f.routes {
			if route.Key.OrgID == request.OrgID && route.Key.NetworkID == request.NetworkID {
				out = append(out, route)
			}
		}
		*(resp.(*[]RouteMapping)) = out
		return nil
	case "policy.get":
		request := req.(mappingRequest)
		identity, err := f.authorize(request.Token, request.Key.OrgID)
		if err != nil {
			return err
		}
		canonical := canonicalRoute(request.Key)
		policy, ok := f.policies[policyKey(identity.Subject, canonical)]
		if !ok {
			policy = Policy{Allow: false, Scope: "default-deny"}
		}
		*(resp.(*Policy)) = policy
		return nil
	case "activePort.list":
		request := req.(listActivePortRequest)
		if _, err := f.authorize(request.Token, request.Scope.OrgID); err != nil {
			return err
		}
		out := make([]ActivePort, 0)
		for _, active := range f.active {
			if active.Key.OrgID != request.Scope.OrgID || active.Key.NetworkID != request.Scope.NetworkID {
				continue
			}
			if request.Scope.NodeID != "" && active.Key.ServerNodeID != request.Scope.NodeID {
				continue
			}
			out = append(out, active)
		}
		*(resp.(*[]ActivePort)) = out
		return nil
	default:
		return NewError(ErrorUnknown, "unsupported query", nil)
	}
}

func (f *fakeTransport) Mutation(_ context.Context, name string, req any, resp any) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	switch name {
	case "activePort.upsert":
		request := req.(activePortUpsertRequest)
		if _, err := f.authorize(request.Token, request.Port.Key.OrgID); err != nil {
			return err
		}
		f.active[activeKey(request.Port)] = request.Port
		f.appendEvent("active-port.upsert", SubscriptionScope{OrgID: request.Port.Key.OrgID, NetworkID: request.Port.Key.NetworkID, NodeID: request.Port.Key.ServerNodeID})
		return nil
	case "activePort.delete":
		request := req.(activePortDeleteRequest)
		if _, err := f.authorize(request.Token, request.Key.OrgID); err != nil {
			return err
		}
		delete(f.active, activeKey(ActivePort{Key: request.Key, Advertiser: request.Advertiser}))
		f.appendEvent("active-port.delete", SubscriptionScope{OrgID: request.Key.OrgID, NetworkID: request.Key.NetworkID, NodeID: request.Key.ServerNodeID})
		return nil
	case "lease.renew":
		request := req.(leaseRenewRequest)
		if _, err := f.authorize(request.Token, request.OrgID); err != nil {
			return err
		}
		if request.Renewal.TTLSecond <= 0 {
			return NewError(ErrorLeaseExpired, "ttl must be positive", nil)
		}
		lease := f.leases[request.Renewal.LeaseID]
		lease.LeaseID = request.Renewal.LeaseID
		lease.ExpiresAtMS += request.Renewal.TTLSecond * 1000
		if lease.ExpiresAtMS == 0 {
			lease.ExpiresAtMS = request.Renewal.TTLSecond * 1000
		}
		f.leases[request.Renewal.LeaseID] = lease
		if resp != nil {
			*(resp.(*Lease)) = lease
		}
		return nil
	case "policy.publishChange":
		request := req.(policyPublishRequest)
		if _, err := f.authorize(request.Token, request.Key.OrgID); err != nil {
			return err
		}
		f.appendEvent("policy.change", SubscriptionScope{OrgID: request.Key.OrgID, NetworkID: request.Key.NetworkID, NodeID: request.Key.ServerNodeID})
		return nil
	case "auth.publishTokenRevocation":
		request := req.(tokenRevocationPublishRequest)
		if _, err := f.authorize(request.Token, request.Scope.OrgID); err != nil {
			return err
		}
		f.appendEvent("token.revoke", request.Scope)
		return nil
	default:
		return NewError(ErrorUnknown, "unsupported mutation", nil)
	}
}

func (f *fakeTransport) Subscribe(_ context.Context, name string, req any) (<-chan Event, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if name != "events.subscribe" {
		return nil, NewError(ErrorUnknown, "unsupported subscription", nil)
	}

	request := req.(subscribeRequest)
	if _, err := f.authorize(request.Token, request.Scope.OrgID); err != nil {
		return nil, err
	}

	from, err := parseVersion(request.Cursor)
	if err != nil {
		return nil, NewError(ErrorUnknown, "invalid cursor", err)
	}

	history := make([]Event, 0)
	for _, entry := range f.events {
		version, ok := parseEventVersion(entry.event.Version)
		if !ok || version <= from {
			continue
		}
		if scopeMatches(request.Scope, entry.scope) {
			history = append(history, entry.event)
		}
	}

	ch := make(chan Event, len(history)+16)
	for _, event := range history {
		ch <- event
	}

	f.nextSubID++
	f.subscriptions[f.nextSubID] = subscription{scope: request.Scope, ch: ch}
	return ch, nil
}

func (f *fakeTransport) seedSession(token string, identity Identity) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sessions[token] = identity
}

func (f *fakeTransport) seedMembership(orgID, subject string, allowed bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.memberships[membershipKey(orgID, subject)] = allowed
}

func (f *fakeTransport) seedRoute(route RouteMapping) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.routes[canonicalRoute(route.Key)] = route
}

func (f *fakeTransport) seedPolicy(subject string, key RouteKey, policy Policy) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.policies[policyKey(subject, canonicalRoute(key))] = policy
}

func (f *fakeTransport) authorize(token, orgID string) (Identity, error) {
	identity, ok := f.sessions[strings.TrimSpace(token)]
	if !ok {
		return Identity{}, NewError(ErrorAuthInvalidToken, "invalid token", nil)
	}
	if identity.OrgID != orgID {
		return Identity{}, NewError(ErrorPolicyDenied, "cross-tenant access denied", nil)
	}
	if !f.memberships[membershipKey(orgID, identity.Subject)] {
		return Identity{}, NewError(ErrorPolicyDenied, "membership denied", nil)
	}
	return identity, nil
}

func (f *fakeTransport) appendEvent(topic string, scope SubscriptionScope) {
	f.nextVersion++
	event := Event{Topic: topic, Version: strconv.FormatUint(f.nextVersion, 10)}
	entry := scopedEvent{scope: scope, event: event}
	f.events = append(f.events, entry)
	for _, subscriber := range f.subscriptions {
		if scopeMatches(subscriber.scope, scope) {
			subscriber.ch <- event
		}
	}
}

func parseVersion(raw string) (uint64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	return strconv.ParseUint(raw, 10, 64)
}

func parseEventVersion(raw string) (uint64, bool) {
	value, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return 0, false
	}
	return value, true
}

func scopeMatches(want, have SubscriptionScope) bool {
	if want.OrgID != have.OrgID {
		return false
	}
	if have.NetworkID != "" && want.NetworkID != have.NetworkID {
		return false
	}
	if want.NodeID != "" && have.NodeID != "" && want.NodeID != have.NodeID {
		return false
	}
	return true
}

func membershipKey(orgID, subject string) string {
	return strings.TrimSpace(orgID) + "|" + strings.TrimSpace(subject)
}

func policyKey(subject, route string) string {
	return strings.TrimSpace(subject) + "::" + route
}

func canonicalRoute(key RouteKey) string {
	return fmt.Sprintf("%s/%s/%s/%d", strings.TrimSpace(key.OrgID), strings.TrimSpace(key.NetworkID), strings.TrimSpace(key.ServerNodeID), key.RemotePort)
}

func activeKey(port ActivePort) string {
	return canonicalRoute(port.Key) + "::" + strings.TrimSpace(port.Advertiser)
}
