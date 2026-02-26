package main

import (
	"context"
	"errors"
	"log"
	"os/signal"
	"syscall"

	"github.com/remcode/l4-tunnel/apps/relay/internal/relay"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	config, err := relay.LoadConfigFromEnv()
	if err != nil {
		log.Fatalf("load relay config: %v", err)
	}

	service, err := relay.NewService(config, relay.LifecycleHooks{})
	if err != nil {
		log.Fatalf("build relay service: %v", err)
	}

	log.Printf("relay starting bind_addr=%s metrics_addr=%s", config.BindAddr, config.MetricsAddr)
	if err := service.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatalf("relay run failed: %v", err)
	}
}
