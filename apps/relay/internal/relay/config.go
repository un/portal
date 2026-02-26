package relay

import (
	"fmt"
	"net"
	"os"
	"time"
)

const (
	defaultBindAddr          = "0.0.0.0:9443"
	defaultMetricsAddr       = "127.0.0.1:9100"
	defaultShutdownTimeout   = 5 * time.Second
	defaultReadHeaderTimeout = 5 * time.Second
)

type Config struct {
	BindAddr          string
	MetricsAddr       string
	ShutdownTimeout   time.Duration
	ReadHeaderTimeout time.Duration
}

func DefaultConfig() Config {
	return Config{
		BindAddr:          defaultBindAddr,
		MetricsAddr:       defaultMetricsAddr,
		ShutdownTimeout:   defaultShutdownTimeout,
		ReadHeaderTimeout: defaultReadHeaderTimeout,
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
	return nil
}

func validateAddr(name, addr string) error {
	if _, _, err := net.SplitHostPort(addr); err != nil {
		return fmt.Errorf("%s must be host:port: %w", name, err)
	}
	return nil
}
