package runtime

import (
	"context"
	"fmt"
	"slices"
	"time"
)

type ServerPortScanner interface {
	ListOpenPorts(ctx context.Context) ([]uint16, error)
}

type ServerPortPublisher interface {
	PublishCandidatePorts(ctx context.Context, ports []uint16) error
}

type ServerPortDiscovery struct {
	Scanner        ServerPortScanner
	Publisher      ServerPortPublisher
	PollInterval   time.Duration
	DebounceWindow time.Duration

	now          func() time.Time
	publishedKey string
	pendingKey   string
	pendingPorts []uint16
	initialized  bool
	lastPublish  time.Time
}

func NewServerPortDiscovery(scanner ServerPortScanner, publisher ServerPortPublisher) *ServerPortDiscovery {
	return &ServerPortDiscovery{
		Scanner:        scanner,
		Publisher:      publisher,
		PollInterval:   15 * time.Second,
		DebounceWindow: 3 * time.Second,
		now:            time.Now,
	}
}

func (d *ServerPortDiscovery) Run(ctx context.Context) error {
	if d == nil || d.Scanner == nil || d.Publisher == nil {
		return fmt.Errorf("server port discovery dependencies are required")
	}
	if d.PollInterval <= 0 {
		d.PollInterval = 15 * time.Second
	}
	if d.now == nil {
		d.now = time.Now
	}

	for {
		ports, err := d.Scanner.ListOpenPorts(ctx)
		if err != nil {
			return fmt.Errorf("scan open ports: %w", err)
		}
		if err := d.Observe(ctx, ports); err != nil {
			return err
		}

		timer := time.NewTimer(d.PollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
}

func (d *ServerPortDiscovery) Observe(ctx context.Context, ports []uint16) error {
	if d == nil || d.Publisher == nil {
		return fmt.Errorf("port publisher is required")
	}
	if d.now == nil {
		d.now = time.Now
	}

	now := d.now()
	if err := d.flushPending(ctx, now); err != nil {
		return err
	}

	normalized := normalizePorts(ports)
	key := portsKey(normalized)

	if !d.initialized {
		return d.publish(ctx, normalized, key, now)
	}

	if key == d.publishedKey {
		d.pendingKey = ""
		d.pendingPorts = nil
		return nil
	}

	if d.DebounceWindow <= 0 || now.Sub(d.lastPublish) >= d.DebounceWindow {
		return d.publish(ctx, normalized, key, now)
	}

	d.pendingKey = key
	d.pendingPorts = normalized
	return nil
}

func (d *ServerPortDiscovery) flushPending(ctx context.Context, now time.Time) error {
	if d.pendingKey == "" {
		return nil
	}
	if d.DebounceWindow > 0 && now.Sub(d.lastPublish) < d.DebounceWindow {
		return nil
	}
	return d.publish(ctx, d.pendingPorts, d.pendingKey, now)
}

func (d *ServerPortDiscovery) publish(ctx context.Context, ports []uint16, key string, now time.Time) error {
	if err := d.Publisher.PublishCandidatePorts(ctx, append([]uint16{}, ports...)); err != nil {
		return fmt.Errorf("publish candidate ports: %w", err)
	}
	d.publishedKey = key
	d.lastPublish = now
	d.initialized = true
	d.pendingKey = ""
	d.pendingPorts = nil
	return nil
}

func normalizePorts(ports []uint16) []uint16 {
	if len(ports) == 0 {
		return []uint16{}
	}

	unique := map[uint16]struct{}{}
	for _, port := range ports {
		if port == 0 {
			continue
		}
		unique[port] = struct{}{}
	}

	normalized := make([]uint16, 0, len(unique))
	for port := range unique {
		normalized = append(normalized, port)
	}
	slices.Sort(normalized)
	return normalized
}

func portsKey(ports []uint16) string {
	return fmt.Sprintf("%v", ports)
}
