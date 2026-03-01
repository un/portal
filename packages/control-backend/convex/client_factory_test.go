package convex

import (
	"context"
	"errors"
	"testing"

	convexgo "github.com/get-convex/convex-go/convex"
)

type stubFactoryClient struct{}

func (stubFactoryClient) Query(context.Context, string, map[string]any) (convexgo.FunctionResult, error) {
	return convexgo.Success(convexgo.NewValue(map[string]any{"ok": true})), nil
}

func (stubFactoryClient) Mutation(context.Context, string, map[string]any) (convexgo.FunctionResult, error) {
	return convexgo.Success(convexgo.NewValue(map[string]any{"ok": true})), nil
}

func (stubFactoryClient) Subscribe(context.Context, string, map[string]any) (*convexgo.QuerySubscription, error) {
	updates := make(chan convexgo.Value)
	close(updates)
	return &convexgo.QuerySubscription{UpdatesCh: updates}, nil
}

func TestClientFactoryValidatesRequiredConfiguration(t *testing.T) {
	t.Parallel()

	factory := NewClientFactory()
	_, err := factory.Build(ClientConfig{})
	var factoryErr *ClientFactoryError
	if !errors.As(err, &factoryErr) {
		t.Fatalf("expected client factory error, got %v", err)
	}
	if factoryErr.Kind != ClientFactoryErrorInvalidConfig {
		t.Fatalf("expected invalid config error kind, got %s", factoryErr.Kind)
	}

	_, err = factory.Build(ClientConfig{DeploymentURL: "https://convex.example"})
	if !errors.As(err, &factoryErr) {
		t.Fatalf("expected client factory error for missing token, got %v", err)
	}
	if factoryErr.Kind != ClientFactoryErrorInvalidConfig {
		t.Fatalf("expected invalid config kind for missing token, got %s", factoryErr.Kind)
	}
}

func TestClientFactorySupportsTestBuildInjection(t *testing.T) {
	t.Parallel()

	invoked := false
	factory := NewClientFactory(WithClientFactoryBuildFnForTests(func(config ClientConfig) (ConvexClient, error) {
		invoked = true
		if config.DeploymentURL != "https://convex.example" {
			t.Fatalf("unexpected deployment URL: %s", config.DeploymentURL)
		}
		return stubFactoryClient{}, nil
	}))

	client, err := factory.Build(ClientConfig{DeploymentURL: "https://convex.example", Token: "token_control"})
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}
	if !invoked {
		t.Fatalf("expected injected build function to be invoked")
	}
	if client == nil {
		t.Fatalf("expected client")
	}
}

func TestClientFactoryBuildsStaticAuthClient(t *testing.T) {
	t.Parallel()

	factory := NewClientFactory()
	client, err := factory.Build(ClientConfig{DeploymentURL: "https://convex.example", Token: "token_control"})
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}
	if client == nil {
		t.Fatalf("expected client")
	}
}
