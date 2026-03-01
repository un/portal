package backendruntime

import (
	"errors"
	"testing"
	"time"
)

func TestLoadConfigDefaultsToMockMode(t *testing.T) {
	t.Parallel()

	config, err := LoadConfigFromEnv(mapLookup(map[string]string{}))
	if err != nil {
		t.Fatalf("load config failed: %v", err)
	}
	if config.Mode != ModeMock {
		t.Fatalf("expected mode=%s, got %s", ModeMock, config.Mode)
	}
	if config.Endpoint != "http://localhost:3210" {
		t.Fatalf("unexpected endpoint default: %s", config.Endpoint)
	}
	if config.Timeouts.Query <= 0 || config.Timeouts.Mutation <= 0 || config.Timeouts.SubscriptionOpen <= 0 {
		t.Fatalf("expected positive timeout defaults: %+v", config.Timeouts)
	}
	if config.Reconnect.MaxAttempts <= 0 {
		t.Fatalf("expected positive reconnect attempts default, got %d", config.Reconnect.MaxAttempts)
	}
}

func TestLoadConfigValidatesLiveTokenRequirement(t *testing.T) {
	t.Parallel()

	_, err := LoadConfigFromEnv(mapLookup(map[string]string{
		"CONTROL_BACKEND_MODE":     "live",
		"CONTROL_BACKEND_ENDPOINT": "https://convex.example",
	}))
	var configErr *ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("expected config error, got %v", err)
	}
	if configErr.Field != "CONTROL_BACKEND_TOKEN" {
		t.Fatalf("expected CONTROL_BACKEND_TOKEN error, got %s", configErr.Field)
	}
}

func TestLoadConfigRejectsMalformedEndpoint(t *testing.T) {
	t.Parallel()

	_, err := LoadConfigFromEnv(mapLookup(map[string]string{
		"CONTROL_BACKEND_ENDPOINT": ":://not-a-url",
	}))
	var configErr *ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("expected config error, got %v", err)
	}
	if configErr.Field != "CONTROL_BACKEND_ENDPOINT" {
		t.Fatalf("expected endpoint validation error, got %s", configErr.Field)
	}
}

func TestLoadConfigRejectsMalformedTimeout(t *testing.T) {
	t.Parallel()

	_, err := LoadConfigFromEnv(mapLookup(map[string]string{
		"CONTROL_BACKEND_QUERY_TIMEOUT": "soon",
	}))
	var configErr *ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("expected config error, got %v", err)
	}
	if configErr.Field != "CONTROL_BACKEND_QUERY_TIMEOUT" {
		t.Fatalf("expected query timeout validation error, got %s", configErr.Field)
	}
}

func TestLoadConfigParsesTimeoutAndReconnectOverrides(t *testing.T) {
	t.Parallel()

	config, err := LoadConfigFromEnv(mapLookup(map[string]string{
		"CONTROL_BACKEND_MODE":                      "live",
		"CONTROL_BACKEND_ENDPOINT":                  "https://convex.example",
		"CONTROL_BACKEND_TOKEN":                     "token_live",
		"CONTROL_BACKEND_QUERY_TIMEOUT":             "1500ms",
		"CONTROL_BACKEND_MUTATION_TIMEOUT":          "2300ms",
		"CONTROL_BACKEND_SUBSCRIPTION_OPEN_TIMEOUT": "4s",
		"CONTROL_BACKEND_HEALTH_TIMEOUT":            "1200ms",
		"CONTROL_BACKEND_RECONNECT_INITIAL_BACKOFF": "75ms",
		"CONTROL_BACKEND_RECONNECT_MAX_BACKOFF":     "1s",
		"CONTROL_BACKEND_RECONNECT_MAX_ATTEMPTS":    "7",
		"CONTROL_BACKEND_RECONNECT_JITTER":          "0.15",
		"CONTROL_BACKEND_CLIENT_ID":                 "relay-runtime",
	}))
	if err != nil {
		t.Fatalf("load config failed: %v", err)
	}
	if config.Mode != ModeLive {
		t.Fatalf("expected live mode, got %s", config.Mode)
	}
	if config.ClientID != "relay-runtime" {
		t.Fatalf("expected client ID override, got %s", config.ClientID)
	}
	if config.Timeouts.Query != 1500*time.Millisecond {
		t.Fatalf("unexpected query timeout: %s", config.Timeouts.Query)
	}
	if config.Timeouts.Mutation != 2300*time.Millisecond {
		t.Fatalf("unexpected mutation timeout: %s", config.Timeouts.Mutation)
	}
	if config.Reconnect.InitialBackoff != 75*time.Millisecond {
		t.Fatalf("unexpected initial backoff: %s", config.Reconnect.InitialBackoff)
	}
	if config.Reconnect.MaxAttempts != 7 {
		t.Fatalf("unexpected reconnect max attempts: %d", config.Reconnect.MaxAttempts)
	}
	if config.Reconnect.JitterFraction != 0.15 {
		t.Fatalf("unexpected reconnect jitter: %v", config.Reconnect.JitterFraction)
	}
}

func TestLoadConfigRejectsReconnectBounds(t *testing.T) {
	t.Parallel()

	_, err := LoadConfigFromEnv(mapLookup(map[string]string{
		"CONTROL_BACKEND_RECONNECT_INITIAL_BACKOFF": "2s",
		"CONTROL_BACKEND_RECONNECT_MAX_BACKOFF":     "500ms",
	}))
	var configErr *ConfigError
	if !errors.As(err, &configErr) {
		t.Fatalf("expected config error, got %v", err)
	}
	if configErr.Field != "CONTROL_BACKEND_RECONNECT_MAX_BACKOFF" {
		t.Fatalf("expected max backoff validation error, got %s", configErr.Field)
	}
}

func mapLookup(values map[string]string) LookupEnv {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}
