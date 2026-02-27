package convex

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	convexgo "github.com/get-convex/convex-go/convex"
	controlbackend "github.com/un/portal/packages/control-backend"
)

type FunctionClient struct {
	functions *Functions
}

func NewFunctionClient(functions *Functions) *FunctionClient {
	return &FunctionClient{functions: functions}
}

func (c *FunctionClient) Query(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error) {
	switch name {
	case "auth.validateSession":
		var request validateSessionRequestDTO
		if err := decodeArgs(args, &request); err != nil {
			return failureResult(err)
		}
		identity, err := c.functions.store.ValidateSession(ctx, request.Token)
		if err != nil {
			return failureResult(err)
		}
		return successResult(identityDTO{OrgID: identity.OrgID, NodeID: identity.NodeID, Subject: identity.Subject})
	case "mapping.get":
		var request mappingRequestDTO
		if err := decodeArgs(args, &request); err != nil {
			return failureResult(err)
		}
		mapping, err := c.functions.QueryMapping(ctx, request.Token, fromRouteKeyDTO(request.Key))
		if err != nil {
			return failureResult(err)
		}
		return successResult(routeMappingDTO{Key: toRouteKeyDTO(mapping.Key), TargetID: mapping.TargetID, LeaseID: mapping.LeaseID, IsEnabled: mapping.IsEnabled})
	case "mapping.listByNetwork":
		var request listMappingRequestDTO
		if err := decodeArgs(args, &request); err != nil {
			return failureResult(err)
		}
		routes, err := c.functions.ListMappingsByNetwork(ctx, request.Token, request.OrgID, request.NetworkID)
		if err != nil {
			return failureResult(err)
		}
		mapped := make([]routeMappingDTO, 0, len(routes))
		for _, route := range routes {
			mapped = append(mapped, routeMappingDTO{Key: toRouteKeyDTO(route.Key), TargetID: route.TargetID, LeaseID: route.LeaseID, IsEnabled: route.IsEnabled})
		}
		return successResult(mapped)
	case "policy.get":
		var request mappingRequestDTO
		if err := decodeArgs(args, &request); err != nil {
			return failureResult(err)
		}
		policy, err := c.functions.QueryPolicy(ctx, request.Token, fromRouteKeyDTO(request.Key))
		if err != nil {
			return failureResult(err)
		}
		return successResult(policyDTO{Allow: policy.Allow, Scope: policy.Scope})
	case "activePort.list":
		var request listActivePortRequestDTO
		if err := decodeArgs(args, &request); err != nil {
			return failureResult(err)
		}
		activePorts, err := c.functions.ListActivePorts(ctx, request.Token, controlbackend.SubscriptionScope{OrgID: request.Scope.OrgID, NetworkID: request.Scope.NetworkID, NodeID: request.Scope.NodeID})
		if err != nil {
			return failureResult(err)
		}
		mapped := make([]activePortDTO, 0, len(activePorts))
		for _, activePort := range activePorts {
			mapped = append(mapped, toActivePortDTO(activePort))
		}
		return successResult(mapped)
	default:
		return failureResult(fmt.Errorf("unsupported query %q", name))
	}
}

func (c *FunctionClient) Mutation(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error) {
	switch name {
	case "activePort.upsert":
		var request activePortUpsertRequestDTO
		if err := decodeArgs(args, &request); err != nil {
			return failureResult(err)
		}
		err := c.functions.UpsertActivePort(ctx, request.Token, fromActivePortDTO(request.Port))
		if err != nil {
			return failureResult(err)
		}
		return successResult(map[string]any{"ok": true})
	case "activePort.delete":
		var request activePortDeleteRequestDTO
		if err := decodeArgs(args, &request); err != nil {
			return failureResult(err)
		}
		err := c.functions.DeleteActivePort(ctx, request.Token, fromRouteKeyDTO(request.Key), request.Advertiser)
		if err != nil {
			return failureResult(err)
		}
		return successResult(map[string]any{"ok": true})
	case "lease.renew":
		var request leaseRenewRequestDTO
		if err := decodeArgs(args, &request); err != nil {
			return failureResult(err)
		}
		lease, err := c.functions.RenewLease(ctx, request.Token, request.OrgID, controlbackend.LeaseRenewal{LeaseID: request.Renewal.LeaseID, NodeID: request.Renewal.NodeID, TTLSecond: request.Renewal.TTLSecond})
		if err != nil {
			return failureResult(err)
		}
		return successResult(leaseDTO{LeaseID: lease.LeaseID, ExpiresAtMS: lease.ExpiresAtMS})
	case "policy.publishChange":
		var request mappingRequestDTO
		if err := decodeArgs(args, &request); err != nil {
			return failureResult(err)
		}
		err := c.functions.PublishPolicyChange(ctx, request.Token, fromRouteKeyDTO(request.Key))
		if err != nil {
			return failureResult(err)
		}
		return successResult(map[string]any{"ok": true})
	case "auth.publishTokenRevocation":
		var request tokenRevocationPublishRequestDTO
		if err := decodeArgs(args, &request); err != nil {
			return failureResult(err)
		}
		err := c.functions.PublishTokenRevocation(ctx, request.Token, controlbackend.SubscriptionScope{OrgID: request.Scope.OrgID, NetworkID: request.Scope.NetworkID, NodeID: request.Scope.NodeID})
		if err != nil {
			return failureResult(err)
		}
		return successResult(map[string]any{"ok": true})
	default:
		return failureResult(fmt.Errorf("unsupported mutation %q", name))
	}
}

func (c *FunctionClient) Subscribe(ctx context.Context, name string, args map[string]any) (*convexgo.QuerySubscription, error) {
	if name != "events.subscribe" {
		return nil, toConvexClientError(fmt.Errorf("unsupported subscription %q", name))
	}

	var request subscribeRequestDTO
	if err := decodeArgs(args, &request); err != nil {
		return nil, toConvexClientError(err)
	}

	stream, err := c.functions.Subscribe(ctx, request.Token, controlbackend.SubscriptionScope{OrgID: request.Scope.OrgID, NetworkID: request.Scope.NetworkID, NodeID: request.Scope.NodeID}, request.Cursor)
	if err != nil {
		return nil, toConvexClientError(err)
	}

	updates := make(chan convexgo.Value, 16)
	go func() {
		defer close(updates)
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-stream:
				if !ok {
					return
				}
				updates <- convexgo.NewValue(eventDTO{Topic: event.Topic, Version: event.Version, PayloadBase64: base64.StdEncoding.EncodeToString(event.Payload)})
			}
		}
	}()

	return &convexgo.QuerySubscription{UpdatesCh: updates}, nil
}

func decodeArgs(args map[string]any, out any) error {
	encoded, err := json.Marshal(args)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, out)
}

func successResult(value any) (convexgo.FunctionResult, error) {
	return convexgo.Success(convexgo.NewValue(value)), nil
}

func failureResult(err error) (convexgo.FunctionResult, error) {
	mapped := toConvexClientError(err)
	return convexgo.Failure(mapped), mapped
}

func toConvexClientError(err error) error {
	if err == nil {
		return nil
	}

	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		return err
	}

	return convexgo.ConvexError{
		Message: backendErr.Message,
		Data: map[string]any{
			"code": string(backendErr.Code),
			"op":   backendErr.Op,
		},
	}
}
