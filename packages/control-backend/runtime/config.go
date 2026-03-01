package backendruntime

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Mode string

const (
	ModeMock Mode = "mock"
	ModeLive Mode = "live"
)

type TimeoutPolicy struct {
	Query            time.Duration
	Mutation         time.Duration
	SubscriptionOpen time.Duration
	Health           time.Duration
}

type ReconnectPolicy struct {
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
	MaxAttempts    int
	JitterFraction float64
}

type Config struct {
	Mode         Mode
	Endpoint     string
	ControlToken string
	ClientID     string

	Timeouts  TimeoutPolicy
	Reconnect ReconnectPolicy
}

type ConfigError struct {
	Field   string
	Message string
	Cause   error
}

func (e *ConfigError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Cause != nil {
		return fmt.Sprintf("control backend config %s: %s: %v", e.Field, e.Message, e.Cause)
	}
	return fmt.Sprintf("control backend config %s: %s", e.Field, e.Message)
}

func (e *ConfigError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

type LookupEnv func(key string) (value string, ok bool)

func LoadConfig() (Config, error) {
	return LoadConfigFromEnv(os.LookupEnv)
}

func LoadConfigFromEnv(lookup LookupEnv) (Config, error) {
	if lookup == nil {
		lookup = os.LookupEnv
	}

	config := Config{
		Mode:         ModeMock,
		Endpoint:     "http://localhost:3210",
		ControlToken: "",
		ClientID:     "control-backend",
		Timeouts: TimeoutPolicy{
			Query:            2 * time.Second,
			Mutation:         2 * time.Second,
			SubscriptionOpen: 3 * time.Second,
			Health:           2 * time.Second,
		},
		Reconnect: ReconnectPolicy{
			InitialBackoff: 50 * time.Millisecond,
			MaxBackoff:     2 * time.Second,
			MaxAttempts:    10,
			JitterFraction: 0.2,
		},
	}

	if value, ok := lookup("CONTROL_BACKEND_MODE"); ok {
		config.Mode = Mode(strings.ToLower(strings.TrimSpace(value)))
	}
	if value, ok := lookup("CONTROL_BACKEND_ENDPOINT"); ok {
		config.Endpoint = strings.TrimSpace(value)
	}
	if value, ok := lookup("CONTROL_BACKEND_TOKEN"); ok {
		config.ControlToken = strings.TrimSpace(value)
	}
	if value, ok := lookup("CONTROL_BACKEND_CLIENT_ID"); ok {
		config.ClientID = strings.TrimSpace(value)
	}

	if err := parseDurationEnv(lookup, "CONTROL_BACKEND_QUERY_TIMEOUT", &config.Timeouts.Query); err != nil {
		return Config{}, err
	}
	if err := parseDurationEnv(lookup, "CONTROL_BACKEND_MUTATION_TIMEOUT", &config.Timeouts.Mutation); err != nil {
		return Config{}, err
	}
	if err := parseDurationEnv(lookup, "CONTROL_BACKEND_SUBSCRIPTION_OPEN_TIMEOUT", &config.Timeouts.SubscriptionOpen); err != nil {
		return Config{}, err
	}
	if err := parseDurationEnv(lookup, "CONTROL_BACKEND_HEALTH_TIMEOUT", &config.Timeouts.Health); err != nil {
		return Config{}, err
	}
	if err := parseDurationEnv(lookup, "CONTROL_BACKEND_RECONNECT_INITIAL_BACKOFF", &config.Reconnect.InitialBackoff); err != nil {
		return Config{}, err
	}
	if err := parseDurationEnv(lookup, "CONTROL_BACKEND_RECONNECT_MAX_BACKOFF", &config.Reconnect.MaxBackoff); err != nil {
		return Config{}, err
	}
	if err := parseIntEnv(lookup, "CONTROL_BACKEND_RECONNECT_MAX_ATTEMPTS", &config.Reconnect.MaxAttempts); err != nil {
		return Config{}, err
	}
	if err := parseFloatEnv(lookup, "CONTROL_BACKEND_RECONNECT_JITTER", &config.Reconnect.JitterFraction); err != nil {
		return Config{}, err
	}

	if err := validateConfig(config); err != nil {
		return Config{}, err
	}

	return config, nil
}

func validateConfig(config Config) error {
	if config.Mode != ModeMock && config.Mode != ModeLive {
		return &ConfigError{Field: "CONTROL_BACKEND_MODE", Message: "must be one of mock or live"}
	}

	if strings.TrimSpace(config.Endpoint) == "" {
		return &ConfigError{Field: "CONTROL_BACKEND_ENDPOINT", Message: "is required"}
	}
	parsed, err := url.Parse(strings.TrimSpace(config.Endpoint))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return &ConfigError{Field: "CONTROL_BACKEND_ENDPOINT", Message: "must be a valid URL with scheme and host", Cause: err}
	}

	if config.Mode == ModeLive && strings.TrimSpace(config.ControlToken) == "" {
		return &ConfigError{Field: "CONTROL_BACKEND_TOKEN", Message: "is required when CONTROL_BACKEND_MODE=live"}
	}

	if config.Timeouts.Query <= 0 {
		return &ConfigError{Field: "CONTROL_BACKEND_QUERY_TIMEOUT", Message: "must be positive"}
	}
	if config.Timeouts.Mutation <= 0 {
		return &ConfigError{Field: "CONTROL_BACKEND_MUTATION_TIMEOUT", Message: "must be positive"}
	}
	if config.Timeouts.SubscriptionOpen <= 0 {
		return &ConfigError{Field: "CONTROL_BACKEND_SUBSCRIPTION_OPEN_TIMEOUT", Message: "must be positive"}
	}
	if config.Timeouts.Health <= 0 {
		return &ConfigError{Field: "CONTROL_BACKEND_HEALTH_TIMEOUT", Message: "must be positive"}
	}

	if config.Reconnect.InitialBackoff <= 0 {
		return &ConfigError{Field: "CONTROL_BACKEND_RECONNECT_INITIAL_BACKOFF", Message: "must be positive"}
	}
	if config.Reconnect.MaxBackoff <= 0 {
		return &ConfigError{Field: "CONTROL_BACKEND_RECONNECT_MAX_BACKOFF", Message: "must be positive"}
	}
	if config.Reconnect.MaxBackoff < config.Reconnect.InitialBackoff {
		return &ConfigError{Field: "CONTROL_BACKEND_RECONNECT_MAX_BACKOFF", Message: "must be greater than or equal to initial backoff"}
	}
	if config.Reconnect.MaxAttempts <= 0 {
		return &ConfigError{Field: "CONTROL_BACKEND_RECONNECT_MAX_ATTEMPTS", Message: "must be greater than zero"}
	}
	if config.Reconnect.JitterFraction < 0 || config.Reconnect.JitterFraction > 1 {
		return &ConfigError{Field: "CONTROL_BACKEND_RECONNECT_JITTER", Message: "must be between 0 and 1"}
	}

	return nil
}

func parseDurationEnv(lookup LookupEnv, key string, out *time.Duration) error {
	value, ok := lookup(key)
	if !ok {
		return nil
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return &ConfigError{Field: key, Message: "must not be empty"}
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return &ConfigError{Field: key, Message: "must be a valid duration (for example 500ms, 2s)", Cause: err}
	}
	*out = parsed
	return nil
}

func parseIntEnv(lookup LookupEnv, key string, out *int) error {
	value, ok := lookup(key)
	if !ok {
		return nil
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return &ConfigError{Field: key, Message: "must not be empty"}
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return &ConfigError{Field: key, Message: "must be an integer", Cause: err}
	}
	*out = parsed
	return nil
}

func parseFloatEnv(lookup LookupEnv, key string, out *float64) error {
	value, ok := lookup(key)
	if !ok {
		return nil
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return &ConfigError{Field: key, Message: "must not be empty"}
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return &ConfigError{Field: key, Message: "must be a floating point number", Cause: err}
	}
	*out = parsed
	return nil
}
