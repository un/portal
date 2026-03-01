package relay

import (
	"context"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	backendruntime "github.com/un/portal/packages/control-backend/runtime"
)

func TestConfigValidate(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig()
	cfg.BindAddr = "invalid"

	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestServiceStartAndShutdown(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig()
	cfg.BindAddr = "127.0.0.1:0"
	cfg.MetricsAddr = "127.0.0.1:0"

	service, err := NewService(cfg, LifecycleHooks{})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := service.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}

	if service.RelayAddr() == "" {
		t.Fatalf("relay address must be set")
	}
	if service.MetricsAddr() == "" {
		t.Fatalf("metrics address must be set")
	}

	assertHealthz(t, "http://"+service.RelayAddr()+"/healthz")
	assertHealthz(t, "http://"+service.MetricsAddr()+"/healthz")

	if err := service.Shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

func TestServiceLifecycleHooks(t *testing.T) {
	t.Parallel()

	var started atomic.Bool
	var stopped atomic.Bool

	cfg := DefaultConfig()
	cfg.BindAddr = "127.0.0.1:0"
	cfg.MetricsAddr = "127.0.0.1:0"

	service, err := NewService(cfg, LifecycleHooks{
		OnStart: func(context.Context) error {
			started.Store(true)
			return nil
		},
		OnStop: func(context.Context) error {
			stopped.Store(true)
			return nil
		},
	})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	if err := service.Start(context.Background()); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := service.Shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}

	if !started.Load() {
		t.Fatalf("expected start hook to run")
	}
	if !stopped.Load() {
		t.Fatalf("expected stop hook to run")
	}
}

func TestServiceConstructsControlBackendFromConfig(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig()
	cfg.BindAddr = "127.0.0.1:0"
	cfg.MetricsAddr = "127.0.0.1:0"
	cfg.BackendConfig = backendruntime.Config{
		Mode:         backendruntime.ModeMock,
		Endpoint:     "http://localhost:3210",
		ControlToken: "mock-token",
		ClientID:     "relay-test",
		Timeouts: backendruntime.TimeoutPolicy{
			Query:            time.Second,
			Mutation:         time.Second,
			SubscriptionOpen: time.Second,
			Health:           time.Second,
		},
		Reconnect: backendruntime.ReconnectPolicy{
			InitialBackoff: 10 * time.Millisecond,
			MaxBackoff:     time.Second,
			MaxAttempts:    1,
			JitterFraction: 0,
		},
	}

	service, err := NewService(cfg, LifecycleHooks{})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	if service.backend == nil {
		t.Fatalf("expected control backend to be wired")
	}
	if service.authHandshake == nil {
		t.Fatalf("expected auth handshake to be wired")
	}
}

func TestServiceRejectsInvalidControlBackendConfig(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig()
	cfg.BackendConfig = backendruntime.Config{
		Mode:         backendruntime.ModeLive,
		Endpoint:     "https://convex.example",
		ControlToken: "",
		ClientID:     "relay-test",
		Timeouts: backendruntime.TimeoutPolicy{
			Query:            time.Second,
			Mutation:         time.Second,
			SubscriptionOpen: time.Second,
			Health:           time.Second,
		},
		Reconnect: backendruntime.ReconnectPolicy{
			InitialBackoff: 10 * time.Millisecond,
			MaxBackoff:     time.Second,
			MaxAttempts:    1,
			JitterFraction: 0,
		},
	}

	if _, err := NewService(cfg, LifecycleHooks{}); err == nil {
		t.Fatalf("expected invalid live backend config error")
	}
}

func assertHealthz(t *testing.T, url string) {
	t.Helper()

	client := &http.Client{Timeout: 2 * time.Second}
	res, err := client.Get(url)
	if err != nil {
		t.Fatalf("health request failed %s: %v", url, err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 from %s, got %d", url, res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if string(body) != "ok" {
		t.Fatalf("expected ok body, got %q", string(body))
	}
}
