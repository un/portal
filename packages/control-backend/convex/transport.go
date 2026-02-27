package convex

import (
	"context"

	convexclient "github.com/remcode/convex-go-client"
)

type FunctionsTransport struct {
	functions *Functions
}

func NewFunctionsTransport(functions *Functions) *FunctionsTransport {
	return &FunctionsTransport{functions: functions}
}

func (t *FunctionsTransport) Query(ctx context.Context, name string, req any, resp any) error {
	switch name {
	case "auth.validateSession":
		request := req.(convexclient.ValidateSessionRequest)
		identity, err := t.functions.store.ValidateSession(ctx, request.Token)
		if err != nil {
			return toClientErr(err)
		}
		response := resp.(*convexclient.Identity)
		*response = convexclient.Identity{OrgID: identity.OrgID, NodeID: identity.NodeID, Subject: identity.Subject}
		return nil
	case "mapping.get":
		request := req.(convexclient.MappingRequest)
		mapping, err := t.functions.QueryMapping(ctx, request.Token, fromClientRouteKey(request.Key))
		if err != nil {
			return toClientErr(err)
		}
		response := resp.(*convexclient.RouteMapping)
		*response = convexclient.RouteMapping{Key: toClientRouteKey(mapping.Key), TargetID: mapping.TargetID, LeaseID: mapping.LeaseID, IsEnabled: mapping.IsEnabled}
		return nil
	case "mapping.listByNetwork":
		request := req.(convexclient.ListMappingRequest)
		routes, err := t.functions.ListMappingsByNetwork(ctx, request.Token, request.OrgID, request.NetworkID)
		if err != nil {
			return toClientErr(err)
		}
		response := resp.(*[]convexclient.RouteMapping)
		mapped := make([]convexclient.RouteMapping, 0, len(routes))
		for _, route := range routes {
			mapped = append(mapped, convexclient.RouteMapping{Key: toClientRouteKey(route.Key), TargetID: route.TargetID, LeaseID: route.LeaseID, IsEnabled: route.IsEnabled})
		}
		*response = mapped
		return nil
	case "policy.get":
		request := req.(convexclient.MappingRequest)
		policy, err := t.functions.QueryPolicy(ctx, request.Token, fromClientRouteKey(request.Key))
		if err != nil {
			return toClientErr(err)
		}
		response := resp.(*convexclient.Policy)
		*response = convexclient.Policy{Allow: policy.Allow, Scope: policy.Scope}
		return nil
	case "activePort.list":
		request := req.(convexclient.ListActivePortRequest)
		activePorts, err := t.functions.ListActivePorts(ctx, request.Token, toBackendScope(request.Scope))
		if err != nil {
			return toClientErr(err)
		}
		response := resp.(*[]convexclient.ActivePort)
		mapped := make([]convexclient.ActivePort, 0, len(activePorts))
		for _, activePort := range activePorts {
			mapped = append(mapped, convexclient.ActivePort{Key: toClientRouteKey(activePort.Key), Advertiser: activePort.Advertiser, LeaseID: activePort.LeaseID})
		}
		*response = mapped
		return nil
	default:
		return convexclient.NewError(convexclient.ErrorUnknown, "unsupported query", nil)
	}
}

func (t *FunctionsTransport) Mutation(ctx context.Context, name string, req any, resp any) error {
	switch name {
	case "activePort.upsert":
		request := req.(convexclient.ActivePortUpsertRequest)
		err := t.functions.UpsertActivePort(ctx, request.Token, toBackendActivePort(request.Port))
		return toClientErr(err)
	case "activePort.delete":
		request := req.(convexclient.ActivePortDeleteRequest)
		err := t.functions.DeleteActivePort(ctx, request.Token, fromClientRouteKey(request.Key), request.Advertiser)
		return toClientErr(err)
	case "lease.renew":
		request := req.(convexclient.LeaseRenewRequest)
		lease, err := t.functions.RenewLease(ctx, request.Token, request.OrgID, toBackendLeaseRenewal(request.Renewal))
		if err != nil {
			return toClientErr(err)
		}
		if resp != nil {
			response := resp.(*convexclient.Lease)
			*response = convexclient.Lease{LeaseID: lease.LeaseID, ExpiresAtMS: lease.ExpiresAtMS}
		}
		return nil
	case "policy.publishChange":
		request := req.(convexclient.PolicyPublishRequest)
		err := t.functions.PublishPolicyChange(ctx, request.Token, fromClientRouteKey(request.Key))
		return toClientErr(err)
	case "auth.publishTokenRevocation":
		request := req.(convexclient.TokenRevocationPublishRequest)
		err := t.functions.PublishTokenRevocation(ctx, request.Token, toBackendScope(request.Scope))
		return toClientErr(err)
	default:
		return convexclient.NewError(convexclient.ErrorUnknown, "unsupported mutation", nil)
	}
}

func (t *FunctionsTransport) Subscribe(ctx context.Context, name string, req any) (<-chan convexclient.Event, error) {
	if name != "events.subscribe" {
		return nil, convexclient.NewError(convexclient.ErrorUnknown, "unsupported subscription", nil)
	}

	request := req.(convexclient.SubscribeRequest)
	stream, err := t.functions.Subscribe(ctx, request.Token, toBackendScope(request.Scope), request.Cursor)
	if err != nil {
		return nil, toClientErr(err)
	}

	out := make(chan convexclient.Event, 16)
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
				out <- convexclient.Event{Topic: event.Topic, Version: event.Version, Payload: event.Payload}
			}
		}
	}()

	return out, nil
}
