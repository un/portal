package controlbackend

import "context"

type staticBackend struct{}

func (staticBackend) ValidateSession(context.Context, string) (Identity, error) {
	return Identity{OrgID: "org_01", NodeID: "node_01", Subject: "agent"}, nil
}

func (staticBackend) GetRoute(context.Context, RouteKey) (RouteMapping, error) {
	return RouteMapping{IsEnabled: true}, nil
}

func (staticBackend) ListRoutesByNetwork(context.Context, string, string) ([]RouteMapping, error) {
	return []RouteMapping{}, nil
}

func (staticBackend) GetPolicy(context.Context, Identity, RouteKey) (Policy, error) {
	return Policy{Allow: true, Scope: "network"}, nil
}

func (staticBackend) UpsertActivePort(context.Context, ActivePort) error {
	return nil
}

func (staticBackend) DeleteActivePort(context.Context, RouteKey, string) error {
	return nil
}

func (staticBackend) ListActivePorts(context.Context, SubscriptionScope) ([]ActivePort, error) {
	return []ActivePort{}, nil
}

func (staticBackend) RenewLease(context.Context, LeaseRenewal) (Lease, error) {
	return Lease{}, nil
}

func (staticBackend) RevokeLease(context.Context, string) error {
	return nil
}

func (staticBackend) Subscribe(context.Context, SubscriptionScope) (<-chan Event, error) {
	events := make(chan Event)
	close(events)
	return events, nil
}

func ExampleControlBackend() {
	ctx := context.Background()
	backend := staticBackend{}
	var _ ControlBackend = backend

	identity, _ := backend.ValidateSession(ctx, "session_token")
	_, _ = backend.GetRoute(ctx, RouteKey{
		OrgID:        identity.OrgID,
		NetworkID:    "net_01",
		ServerNodeID: "node_01",
		RemotePort:   3000,
	})
	_, _ = backend.ListActivePorts(ctx, SubscriptionScope{OrgID: identity.OrgID, NetworkID: "net_01"})
}
