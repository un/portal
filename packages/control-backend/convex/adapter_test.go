package convex

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	convexgo "github.com/get-convex/convex-go/convex"
	controlbackend "github.com/un/portal/packages/control-backend"
)

func TestAdapterImplementsControlBackendContractShape(t *testing.T) {
	t.Parallel()

	adapter := newTestAdapter(t)
	ctx := context.Background()

	identity, err := adapter.ValidateSession(ctx, "token_a")
	if err != nil {
		t.Fatalf("validate session failed: %v", err)
	}
	if identity.OrgID != "org_01" {
		t.Fatalf("unexpected org id: %s", identity.OrgID)
	}

	key := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}
	route, err := adapter.GetRoute(ctx, key)
	if err != nil {
		t.Fatalf("get route failed: %v", err)
	}
	if route.TargetID != "target_01" {
		t.Fatalf("unexpected target id: %s", route.TargetID)
	}

	policy, err := adapter.GetPolicy(ctx, controlbackend.Identity{OrgID: "org_01", Subject: "subject_a"}, key)
	if err != nil {
		t.Fatalf("get policy failed: %v", err)
	}
	if !policy.Allow {
		t.Fatalf("expected allow policy")
	}

	if err := adapter.UpsertActivePort(ctx, controlbackend.ActivePort{Key: key, Advertiser: "node_01", LeaseID: "lease_01"}); err != nil {
		t.Fatalf("upsert active port failed: %v", err)
	}
	ports, err := adapter.ListActivePorts(ctx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("list active ports failed: %v", err)
	}
	if len(ports) != 1 {
		t.Fatalf("expected one active port, got %d", len(ports))
	}

	lease, err := adapter.RenewLease(ctx, controlbackend.LeaseRenewal{LeaseID: "lease_01", TTLSecond: 30})
	if err != nil {
		t.Fatalf("renew lease failed: %v", err)
	}
	if lease.ExpiresAtMS == 0 {
		t.Fatalf("expected lease expiry")
	}

	subCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stream, err := adapter.Subscribe(subCtx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}

	if err := adapter.DeleteActivePort(ctx, key, "node_01"); err != nil {
		t.Fatalf("delete active port failed: %v", err)
	}

	select {
	case event := <-stream:
		if event.Topic == "" {
			t.Fatalf("expected non-empty topic")
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for subscription event")
	}
}

func TestValidateSessionMapsInvalidTokenToTypedAuthError(t *testing.T) {
	t.Parallel()

	adapter := newTestAdapter(t)
	_, err := adapter.ValidateSession(context.Background(), "invalid-token")

	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != controlbackend.ErrorAuthInvalidToken {
		t.Fatalf("expected auth invalid token code, got %s", backendErr.Code)
	}
}

func TestRouteReadsUseTypedNotFoundAndTenantScope(t *testing.T) {
	t.Parallel()

	adapter := newTestAdapter(t)

	_, err := adapter.GetRoute(context.Background(), controlbackend.RouteKey{
		OrgID:        "org_01",
		NetworkID:    "net_01",
		ServerNodeID: "missing-node",
		RemotePort:   3000,
	})
	assertBackendCode(t, err, controlbackend.ErrorRouteNotFound)

	_, err = adapter.ListRoutesByNetwork(context.Background(), "org_02", "net_99")
	assertBackendCode(t, err, controlbackend.ErrorPolicyDenied)
}

func TestPolicyReadsDenyByDefaultAndBlockCrossTenant(t *testing.T) {
	t.Parallel()

	key := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}

	adapter := newTestAdapterWithoutPolicy(t)
	policy, err := adapter.GetPolicy(context.Background(), controlbackend.Identity{OrgID: "org_01", Subject: "subject_a"}, key)
	if err != nil {
		t.Fatalf("expected deny-by-default policy read success, got %v", err)
	}
	if policy.Allow {
		t.Fatalf("expected deny-by-default policy, got allow=true")
	}

	_, err = adapter.GetPolicy(context.Background(), controlbackend.Identity{OrgID: "org_02", Subject: "subject_b"}, key)
	assertBackendCode(t, err, controlbackend.ErrorPolicyDenied)
}

func TestActivePortWritesAreIdempotentAndNormalized(t *testing.T) {
	t.Parallel()

	adapter := newTestAdapter(t)
	key := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}

	err := adapter.UpsertActivePort(context.Background(), controlbackend.ActivePort{Key: key, Advertiser: "NODE_01", LeaseID: "lease_01"})
	if err != nil {
		t.Fatalf("upsert failed: %v", err)
	}
	err = adapter.UpsertActivePort(context.Background(), controlbackend.ActivePort{Key: key, Advertiser: "node_01", LeaseID: "lease_01"})
	if err != nil {
		t.Fatalf("idempotent upsert failed: %v", err)
	}

	ports, err := adapter.ListActivePorts(context.Background(), controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("list ports failed: %v", err)
	}
	if len(ports) != 1 {
		t.Fatalf("expected one active port, got %d", len(ports))
	}
	if ports[0].Advertiser != "node_01" {
		t.Fatalf("expected normalized advertiser, got %q", ports[0].Advertiser)
	}

	err = adapter.DeleteActivePort(context.Background(), key, "node_01")
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	err = adapter.DeleteActivePort(context.Background(), key, "node_01")
	if err != nil {
		t.Fatalf("idempotent delete failed: %v", err)
	}

	err = adapter.UpsertActivePort(context.Background(), controlbackend.ActivePort{Key: key, Advertiser: "", LeaseID: "lease_01"})
	assertBackendCode(t, err, controlbackend.ErrorUnknown)
}

func TestListActivePortsRespectsScopeNodeFilterAndValidation(t *testing.T) {
	t.Parallel()

	adapter := newTestAdapter(t)
	keyNode1 := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}
	keyNode2 := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_02", RemotePort: 3000}

	if err := adapter.UpsertActivePort(context.Background(), controlbackend.ActivePort{Key: keyNode1, Advertiser: "node_01", LeaseID: "lease_01"}); err != nil {
		t.Fatalf("seed node_01 failed: %v", err)
	}
	if err := adapter.UpsertActivePort(context.Background(), controlbackend.ActivePort{Key: keyNode2, Advertiser: "node_02", LeaseID: "lease_02"}); err != nil {
		t.Fatalf("seed node_02 failed: %v", err)
	}

	ports, err := adapter.ListActivePorts(context.Background(), controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01", NodeID: "node_02"})
	if err != nil {
		t.Fatalf("list with node filter failed: %v", err)
	}
	if len(ports) != 1 {
		t.Fatalf("expected one filtered active port, got %d", len(ports))
	}
	if ports[0].Key.ServerNodeID != "node_02" {
		t.Fatalf("expected node_02 result, got %s", ports[0].Key.ServerNodeID)
	}

	_, err = adapter.ListActivePorts(context.Background(), controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: ""})
	assertBackendCode(t, err, controlbackend.ErrorUnknown)
}

func TestRenewLeasePreservesExpiryAndValidationContract(t *testing.T) {
	t.Parallel()

	adapter := newTestAdapter(t)

	first, err := adapter.RenewLease(context.Background(), controlbackend.LeaseRenewal{LeaseID: "lease_01", TTLSecond: 10})
	if err != nil {
		t.Fatalf("first renew failed: %v", err)
	}
	second, err := adapter.RenewLease(context.Background(), controlbackend.LeaseRenewal{LeaseID: "lease_01", TTLSecond: 10})
	if err != nil {
		t.Fatalf("second renew failed: %v", err)
	}
	if second.ExpiresAtMS <= first.ExpiresAtMS {
		t.Fatalf("expected monotonically increasing expiry, first=%d second=%d", first.ExpiresAtMS, second.ExpiresAtMS)
	}

	_, err = adapter.RenewLease(context.Background(), controlbackend.LeaseRenewal{LeaseID: "lease_01", TTLSecond: 0})
	assertBackendCode(t, err, controlbackend.ErrorLeaseExpired)
}

func TestRevokeLeaseNoOpStrategy(t *testing.T) {
	t.Parallel()

	adapter := newTestAdapter(t)
	if err := adapter.RevokeLease(context.Background(), "lease_01"); err != nil {
		t.Fatalf("expected revoke lease no-op success, got %v", err)
	}

	err := adapter.RevokeLease(context.Background(), "")
	assertBackendCode(t, err, controlbackend.ErrorUnknown)
}

func TestDecodeEventRealtimePayloadContract(t *testing.T) {
	t.Parallel()

	rawPayload := []byte("payload-bytes")
	event, ok := decodeEvent(convexgo.NewValue(eventDTO{
		Topic:         "policy.change",
		Version:       "7",
		PayloadBase64: base64.StdEncoding.EncodeToString(rawPayload),
	}))
	if !ok {
		t.Fatalf("expected event payload decoding to succeed")
	}
	if event.Topic != "policy.change" || event.Version != "7" {
		t.Fatalf("unexpected event metadata: %+v", event)
	}
	if !bytes.Equal(event.Payload, rawPayload) {
		t.Fatalf("expected payload bytes to round-trip")
	}
}

func TestSubscribeClosesPromptlyOnContextCancel(t *testing.T) {
	t.Parallel()

	adapter := newTestAdapter(t)
	ctx, cancel := context.WithCancel(context.Background())
	stream, err := adapter.Subscribe(ctx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}

	cancel()
	select {
	case _, ok := <-stream:
		if ok {
			t.Fatalf("expected stream to close after context cancellation")
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("subscription stream did not close after cancellation")
	}
}

func TestAdapterTranslatesConvexClientErrors(t *testing.T) {
	t.Parallel()

	adapter := NewAdapter(stubConvexClient{
		queryFn: func(_ context.Context, _ string, _ map[string]any) (convexgo.FunctionResult, error) {
			return convexgo.Failure(convexgo.ConvexError{Message: "denied", Data: map[string]any{"code": "POLICY_DENIED"}}), convexgo.ConvexError{Message: "denied", Data: map[string]any{"code": "POLICY_DENIED"}}
		},
	}, "token_control")

	_, err := adapter.GetRoute(context.Background(), controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000})
	assertBackendCode(t, err, controlbackend.ErrorPolicyDenied)
}

type stubConvexClient struct {
	queryFn     func(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error)
	mutationFn  func(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error)
	subscribeFn func(ctx context.Context, name string, args map[string]any) (*convexgo.QuerySubscription, error)
}

func (s stubConvexClient) Query(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error) {
	if s.queryFn != nil {
		return s.queryFn(ctx, name, args)
	}
	return convexgo.Success(convexgo.NewValue(map[string]any{})), nil
}

func (s stubConvexClient) Mutation(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error) {
	if s.mutationFn != nil {
		return s.mutationFn(ctx, name, args)
	}
	return convexgo.Success(convexgo.NewValue(map[string]any{"ok": true})), nil
}

func (s stubConvexClient) Subscribe(ctx context.Context, name string, args map[string]any) (*convexgo.QuerySubscription, error) {
	if s.subscribeFn != nil {
		return s.subscribeFn(ctx, name, args)
	}
	updates := make(chan convexgo.Value)
	close(updates)
	return &convexgo.QuerySubscription{UpdatesCh: updates}, nil
}

func assertBackendCode(t *testing.T, err error, code controlbackend.ErrorCode) {
	t.Helper()

	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != code {
		t.Fatalf("expected backend code %s, got %s", code, backendErr.Code)
	}
}

func newTestAdapter(t *testing.T) *Adapter {
	t.Helper()

	store := NewFunctionStore()
	store.SeedSession("token_a", controlbackend.Identity{OrgID: "org_01", Subject: "subject_a", NodeID: "node_01"})
	store.SeedMembership("org_01", "subject_a", true)

	route := controlbackend.RouteMapping{
		Key:       controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000},
		TargetID:  "target_01",
		LeaseID:   "lease_01",
		IsEnabled: true,
	}
	if err := store.SeedRoute(route); err != nil {
		t.Fatalf("seed route failed: %v", err)
	}
	if err := store.SeedPolicy("subject_a", route.Key, controlbackend.Policy{Allow: true, Scope: "org"}); err != nil {
		t.Fatalf("seed policy failed: %v", err)
	}

	functions := NewFunctions(store)
	client := NewFunctionClient(functions)
	return NewAdapter(client, "token_a")
}

func newTestAdapterWithoutPolicy(t *testing.T) *Adapter {
	t.Helper()

	store := NewFunctionStore()
	store.SeedSession("token_a", controlbackend.Identity{OrgID: "org_01", Subject: "subject_a", NodeID: "node_01"})
	store.SeedMembership("org_01", "subject_a", true)

	route := controlbackend.RouteMapping{
		Key:       controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000},
		TargetID:  "target_01",
		LeaseID:   "lease_01",
		IsEnabled: true,
	}
	if err := store.SeedRoute(route); err != nil {
		t.Fatalf("seed route failed: %v", err)
	}

	functions := NewFunctions(store)
	client := NewFunctionClient(functions)
	return NewAdapter(client, "token_a")
}
