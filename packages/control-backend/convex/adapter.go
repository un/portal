package convex

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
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
	options      AdapterOptions
}

func NewAdapter(client ConvexClient, controlToken string) *Adapter {
	return NewAdapterWithOptions(client, controlToken, AdapterOptions{})
}

func NewAdapterWithOptions(client ConvexClient, controlToken string, options AdapterOptions) *Adapter {
	return &Adapter{client: client, controlToken: strings.TrimSpace(controlToken), options: normalizeAdapterOptions(options)}
}

func (a *Adapter) ValidateSession(ctx context.Context, token string) (controlbackend.Identity, error) {
	return a.validateSession(ctx, token, a.options.Timeouts.Query)
}

func (a *Adapter) Health(ctx context.Context) (controlbackend.HealthStatus, error) {
	token, err := a.requireControlToken()
	if err != nil {
		status := controlbackend.HealthStatus{Code: controlbackend.ErrorAuthInvalidToken}
		return status, err
	}

	return controlbackend.ProbeHealth(ctx, authValidatorFunc(func(validateCtx context.Context, token string) (controlbackend.Identity, error) {
		return a.validateSession(validateCtx, token, a.options.Timeouts.Health)
	}), token)
}

func (a *Adapter) validateSession(ctx context.Context, token string, timeout time.Duration) (controlbackend.Identity, error) {
	var identity identityDTO
	if err := a.query(ctx, timeout, "convex.validateSession", "auth.validateSession", validateSessionRequestDTO{Token: token}, &identity); err != nil {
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
	err = a.query(ctx, a.options.Timeouts.Query, "convex.getRoute", "mapping.get", mappingRequestDTO{Token: token, Key: toRouteKeyDTO(key)}, &route)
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
	err = a.query(ctx, a.options.Timeouts.Query, "convex.listRoutesByNetwork", "mapping.listByNetwork", listMappingRequestDTO{Token: token, OrgID: orgID, NetworkID: networkID}, &routes)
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
	err = a.query(ctx, a.options.Timeouts.Query, "convex.getPolicy", "policy.get", mappingRequestDTO{Token: token, Key: toRouteKeyDTO(key)}, &policy)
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

	return a.mutate(ctx, a.options.Timeouts.Mutation, "convex.upsertActivePort", "activePort.upsert", activePortUpsertRequestDTO{Token: token, Port: toActivePortDTO(activePort)}, nil)
}

func (a *Adapter) DeleteActivePort(ctx context.Context, key controlbackend.RouteKey, advertiser string) error {
	token, err := a.requireControlToken()
	if err != nil {
		return err
	}

	return a.mutate(ctx, a.options.Timeouts.Mutation, "convex.deleteActivePort", "activePort.delete", activePortDeleteRequestDTO{Token: token, Key: toRouteKeyDTO(key), Advertiser: advertiser}, nil)
}

func (a *Adapter) ListActivePorts(ctx context.Context, scope controlbackend.SubscriptionScope) ([]controlbackend.ActivePort, error) {
	token, err := a.requireControlToken()
	if err != nil {
		return nil, err
	}

	var activePorts []activePortDTO
	err = a.query(ctx, a.options.Timeouts.Query, "convex.listActivePorts", "activePort.list", listActivePortRequestDTO{Token: token, Scope: toScopeDTO(scope)}, &activePorts)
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
	err = a.mutate(ctx, a.options.Timeouts.Mutation, "convex.renewLease", "lease.renew", leaseRenewRequestDTO{Token: token, OrgID: identity.OrgID, Renewal: toLeaseRenewalDTO(renewal)}, &lease)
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

	a.emitSubscription(SubscriptionTelemetry{State: "connecting"})
	subscription, err := a.openSubscription(ctx, token, toScopeDTO(scope), "")
	if err != nil {
		wrapped := translateConvexError("convex.subscribe", err)
		a.emitSubscription(SubscriptionTelemetry{State: "connect_failed", Code: backendCodeFromError(wrapped)})
		return nil, wrapped
	}
	a.emitSubscription(SubscriptionTelemetry{State: "connected"})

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

func (a *Adapter) query(ctx context.Context, timeout time.Duration, op, name string, request any, out any) (err error) {
	start := time.Now()
	defer func() {
		a.emitOperation(OperationTelemetry{
			Operation: op,
			Kind:      "query",
			Duration:  time.Since(start),
			Outcome:   telemetryOutcome(err),
			Code:      backendCodeFromError(err),
		})
	}()

	args, err := toArgs(request)
	if err != nil {
		return controlbackend.NewBackendError(op, controlbackend.ErrorUnknown, "invalid request payload", err)
	}

	callCtx, cancel := withTimeout(ctx, timeout)
	defer cancel()

	result, err := a.client.Query(callCtx, name, args)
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

func (a *Adapter) mutate(ctx context.Context, timeout time.Duration, op, name string, request any, out any) (err error) {
	start := time.Now()
	defer func() {
		a.emitOperation(OperationTelemetry{
			Operation: op,
			Kind:      "mutation",
			Duration:  time.Since(start),
			Outcome:   telemetryOutcome(err),
			Code:      backendCodeFromError(err),
		})
	}()

	args, err := toArgs(request)
	if err != nil {
		return controlbackend.NewBackendError(op, controlbackend.ErrorUnknown, "invalid mutation payload", err)
	}

	callCtx, cancel := withTimeout(ctx, timeout)
	defer cancel()

	result, err := a.client.Mutation(callCtx, name, args)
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

	callCtx, cancel := withTimeout(ctx, a.options.Timeouts.SubscriptionOpen)
	defer cancel()

	return a.client.Subscribe(callCtx, "events.subscribe", args)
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
				a.emitSubscription(SubscriptionTelemetry{State: "closed", Cursor: cursor})
				current.Close()
				return
			case update, ok := <-current.Updates():
				if !ok {
					closed = true
					a.emitSubscription(SubscriptionTelemetry{State: "disconnected", Cursor: cursor})
					current.Close()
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
			a.emitSubscription(SubscriptionTelemetry{State: "closed", Cursor: cursor})
			current.Close()
			return
		}

		next, err := a.reconnectSubscription(ctx, token, scope, cursor)
		if err != nil {
			a.emitSubscription(SubscriptionTelemetry{State: "closed", Cursor: cursor, Code: backendCodeFromError(err)})
			return
		}
		current = next
		a.emitSubscription(SubscriptionTelemetry{State: "reconnected", Cursor: cursor})
	}
}

func (a *Adapter) reconnectSubscription(ctx context.Context, token string, scope subscriptionScopeDTO, cursor string) (*convexgo.QuerySubscription, error) {
	for attempt := 1; attempt <= a.options.Reconnect.MaxAttempts; attempt++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		next, err := a.openSubscription(ctx, token, scope, cursor)
		if err == nil {
			return next, nil
		}

		wrapped := translateConvexError("convex.subscribe", err)
		if attempt >= a.options.Reconnect.MaxAttempts {
			return nil, controlbackend.NewBackendError("convex.subscribe", controlbackend.ErrorUnavailable, "subscription reconnect retries exhausted", wrapped)
		}

		delay := backoffDelay(a.options.Reconnect, attempt, a.options.randFloat64)
		a.emitRetry(RetryTelemetry{Operation: "convex.subscribe", Attempt: attempt, Delay: delay, Code: backendCodeFromError(wrapped)})
		a.emitSubscription(SubscriptionTelemetry{State: "reconnecting", Cursor: cursor, Attempt: attempt, Code: backendCodeFromError(wrapped)})

		if err := a.options.sleep(ctx, delay); err != nil {
			return nil, err
		}
	}

	return nil, controlbackend.NewBackendError("convex.subscribe", controlbackend.ErrorUnavailable, "subscription reconnect retries exhausted", nil)
}

type authValidatorFunc func(ctx context.Context, token string) (controlbackend.Identity, error)

func (f authValidatorFunc) ValidateSession(ctx context.Context, token string) (controlbackend.Identity, error) {
	return f(ctx, token)
}

func withTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, timeout)
}

func backendCodeFromError(err error) controlbackend.ErrorCode {
	if err == nil {
		return ""
	}
	var backendErr *controlbackend.BackendError
	if errors.As(err, &backendErr) {
		return backendErr.Code
	}
	return controlbackend.ErrorUnknown
}

func telemetryOutcome(err error) string {
	if err == nil {
		return "success"
	}
	return "error"
}

func (a *Adapter) emitOperation(event OperationTelemetry) {
	if a.options.Telemetry.Operation != nil {
		a.options.Telemetry.Operation(event)
	}
}

func (a *Adapter) emitRetry(event RetryTelemetry) {
	if a.options.Telemetry.Retry != nil {
		a.options.Telemetry.Retry(event)
	}
}

func (a *Adapter) emitSubscription(event SubscriptionTelemetry) {
	if a.options.Telemetry.Subscription != nil {
		a.options.Telemetry.Subscription(event)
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
