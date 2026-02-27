package convexclient

import (
	"context"
	"errors"
	"testing"
)

func TestParitySuccessScenario(t *testing.T) {
	t.Parallel()

	transport := newFakeTransport()
	seedClientFixtures(t, transport)
	client := NewClient(transport)

	route, err := client.QueryMapping(context.Background(), "token_a", RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000})
	if err != nil {
		t.Fatalf("expected success parity, got %v", err)
	}
	if route.TargetID != "target_01" {
		t.Fatalf("unexpected route target: %s", route.TargetID)
	}
}

func TestParityFailureScenario(t *testing.T) {
	t.Parallel()

	transport := newFakeTransport()
	seedClientFixtures(t, transport)
	client := NewClient(transport)

	_, err := client.QueryPolicy(context.Background(), "bad-token", RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000})
	if err == nil {
		t.Fatalf("expected failure parity")
	}

	var clientErr *Error
	if !errors.As(err, &clientErr) {
		t.Fatalf("expected typed client error, got %T", err)
	}
	if clientErr.Code != ErrorAuthInvalidToken {
		t.Fatalf("expected auth error, got %s", clientErr.Code)
	}
}

func TestParityRetryScenario(t *testing.T) {
	t.Parallel()

	transport := newFlakyTransport(newFakeTransport())
	seedClientFixtures(t, transport.base)
	client := NewClient(transport)

	_, err := client.QueryMapping(context.Background(), "token_a", RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000})
	if err == nil {
		t.Fatalf("expected first call to fail")
	}

	var clientErr *Error
	if !errors.As(err, &clientErr) {
		t.Fatalf("expected typed client error, got %T", err)
	}
	if clientErr.Code != ErrorUnavailable {
		t.Fatalf("expected transient unavailable error, got %s", clientErr.Code)
	}

	route, err := client.QueryMapping(context.Background(), "token_a", RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000})
	if err != nil {
		t.Fatalf("expected second call success after retry, got %v", err)
	}
	if route.TargetID != "target_01" {
		t.Fatalf("unexpected route target after retry: %s", route.TargetID)
	}
}

func TestParityReconnectScenario(t *testing.T) {
	t.Parallel()

	transport := newFakeTransport()
	seedClientFixtures(t, transport)
	client := NewClient(transport)

	ctx := context.Background()
	key := RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}
	_ = client.UpsertActivePort(ctx, "token_a", ActivePort{Key: key, Advertiser: "node_01"})
	_ = client.PublishPolicyChange(ctx, "token_a", key)

	stream, err := client.Subscribe(context.Background(), "token_a", SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"}, "1")
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}

	event := readEvent(t, stream)
	if event.Version != "2" || event.Topic != "policy.change" {
		t.Fatalf("expected replayed policy change, got %+v", event)
	}
}

type flakyTransport struct {
	base   *fakeTransport
	failed bool
}

func newFlakyTransport(base *fakeTransport) *flakyTransport {
	return &flakyTransport{base: base}
}

func (f *flakyTransport) Query(ctx context.Context, name string, req any, resp any) error {
	if !f.failed {
		f.failed = true
		return NewError(ErrorUnavailable, "temporary network partition", nil)
	}
	return f.base.Query(ctx, name, req, resp)
}

func (f *flakyTransport) Mutation(ctx context.Context, name string, req any, resp any) error {
	return f.base.Mutation(ctx, name, req, resp)
}

func (f *flakyTransport) Subscribe(ctx context.Context, name string, req any) (<-chan Event, error) {
	return f.base.Subscribe(ctx, name, req)
}
