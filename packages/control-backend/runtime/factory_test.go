package backendruntime

import (
	"context"
	"errors"
	"testing"
	"time"

	convexgo "github.com/get-convex/convex-go/convex"
	controlbackend "github.com/un/portal/packages/control-backend"
	"github.com/un/portal/packages/control-backend/convex"
)

type stubConvexClient struct{}

func (stubConvexClient) Query(context.Context, string, map[string]any) (convexgo.FunctionResult, error) {
	return convexgo.Success(convexgo.NewValue(map[string]any{"org_id": "org_01", "node_id": "node_01", "subject": "subject_01"})), nil
}

func (stubConvexClient) Mutation(context.Context, string, map[string]any) (convexgo.FunctionResult, error) {
	return convexgo.Success(convexgo.NewValue(map[string]any{"ok": true})), nil
}

func (stubConvexClient) Subscribe(context.Context, string, map[string]any) (*convexgo.QuerySubscription, error) {
	updates := make(chan convexgo.Value)
	close(updates)
	return &convexgo.QuerySubscription{UpdatesCh: updates}, nil
}

func TestNewBackendSelectsMockModeByDefault(t *testing.T) {
	t.Parallel()

	backend, err := NewBackend(Config{Mode: ModeMock, Endpoint: "http://localhost:3210", Timeouts: TimeoutPolicy{Query: time.Second, Mutation: time.Second, SubscriptionOpen: time.Second, Health: time.Second}, Reconnect: ReconnectPolicy{InitialBackoff: time.Millisecond, MaxBackoff: time.Second, MaxAttempts: 1, JitterFraction: 0}}, FactoryOptions{})
	if err != nil {
		t.Fatalf("new backend failed: %v", err)
	}
	if backend == nil {
		t.Fatalf("expected backend instance")
	}
}

func TestNewBackendSelectsLiveModeWithFactory(t *testing.T) {
	t.Parallel()

	built := false
	clientFactory := convex.NewClientFactory(convex.WithClientFactoryBuildFnForTests(func(config convex.ClientConfig) (convex.ConvexClient, error) {
		built = true
		if config.DeploymentURL != "https://convex.example" {
			t.Fatalf("unexpected deployment URL: %s", config.DeploymentURL)
		}
		if config.Token != "token_live" {
			t.Fatalf("unexpected token: %s", config.Token)
		}
		return stubConvexClient{}, nil
	}))

	backend, err := NewBackend(Config{
		Mode:         ModeLive,
		Endpoint:     "https://convex.example",
		ControlToken: "token_live",
		Timeouts:     TimeoutPolicy{Query: time.Second, Mutation: time.Second, SubscriptionOpen: time.Second, Health: time.Second},
		Reconnect:    ReconnectPolicy{InitialBackoff: time.Millisecond, MaxBackoff: time.Second, MaxAttempts: 3, JitterFraction: 0.2},
	}, FactoryOptions{ClientFactory: clientFactory})
	if err != nil {
		t.Fatalf("new live backend failed: %v", err)
	}
	if !built {
		t.Fatalf("expected live client factory to be used")
	}
	if backend == nil {
		t.Fatalf("expected backend instance")
	}
}

func TestNewBackendSupportsInjectedModeFactories(t *testing.T) {
	t.Parallel()

	mockInvoked := false
	liveInvoked := false

	customBackend := &customControlBackend{}
	mockBackend, err := NewBackend(Config{Mode: ModeMock, Endpoint: "http://localhost:3210", Timeouts: TimeoutPolicy{Query: time.Second, Mutation: time.Second, SubscriptionOpen: time.Second, Health: time.Second}, Reconnect: ReconnectPolicy{InitialBackoff: time.Millisecond, MaxBackoff: time.Second, MaxAttempts: 1, JitterFraction: 0}}, FactoryOptions{
		MockFactory: func(_ Config) (controlbackend.ControlBackend, error) {
			mockInvoked = true
			return customBackend, nil
		},
	})
	if err != nil {
		t.Fatalf("new mock backend failed: %v", err)
	}
	if !mockInvoked {
		t.Fatalf("expected custom mock factory invocation")
	}
	if mockBackend != customBackend {
		t.Fatalf("expected custom mock backend")
	}

	liveBackend, err := NewBackend(Config{Mode: ModeLive, Endpoint: "https://convex.example", ControlToken: "token_live", Timeouts: TimeoutPolicy{Query: time.Second, Mutation: time.Second, SubscriptionOpen: time.Second, Health: time.Second}, Reconnect: ReconnectPolicy{InitialBackoff: time.Millisecond, MaxBackoff: time.Second, MaxAttempts: 1, JitterFraction: 0}}, FactoryOptions{
		LiveFactory: func(_ Config) (controlbackend.ControlBackend, error) {
			liveInvoked = true
			return customBackend, nil
		},
	})
	if err != nil {
		t.Fatalf("new live backend failed: %v", err)
	}
	if !liveInvoked {
		t.Fatalf("expected custom live factory invocation")
	}
	if liveBackend != customBackend {
		t.Fatalf("expected custom live backend")
	}
}

func TestNewBackendValidatesConfig(t *testing.T) {
	t.Parallel()

	_, err := NewBackend(Config{Mode: "unknown"}, FactoryOptions{})
	var configErr *ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("expected config error, got %v", err)
	}
}

type customControlBackend struct{}

func (customControlBackend) ValidateSession(context.Context, string) (controlbackend.Identity, error) {
	return controlbackend.Identity{}, nil
}

func (customControlBackend) GetRoute(context.Context, controlbackend.RouteKey) (controlbackend.RouteMapping, error) {
	return controlbackend.RouteMapping{}, nil
}

func (customControlBackend) ListRoutesByNetwork(context.Context, string, string) ([]controlbackend.RouteMapping, error) {
	return nil, nil
}

func (customControlBackend) GetPolicy(context.Context, controlbackend.Identity, controlbackend.RouteKey) (controlbackend.Policy, error) {
	return controlbackend.Policy{}, nil
}

func (customControlBackend) UpsertActivePort(context.Context, controlbackend.ActivePort) error {
	return nil
}

func (customControlBackend) DeleteActivePort(context.Context, controlbackend.RouteKey, string) error {
	return nil
}

func (customControlBackend) ListActivePorts(context.Context, controlbackend.SubscriptionScope) ([]controlbackend.ActivePort, error) {
	return nil, nil
}

func (customControlBackend) RenewLease(context.Context, controlbackend.LeaseRenewal) (controlbackend.Lease, error) {
	return controlbackend.Lease{}, nil
}

func (customControlBackend) RevokeLease(context.Context, string) error {
	return nil
}

func (customControlBackend) Subscribe(context.Context, controlbackend.SubscriptionScope) (<-chan controlbackend.Event, error) {
	updates := make(chan controlbackend.Event)
	close(updates)
	return updates, nil
}
