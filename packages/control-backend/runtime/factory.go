package backendruntime

import (
	"strings"

	controlbackend "github.com/un/portal/packages/control-backend"
	"github.com/un/portal/packages/control-backend/convex"
	"github.com/un/portal/packages/control-backend/mock"
)

type FactoryOptions struct {
	ClientFactory *convex.ClientFactory
	TokenProvider convex.AuthTokenProvider
	Telemetry     convex.TelemetryHooks

	MockFactory func(config Config) (controlbackend.ControlBackend, error)
	LiveFactory func(config Config) (controlbackend.ControlBackend, error)
}

func NewBackend(config Config, options FactoryOptions) (controlbackend.ControlBackend, error) {
	if err := validateConfig(config); err != nil {
		return nil, err
	}

	if config.Mode == ModeMock {
		if options.MockFactory != nil {
			return options.MockFactory(config)
		}
		return mock.NewStorage(), nil
	}

	if options.LiveFactory != nil {
		return options.LiveFactory(config)
	}

	clientFactory := options.ClientFactory
	if clientFactory == nil {
		clientFactory = convex.NewClientFactory()
	}

	client, err := clientFactory.Build(convex.ClientConfig{
		DeploymentURL: strings.TrimSpace(config.Endpoint),
		ClientID:      strings.TrimSpace(config.ClientID),
		Token:         strings.TrimSpace(config.ControlToken),
		TokenProvider: options.TokenProvider,
	})
	if err != nil {
		return nil, err
	}

	adapterOptions := convex.AdapterOptions{
		Timeouts: convex.TimeoutPolicy{
			Query:            config.Timeouts.Query,
			Mutation:         config.Timeouts.Mutation,
			SubscriptionOpen: config.Timeouts.SubscriptionOpen,
			Health:           config.Timeouts.Health,
		},
		Reconnect: convex.ReconnectPolicy{
			InitialBackoff: config.Reconnect.InitialBackoff,
			MaxBackoff:     config.Reconnect.MaxBackoff,
			MaxAttempts:    config.Reconnect.MaxAttempts,
			JitterFraction: config.Reconnect.JitterFraction,
		},
		Telemetry: options.Telemetry,
	}

	return convex.NewAdapterWithOptions(client, config.ControlToken, adapterOptions), nil
}
