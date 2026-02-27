package convex

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	convexgo "github.com/get-convex/convex-go/convex"
	controlbackend "github.com/un/portal/packages/control-backend"
)

type ConvexClient interface {
	Query(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error)
	Mutation(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error)
	Subscribe(ctx context.Context, name string, args map[string]any) (*convexgo.QuerySubscription, error)
}

type Adapter struct {
	client       ConvexClient
	controlToken string
}

func NewAdapter(client ConvexClient, controlToken string) *Adapter {
	return &Adapter{client: client, controlToken: strings.TrimSpace(controlToken)}
}

func (a *Adapter) ValidateSession(ctx context.Context, token string) (controlbackend.Identity, error) {
	var identity identityDTO
	if err := a.query(ctx, "convex.validateSession", "auth.validateSession", validateSessionRequestDTO{Token: token}, &identity); err != nil {
		return controlbackend.Identity{}, err
	}
	return fromIdentityDTO(identity), nil
}

func (a *Adapter) GetRoute(ctx context.Context, key controlbackend.RouteKey) (controlbackend.RouteMapping, error) {
	token, err := a.requireControlToken()
	if err != nil {
		return controlbackend.RouteMapping{}, err
	}

	var route routeMappingDTO
	err = a.query(ctx, "convex.getRoute", "mapping.get", mappingRequestDTO{Token: token, Key: toRouteKeyDTO(key)}, &route)
	if err != nil {
		return controlbackend.RouteMapping{}, err
	}
	return fromRouteMappingDTO(route), nil
}

func (a *Adapter) ListRoutesByNetwork(ctx context.Context, orgID, networkID string) ([]controlbackend.RouteMapping, error) {
	token, err := a.requireControlToken()
	if err != nil {
		return nil, err
	}

	var routes []routeMappingDTO
	err = a.query(ctx, "convex.listRoutesByNetwork", "mapping.listByNetwork", listMappingRequestDTO{Token: token, OrgID: orgID, NetworkID: networkID}, &routes)
	if err != nil {
		return nil, err
	}

	mapped := make([]controlbackend.RouteMapping, 0, len(routes))
	for _, route := range routes {
		mapped = append(mapped, fromRouteMappingDTO(route))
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

	var policy policyDTO
	err = a.query(ctx, "convex.getPolicy", "policy.get", mappingRequestDTO{Token: token, Key: toRouteKeyDTO(key)}, &policy)
	if err != nil {
		return controlbackend.Policy{}, err
	}

	return fromPolicyDTO(policy), nil
}

func (a *Adapter) UpsertActivePort(ctx context.Context, activePort controlbackend.ActivePort) error {
	token, err := a.requireControlToken()
	if err != nil {
		return err
	}

	return a.mutate(ctx, "convex.upsertActivePort", "activePort.upsert", activePortUpsertRequestDTO{Token: token, Port: toActivePortDTO(activePort)}, nil)
}

func (a *Adapter) DeleteActivePort(ctx context.Context, key controlbackend.RouteKey, advertiser string) error {
	token, err := a.requireControlToken()
	if err != nil {
		return err
	}

	return a.mutate(ctx, "convex.deleteActivePort", "activePort.delete", activePortDeleteRequestDTO{Token: token, Key: toRouteKeyDTO(key), Advertiser: advertiser}, nil)
}

func (a *Adapter) ListActivePorts(ctx context.Context, scope controlbackend.SubscriptionScope) ([]controlbackend.ActivePort, error) {
	token, err := a.requireControlToken()
	if err != nil {
		return nil, err
	}

	var activePorts []activePortDTO
	err = a.query(ctx, "convex.listActivePorts", "activePort.list", listActivePortRequestDTO{Token: token, Scope: toScopeDTO(scope)}, &activePorts)
	if err != nil {
		return nil, err
	}

	mapped := make([]controlbackend.ActivePort, 0, len(activePorts))
	for _, activePort := range activePorts {
		mapped = append(mapped, fromActivePortDTO(activePort))
	}
	return mapped, nil
}

func (a *Adapter) RenewLease(ctx context.Context, renewal controlbackend.LeaseRenewal) (controlbackend.Lease, error) {
	token, err := a.requireControlToken()
	if err != nil {
		return controlbackend.Lease{}, err
	}

	identity, err := a.ValidateSession(ctx, token)
	if err != nil {
		return controlbackend.Lease{}, err
	}

	var lease leaseDTO
	err = a.mutate(ctx, "convex.renewLease", "lease.renew", leaseRenewRequestDTO{Token: token, OrgID: identity.OrgID, Renewal: toLeaseRenewalDTO(renewal)}, &lease)
	if err != nil {
		return controlbackend.Lease{}, err
	}

	return fromLeaseDTO(lease), nil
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

	subscription, err := a.openSubscription(ctx, token, toScopeDTO(scope), "")
	if err != nil {
		return nil, translateConvexError("convex.subscribe", err)
	}

	out := make(chan controlbackend.Event, 16)
	go a.forwardWithReconnect(ctx, token, toScopeDTO(scope), subscription, out)
	return out, nil
}

func (a *Adapter) requireControlToken() (string, error) {
	if a.controlToken == "" {
		return "", controlbackend.NewBackendError("convex.adapter", controlbackend.ErrorAuthInvalidToken, "control token is required", nil)
	}
	return a.controlToken, nil
}

func (a *Adapter) query(ctx context.Context, op, name string, request any, out any) error {
	args, err := toArgs(request)
	if err != nil {
		return controlbackend.NewBackendError(op, controlbackend.ErrorUnknown, "invalid request payload", err)
	}

	result, err := a.client.Query(ctx, name, args)
	if err != nil {
		return translateConvexError(op, err)
	}

	value, err := result.Unwrap()
	if err != nil {
		return translateConvexError(op, err)
	}

	if err := decodeValue(value, out); err != nil {
		return controlbackend.NewBackendError(op, controlbackend.ErrorUnknown, "invalid response payload", err)
	}

	return nil
}

func (a *Adapter) mutate(ctx context.Context, op, name string, request any, out any) error {
	args, err := toArgs(request)
	if err != nil {
		return controlbackend.NewBackendError(op, controlbackend.ErrorUnknown, "invalid mutation payload", err)
	}

	result, err := a.client.Mutation(ctx, name, args)
	if err != nil {
		return translateConvexError(op, err)
	}

	if out == nil {
		return nil
	}

	value, err := result.Unwrap()
	if err != nil {
		return translateConvexError(op, err)
	}

	if err := decodeValue(value, out); err != nil {
		return controlbackend.NewBackendError(op, controlbackend.ErrorUnknown, "invalid mutation response payload", err)
	}

	return nil
}

func (a *Adapter) openSubscription(ctx context.Context, token string, scope subscriptionScopeDTO, cursor string) (*convexgo.QuerySubscription, error) {
	args, err := toArgs(subscribeRequestDTO{Token: token, Scope: scope, Cursor: cursor})
	if err != nil {
		return nil, err
	}
	return a.client.Subscribe(ctx, "events.subscribe", args)
}

func (a *Adapter) forwardWithReconnect(ctx context.Context, token string, scope subscriptionScopeDTO, sub *convexgo.QuerySubscription, out chan<- controlbackend.Event) {
	defer close(out)

	cursor := ""
	current := sub
	for {
		closed := false
		for {
			select {
			case <-ctx.Done():
				current.Close()
				return
			case update, ok := <-current.Updates():
				if !ok {
					closed = true
					break
				}
				event, ok := decodeEvent(update)
				if !ok {
					continue
				}
				if !versionGreater(event.Version, cursor) {
					continue
				}
				cursor = event.Version
				select {
				case out <- event:
				case <-ctx.Done():
					current.Close()
					return
				}
			}
			if closed {
				break
			}
		}

		if ctx.Err() != nil {
			current.Close()
			return
		}

		next, err := a.reconnectSubscription(ctx, token, scope, cursor)
		if err != nil {
			return
		}
		current = next
	}
}

func (a *Adapter) reconnectSubscription(ctx context.Context, token string, scope subscriptionScopeDTO, cursor string) (*convexgo.QuerySubscription, error) {
	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		next, err := a.openSubscription(ctx, token, scope, cursor)
		if err == nil {
			return next, nil
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func decodeEvent(value convexgo.Value) (controlbackend.Event, bool) {
	var event eventDTO
	if err := decodeValue(value, &event); err != nil {
		return controlbackend.Event{}, false
	}

	payload := []byte(nil)
	if strings.TrimSpace(event.PayloadBase64) != "" {
		decoded, err := base64.StdEncoding.DecodeString(event.PayloadBase64)
		if err != nil {
			return controlbackend.Event{}, false
		}
		payload = decoded
	}

	return controlbackend.Event{Topic: event.Topic, Version: event.Version, Payload: payload}, true
}

func versionGreater(version, cursor string) bool {
	current, err := strconv.ParseUint(strings.TrimSpace(version), 10, 64)
	if err != nil {
		return false
	}
	if strings.TrimSpace(cursor) == "" {
		return true
	}
	prior, err := strconv.ParseUint(strings.TrimSpace(cursor), 10, 64)
	if err != nil {
		return true
	}
	return current > prior
}

func toArgs(value any) (map[string]any, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}

	args := map[string]any{}
	if err := json.Unmarshal(encoded, &args); err != nil {
		return nil, err
	}
	return args, nil
}

func decodeValue(value convexgo.Value, out any) error {
	return decodeRaw(value.Raw(), out)
}

func decodeRaw(raw any, out any) error {
	encoded, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, out)
}
