package relay

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"time"

	backendruntime "github.com/un/portal/packages/control-backend/runtime"
)

const (
	defaultBindAddr          = "0.0.0.0:9443"
	defaultMetricsAddr       = "127.0.0.1:9100"
	defaultShutdownTimeout   = 5 * time.Second
	defaultReadHeaderTimeout = 5 * time.Second
	defaultSessionLeaseTTL   = 45 * time.Second
	defaultSessionSweep      = 5 * time.Second
	defaultHeartbeatTimeout  = 30 * time.Second
	defaultWarmIdleTTL       = 15 * time.Minute
	defaultCleanupInterval   = 30 * time.Second
	defaultAbandonedStreamTT = 2 * time.Minute
	defaultTLSReloadInterval = time.Minute
)

type Config struct {
	BindAddr          string
	MetricsAddr       string
	ShutdownTimeout   time.Duration
	ReadHeaderTimeout time.Duration
	SessionLeaseTTL   time.Duration
	SessionSweep      time.Duration
	HeartbeatTimeout  time.Duration
	WarmIdleTimeout   time.Duration
	CleanupInterval   time.Duration
	AbandonedStreamTT time.Duration
	TLSCertFile       string
	TLSKeyFile        string
	TLSClientCAFile   string
	TLSRequireClient  bool
	TLSReloadInterval time.Duration
	Limits            LimitConfig
	BackendConfig     backendruntime.Config
}

func DefaultConfig() Config {
	backendConfig, _ := backendruntime.LoadConfigFromEnv(func(string) (string, bool) {
		return "", false
	})

	return Config{
		BindAddr:          defaultBindAddr,
		MetricsAddr:       defaultMetricsAddr,
		ShutdownTimeout:   defaultShutdownTimeout,
		ReadHeaderTimeout: defaultReadHeaderTimeout,
		SessionLeaseTTL:   defaultSessionLeaseTTL,
		SessionSweep:      defaultSessionSweep,
		HeartbeatTimeout:  defaultHeartbeatTimeout,
		WarmIdleTimeout:   defaultWarmIdleTTL,
		CleanupInterval:   defaultCleanupInterval,
		AbandonedStreamTT: defaultAbandonedStreamTT,
		TLSReloadInterval: defaultTLSReloadInterval,
		BackendConfig:     backendConfig,
	}
}

func LoadConfigFromEnv() (Config, error) {
	cfg := DefaultConfig()
	if v := os.Getenv("RELAY_BIND_ADDR"); v != "" {
		cfg.BindAddr = v
	}
	if v := os.Getenv("RELAY_METRICS_ADDR"); v != "" {
		cfg.MetricsAddr = v
	}
	if v := os.Getenv("RELAY_SESSION_LEASE_TTL"); v != "" {
		duration, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("RELAY_SESSION_LEASE_TTL must be valid duration: %w", err)
		}
		cfg.SessionLeaseTTL = duration
	}
	if v := os.Getenv("RELAY_SESSION_SWEEP_INTERVAL"); v != "" {
		duration, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("RELAY_SESSION_SWEEP_INTERVAL must be valid duration: %w", err)
		}
		cfg.SessionSweep = duration
	}
	if v := os.Getenv("RELAY_SESSION_HEARTBEAT_TIMEOUT"); v != "" {
		duration, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("RELAY_SESSION_HEARTBEAT_TIMEOUT must be valid duration: %w", err)
		}
		cfg.HeartbeatTimeout = duration
	}
	if v := os.Getenv("RELAY_WARM_IDLE_TIMEOUT"); v != "" {
		duration, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("RELAY_WARM_IDLE_TIMEOUT must be valid duration: %w", err)
		}
		cfg.WarmIdleTimeout = duration
	}
	if v := os.Getenv("RELAY_CLEANUP_INTERVAL"); v != "" {
		duration, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("RELAY_CLEANUP_INTERVAL must be valid duration: %w", err)
		}
		cfg.CleanupInterval = duration
	}
	if v := os.Getenv("RELAY_ABANDONED_STREAM_TTL"); v != "" {
		duration, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("RELAY_ABANDONED_STREAM_TTL must be valid duration: %w", err)
		}
		cfg.AbandonedStreamTT = duration
	}
	if v := os.Getenv("RELAY_TLS_CERT_FILE"); v != "" {
		cfg.TLSCertFile = v
	}
	if v := os.Getenv("RELAY_TLS_KEY_FILE"); v != "" {
		cfg.TLSKeyFile = v
	}
	if v := os.Getenv("RELAY_TLS_CLIENT_CA_FILE"); v != "" {
		cfg.TLSClientCAFile = v
	}
	if v := os.Getenv("RELAY_TLS_REQUIRE_CLIENT_CERT"); v != "" {
		parsed, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("RELAY_TLS_REQUIRE_CLIENT_CERT must be bool: %w", err)
		}
		cfg.TLSRequireClient = parsed
	}
	if v := os.Getenv("RELAY_TLS_RELOAD_INTERVAL"); v != "" {
		duration, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("RELAY_TLS_RELOAD_INTERVAL must be valid duration: %w", err)
		}
		cfg.TLSReloadInterval = duration
	}
	if v := os.Getenv("RELAY_LIMIT_MAX_GLOBAL_STREAMS"); v != "" {
		parsed, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("RELAY_LIMIT_MAX_GLOBAL_STREAMS must be integer: %w", err)
		}
		cfg.Limits.MaxConcurrentGlobal = parsed
	}
	if v := os.Getenv("RELAY_LIMIT_MAX_TENANT_STREAMS"); v != "" {
		parsed, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("RELAY_LIMIT_MAX_TENANT_STREAMS must be integer: %w", err)
		}
		cfg.Limits.MaxConcurrentPerTenant = parsed
	}
	if v := os.Getenv("RELAY_LIMIT_MAX_SESSION_STREAMS"); v != "" {
		parsed, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("RELAY_LIMIT_MAX_SESSION_STREAMS must be integer: %w", err)
		}
		cfg.Limits.MaxConcurrentPerSession = parsed
	}
	if v := os.Getenv("RELAY_LIMIT_MAX_OPEN_PER_MIN_IDENTITY"); v != "" {
		parsed, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("RELAY_LIMIT_MAX_OPEN_PER_MIN_IDENTITY must be integer: %w", err)
		}
		cfg.Limits.MaxOpenPerMinuteIdentity = parsed
	}

	backendConfig, err := backendruntime.LoadConfig()
	if err != nil {
		return Config{}, fmt.Errorf("load control backend config: %w", err)
	}
	cfg.BackendConfig = backendConfig

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	if err := validateAddr("RELAY_BIND_ADDR", c.BindAddr); err != nil {
		return err
	}
	if err := validateAddr("RELAY_METRICS_ADDR", c.MetricsAddr); err != nil {
		return err
	}
	if c.ShutdownTimeout <= 0 {
		return fmt.Errorf("shutdown timeout must be positive")
	}
	if c.ReadHeaderTimeout <= 0 {
		return fmt.Errorf("read header timeout must be positive")
	}
	if c.SessionLeaseTTL <= 0 {
		return fmt.Errorf("session lease ttl must be positive")
	}
	if c.SessionSweep <= 0 {
		return fmt.Errorf("session sweep interval must be positive")
	}
	if c.HeartbeatTimeout <= 0 {
		return fmt.Errorf("session heartbeat timeout must be positive")
	}
	if c.WarmIdleTimeout <= 0 {
		return fmt.Errorf("warm idle timeout must be positive")
	}
	if c.CleanupInterval <= 0 {
		return fmt.Errorf("cleanup interval must be positive")
	}
	if c.AbandonedStreamTT <= 0 {
		return fmt.Errorf("abandoned stream ttl must be positive")
	}
	hasTLSCert := c.TLSCertFile != ""
	hasTLSKey := c.TLSKeyFile != ""
	if hasTLSCert != hasTLSKey {
		return fmt.Errorf("tls cert and key files must both be set")
	}
	if c.TLSRequireClient && c.TLSClientCAFile == "" {
		return fmt.Errorf("tls client CA file is required when mTLS is enabled")
	}
	if hasTLSCert && c.TLSReloadInterval <= 0 {
		return fmt.Errorf("tls reload interval must be positive when tls is enabled")
	}
	if c.Limits.MaxConcurrentGlobal < 0 {
		return fmt.Errorf("max global streams must be >= 0")
	}
	if c.Limits.MaxConcurrentPerTenant < 0 {
		return fmt.Errorf("max tenant streams must be >= 0")
	}
	if c.Limits.MaxConcurrentPerSession < 0 {
		return fmt.Errorf("max session streams must be >= 0")
	}
	if c.Limits.MaxOpenPerMinuteIdentity < 0 {
		return fmt.Errorf("max open per minute identity must be >= 0")
	}
	if _, err := backendruntime.LoadConfigFromEnv(func(key string) (string, bool) {
		switch key {
		case "CONTROL_BACKEND_MODE":
			return string(c.BackendConfig.Mode), true
		case "CONTROL_BACKEND_ENDPOINT":
			return c.BackendConfig.Endpoint, true
		case "CONTROL_BACKEND_TOKEN":
			return c.BackendConfig.ControlToken, true
		case "CONTROL_BACKEND_CLIENT_ID":
			return c.BackendConfig.ClientID, true
		case "CONTROL_BACKEND_QUERY_TIMEOUT":
			return c.BackendConfig.Timeouts.Query.String(), true
		case "CONTROL_BACKEND_MUTATION_TIMEOUT":
			return c.BackendConfig.Timeouts.Mutation.String(), true
		case "CONTROL_BACKEND_SUBSCRIPTION_OPEN_TIMEOUT":
			return c.BackendConfig.Timeouts.SubscriptionOpen.String(), true
		case "CONTROL_BACKEND_HEALTH_TIMEOUT":
			return c.BackendConfig.Timeouts.Health.String(), true
		case "CONTROL_BACKEND_RECONNECT_INITIAL_BACKOFF":
			return c.BackendConfig.Reconnect.InitialBackoff.String(), true
		case "CONTROL_BACKEND_RECONNECT_MAX_BACKOFF":
			return c.BackendConfig.Reconnect.MaxBackoff.String(), true
		case "CONTROL_BACKEND_RECONNECT_MAX_ATTEMPTS":
			return fmt.Sprintf("%d", c.BackendConfig.Reconnect.MaxAttempts), true
		case "CONTROL_BACKEND_RECONNECT_JITTER":
			return fmt.Sprintf("%g", c.BackendConfig.Reconnect.JitterFraction), true
		default:
			return "", false
		}
	}); err != nil {
		return fmt.Errorf("invalid control backend config: %w", err)
	}
	return nil
}

func validateAddr(name, addr string) error {
	if _, _, err := net.SplitHostPort(addr); err != nil {
		return fmt.Errorf("%s must be host:port: %w", name, err)
	}
	return nil
}
