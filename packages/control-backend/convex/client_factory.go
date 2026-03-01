package convex

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	convexgo "github.com/get-convex/convex-go/convex"
)

type AuthTokenProvider func(ctx context.Context, forceRefresh bool) (string, error)

type ClientConfig struct {
	DeploymentURL string
	ClientID      string
	Token         string
	TokenProvider AuthTokenProvider

	WebSocketStateCallback convexgo.StateCallback
}

type ClientFactoryErrorKind string

const (
	ClientFactoryErrorInvalidConfig ClientFactoryErrorKind = "invalid_config"
	ClientFactoryErrorAuthSetup     ClientFactoryErrorKind = "auth_setup"
)

type ClientFactoryError struct {
	Kind    ClientFactoryErrorKind
	Message string
	Cause   error
}

func (e *ClientFactoryError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Cause != nil {
		return fmt.Sprintf("convex client factory %s: %s: %v", e.Kind, e.Message, e.Cause)
	}
	return fmt.Sprintf("convex client factory %s: %s", e.Kind, e.Message)
}

func (e *ClientFactoryError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

type ClientFactory struct {
	buildFn func(config ClientConfig) (ConvexClient, error)
}

type ClientFactoryOption func(factory *ClientFactory)

func NewClientFactory(options ...ClientFactoryOption) *ClientFactory {
	factory := &ClientFactory{buildFn: buildConvexClient}
	for _, option := range options {
		option(factory)
	}
	return factory
}

func WithClientFactoryBuildFnForTests(buildFn func(config ClientConfig) (ConvexClient, error)) ClientFactoryOption {
	return func(factory *ClientFactory) {
		if buildFn != nil {
			factory.buildFn = buildFn
		}
	}
}

func (f *ClientFactory) Build(config ClientConfig) (ConvexClient, error) {
	if f == nil {
		return nil, &ClientFactoryError{Kind: ClientFactoryErrorInvalidConfig, Message: "factory is required"}
	}
	if f.buildFn == nil {
		return nil, &ClientFactoryError{Kind: ClientFactoryErrorInvalidConfig, Message: "factory build function is not configured"}
	}
	return f.buildFn(config)
}

func buildConvexClient(config ClientConfig) (ConvexClient, error) {
	if err := validateClientConfig(config); err != nil {
		return nil, err
	}

	builder := convexgo.NewClientBuilder().WithDeploymentURL(strings.TrimSpace(config.DeploymentURL))
	if strings.TrimSpace(config.ClientID) != "" {
		builder = builder.WithClientID(strings.TrimSpace(config.ClientID))
	}
	if config.WebSocketStateCallback != nil {
		builder = builder.WithWebSocketStateCallback(config.WebSocketStateCallback)
	}

	client := builder.Build()
	if config.TokenProvider != nil {
		err := client.SetAuthCallback(func(forceRefresh bool) (*string, error) {
			token, err := config.TokenProvider(context.Background(), forceRefresh)
			if err != nil {
				return nil, err
			}
			token = strings.TrimSpace(token)
			if token == "" {
				return nil, &ClientFactoryError{Kind: ClientFactoryErrorAuthSetup, Message: "token provider returned empty token"}
			}
			return &token, nil
		})
		if err != nil {
			return nil, &ClientFactoryError{Kind: ClientFactoryErrorAuthSetup, Message: "failed to set auth callback", Cause: err}
		}
		return client, nil
	}

	staticToken := strings.TrimSpace(config.Token)
	client.SetAuth(&staticToken)
	return client, nil
}

func validateClientConfig(config ClientConfig) error {
	deploymentURL := strings.TrimSpace(config.DeploymentURL)
	if deploymentURL == "" {
		return &ClientFactoryError{Kind: ClientFactoryErrorInvalidConfig, Message: "deployment URL is required"}
	}
	parsed, err := url.Parse(deploymentURL)
	if err != nil {
		return &ClientFactoryError{Kind: ClientFactoryErrorInvalidConfig, Message: "deployment URL is invalid", Cause: err}
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return &ClientFactoryError{Kind: ClientFactoryErrorInvalidConfig, Message: "deployment URL must include scheme and host"}
	}

	if config.TokenProvider == nil && strings.TrimSpace(config.Token) == "" {
		return &ClientFactoryError{Kind: ClientFactoryErrorInvalidConfig, Message: "token or token provider is required"}
	}

	return nil
}
