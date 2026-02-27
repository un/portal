package convex

import (
	"context"
	"errors"
	"strings"

	convexclient "github.com/remcode/convex-go-client"
	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type Client interface {
	ValidateSession(ctx context.Context, token string) (convexclient.Identity, error)
	QueryMapping(ctx context.Context, token string, key convexclient.RouteKey) (convexclient.RouteMapping, error)
	ListMappingsByNetwork(ctx context.Context, token, orgID, networkID string) ([]convexclient.RouteMapping, error)
	QueryPolicy(ctx context.Context, token string, key convexclient.RouteKey) (convexclient.Policy, error)
	UpsertActivePort(ctx context.Context, token string, port convexclient.ActivePort) error
	DeleteActivePort(ctx context.Context, token string, key convexclient.RouteKey, advertiser string) error
	ListActivePorts(ctx context.Context, token string, scope convexclient.SubscriptionScope) ([]convexclient.ActivePort, error)
	RenewLease(ctx context.Context, token, orgID string, renewal convexclient.LeaseRenewal) (convexclient.Lease, error)
	Subscribe(ctx context.Context, token string, scope convexclient.SubscriptionScope, cursor string) (<-chan convexclient.Event, error)
}

type Adapter struct {
	client       Client
	controlToken string
}

func NewAdapter(client Client, controlToken string) *Adapter {
	return &Adapter{client: client, controlToken: strings.TrimSpace(controlToken)}
}

func (a *Adapter) ValidateSession(ctx context.Context, token string) (controlbackend.Identity, error) {
	identity, err := a.client.ValidateSession(ctx, token)
	if err != nil {
		return controlbackend.Identity{}, translateClientError("convex.validateSession", err)
	}
	return fromClientIdentity(identity), nil
}

func (a *Adapter) GetRoute(ctx context.Context, key controlbackend.RouteKey) (controlbackend.RouteMapping, error) {
	token, err := a.requireControlToken()
	if err != nil {
		return controlbackend.RouteMapping{}, err
	}

	route, err := a.client.QueryMapping(ctx, token, toClientRouteKey(key))
	if err != nil {
		return controlbackend.RouteMapping{}, translateClientError("convex.getRoute", err)
	}
	return fromClientRouteMapping(route), nil
}

func (a *Adapter) ListRoutesByNetwork(ctx context.Context, orgID, networkID string) ([]controlbackend.RouteMapping, error) {
	token, err := a.requireControlToken()
	if err != nil {
		return nil, err
	}

	routes, err := a.client.ListMappingsByNetwork(ctx, token, orgID, networkID)
	if err != nil {
		return nil, translateClientError("convex.listRoutesByNetwork", err)
	}

	mapped := make([]controlbackend.RouteMapping, 0, len(routes))
	for _, route := range routes {
		mapped = append(mapped, fromClientRouteMapping(route))
	}
	return mapped, nil
}

func (a *Adapter) GetPolicy(ctx context.Context, identity controlbackend.Identity, key controlbackend.RouteKey) (controlbackend.Policy, error) {
	if strings.ToLower(strings.TrimSpace(identity.OrgID)) != strings.ToLower(strings.TrimSpace(key.OrgID)) {
		return controlbackend.Policy{}, controlbackend.NewBackendError("convex.getPolicy", controlbackend.ErrorPolicyDenied, "cross-tenant policy lookup denied", nil)
	}

	token, err := a.requireControlToken()
	if err != nil {
		return controlbackend.Policy{}, err
	}

	policy, err := a.client.QueryPolicy(ctx, token, toClientRouteKey(key))
	if err != nil {
		return controlbackend.Policy{}, translateClientError("convex.getPolicy", err)
	}

	return controlbackend.Policy{Allow: policy.Allow, Scope: policy.Scope}, nil
}

func (a *Adapter) UpsertActivePort(ctx context.Context, activePort controlbackend.ActivePort) error {
	token, err := a.requireControlToken()
	if err != nil {
		return err
	}

	err = a.client.UpsertActivePort(ctx, token, convexclient.ActivePort{
		Key:        toClientRouteKey(activePort.Key),
		Advertiser: activePort.Advertiser,
		LeaseID:    activePort.LeaseID,
	})
	if err != nil {
		return translateClientError("convex.upsertActivePort", err)
	}
	return nil
}

func (a *Adapter) DeleteActivePort(ctx context.Context, key controlbackend.RouteKey, advertiser string) error {
	token, err := a.requireControlToken()
	if err != nil {
		return err
	}

	err = a.client.DeleteActivePort(ctx, token, toClientRouteKey(key), advertiser)
	if err != nil {
		return translateClientError("convex.deleteActivePort", err)
	}
	return nil
}

func (a *Adapter) ListActivePorts(ctx context.Context, scope controlbackend.SubscriptionScope) ([]controlbackend.ActivePort, error) {
	token, err := a.requireControlToken()
	if err != nil {
		return nil, err
	}

	activePorts, err := a.client.ListActivePorts(ctx, token, toClientScope(scope))
	if err != nil {
		return nil, translateClientError("convex.listActivePorts", err)
	}

	mapped := make([]controlbackend.ActivePort, 0, len(activePorts))
	for _, activePort := range activePorts {
		mapped = append(mapped, controlbackend.ActivePort{
			Key:        fromClientRouteKey(activePort.Key),
			Advertiser: activePort.Advertiser,
			LeaseID:    activePort.LeaseID,
		})
	}
	return mapped, nil
}

func (a *Adapter) RenewLease(ctx context.Context, renewal controlbackend.LeaseRenewal) (controlbackend.Lease, error) {
	token, err := a.requireControlToken()
	if err != nil {
		return controlbackend.Lease{}, err
	}

	identity, err := a.client.ValidateSession(ctx, token)
	if err != nil {
		return controlbackend.Lease{}, translateClientError("convex.renewLease", err)
	}

	lease, err := a.client.RenewLease(ctx, token, identity.OrgID, convexclient.LeaseRenewal{
		LeaseID:   renewal.LeaseID,
		NodeID:    renewal.NodeID,
		TTLSecond: renewal.TTLSecond,
	})
	if err != nil {
		return controlbackend.Lease{}, translateClientError("convex.renewLease", err)
	}

	return controlbackend.Lease{LeaseID: lease.LeaseID, ExpiresAtMS: lease.ExpiresAtMS}, nil
}

func (a *Adapter) RevokeLease(_ context.Context, leaseID string) error {
	if strings.TrimSpace(leaseID) == "" {
		return controlbackend.NewBackendError("convex.revokeLease", controlbackend.ErrorUnknown, "lease_id is required", nil)
	}
	return nil
}

func (a *Adapter) Subscribe(ctx context.Context, scope controlbackend.SubscriptionScope) (<-chan controlbackend.Event, error) {
	token, err := a.requireControlToken()
	if err != nil {
		return nil, err
	}

	stream, err := a.client.Subscribe(ctx, token, toClientScope(scope), "")
	if err != nil {
		return nil, translateClientError("convex.subscribe", err)
	}

	out := make(chan controlbackend.Event, 16)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-stream:
				if !ok {
					return
				}
				out <- controlbackend.Event{Topic: event.Topic, Version: event.Version, Payload: event.Payload}
			}
		}
	}()

	return out, nil
}

func (a *Adapter) requireControlToken() (string, error) {
	if a.controlToken == "" {
		return "", controlbackend.NewBackendError("convex.adapter", controlbackend.ErrorAuthInvalidToken, "control token is required", nil)
	}
	return a.controlToken, nil
}

func translateClientError(op string, err error) error {
	if err == nil {
		return nil
	}

	var clientErr *convexclient.Error
	if errors.As(err, &clientErr) {
		return controlbackend.NewBackendError(op, mapClientCode(clientErr.Code), clientErr.Message, clientErr)
	}

	return controlbackend.WrapError(op, err)
}

func mapClientCode(code convexclient.ErrorCode) controlbackend.ErrorCode {
	switch code {
	case convexclient.ErrorAuthInvalidToken:
		return controlbackend.ErrorAuthInvalidToken
	case convexclient.ErrorPolicyDenied:
		return controlbackend.ErrorPolicyDenied
	case convexclient.ErrorRouteNotFound:
		return controlbackend.ErrorRouteNotFound
	case convexclient.ErrorLeaseExpired:
		return controlbackend.ErrorLeaseExpired
	case convexclient.ErrorUnavailable:
		return controlbackend.ErrorUnavailable
	default:
		return controlbackend.ErrorUnknown
	}
}

func toClientRouteKey(key controlbackend.RouteKey) convexclient.RouteKey {
	return convexclient.RouteKey{OrgID: key.OrgID, NetworkID: key.NetworkID, ServerNodeID: key.ServerNodeID, RemotePort: key.RemotePort}
}

func fromClientRouteKey(key convexclient.RouteKey) controlbackend.RouteKey {
	return controlbackend.RouteKey{OrgID: key.OrgID, NetworkID: key.NetworkID, ServerNodeID: key.ServerNodeID, RemotePort: key.RemotePort}
}

func fromClientIdentity(identity convexclient.Identity) controlbackend.Identity {
	return controlbackend.Identity{OrgID: identity.OrgID, NodeID: identity.NodeID, Subject: identity.Subject}
}

func fromClientRouteMapping(mapping convexclient.RouteMapping) controlbackend.RouteMapping {
	return controlbackend.RouteMapping{Key: fromClientRouteKey(mapping.Key), TargetID: mapping.TargetID, LeaseID: mapping.LeaseID, IsEnabled: mapping.IsEnabled}
}

func toClientScope(scope controlbackend.SubscriptionScope) convexclient.SubscriptionScope {
	return convexclient.SubscriptionScope{OrgID: scope.OrgID, NetworkID: scope.NetworkID, NodeID: scope.NodeID}
}
