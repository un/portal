package convex

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"time"

	convexgo "github.com/get-convex/convex-go/convex"
	controlbackend "github.com/un/portal/packages/control-backend"
)

func TestConvexE2ELiveConnectivityAndMutation(t *testing.T) {
	harness := requireLiveHarness(t, false)

	status, err := harness.Adapter.Health(context.Background())
	if err != nil {
		t.Fatalf("health probe failed: %v", err)
	}
	if !status.Reachable || !status.Authenticated {
		t.Fatalf("expected reachable+authenticated health status, got %+v", status)
	}

	leaseID := uniqueLeaseID("live-health")
	lease, err := harness.Adapter.RenewLease(context.Background(), controlbackend.LeaseRenewal{
		LeaseID:   leaseID,
		NodeID:    harness.Identity.NodeID,
		TTLSecond: 15,
	})
	if err != nil {
		t.Fatalf("renew lease mutation failed: %v", err)
	}
	if lease.LeaseID == "" {
		t.Fatalf("expected lease id in mutation response")
	}
}

func TestConvexLiveReplayAndCursor(t *testing.T) {
	harness := requireLiveHarness(t, true)

	baseClient, err := NewClientFactory().Build(ClientConfig{
		DeploymentURL: harness.Endpoint,
		Token:         harness.Token,
		ClientID:      "control-backend-live-replay-tests",
	})
	if err != nil {
		t.Fatalf("failed to construct live client: %v", err)
	}

	flakyAdapter := NewAdapterWithOptions(newLiveFlakySubscribeClient(baseClient), harness.Token, AdapterOptions{
		Timeouts: TimeoutPolicy{
			Query:            5 * time.Second,
			Mutation:         5 * time.Second,
			SubscriptionOpen: 5 * time.Second,
			Health:           3 * time.Second,
		},
		Reconnect: ReconnectPolicy{
			InitialBackoff: 200 * time.Millisecond,
			MaxBackoff:     500 * time.Millisecond,
			MaxAttempts:    4,
			JitterFraction: 0,
		},
	})

	scope := harness.Scope
	scope.NodeID = harness.RouteKey.ServerNodeID
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := flakyAdapter.Subscribe(ctx, scope)
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}

	leaseID := uniqueLeaseID("live-replay")
	if err := flakyAdapter.UpsertActivePort(context.Background(), controlbackend.ActivePort{
		Key:        harness.RouteKey,
		Advertiser: harness.Advertiser,
		LeaseID:    leaseID,
	}); err != nil {
		t.Fatalf("seed upsert failed: %v", err)
	}
	defer func() {
		_ = flakyAdapter.DeleteActivePort(context.Background(), harness.RouteKey, harness.Advertiser)
	}()

	first := waitForTopic(t, stream, map[string]struct{}{"active-port.upsert": {}}, 10*time.Second)
	firstVersion := mustParseVersion(t, first.Version)

	if err := flakyAdapter.DeleteActivePort(context.Background(), harness.RouteKey, harness.Advertiser); err != nil {
		t.Fatalf("delete event generation failed: %v", err)
	}
	if err := flakyAdapter.UpsertActivePort(context.Background(), controlbackend.ActivePort{
		Key:        harness.RouteKey,
		Advertiser: harness.Advertiser,
		LeaseID:    uniqueLeaseID("live-replay-next"),
	}); err != nil {
		t.Fatalf("upsert event generation failed: %v", err)
	}

	seen := []controlbackend.Event{}
	deadline := time.After(12 * time.Second)
	for len(seen) < 2 {
		select {
		case event, ok := <-stream:
			if !ok {
				t.Fatalf("stream closed before replay events arrived")
			}
			if event.Topic != "active-port.delete" && event.Topic != "active-port.upsert" {
				continue
			}
			version := mustParseVersion(t, event.Version)
			if version <= firstVersion {
				t.Fatalf("expected replay/live event version > cursor (%d), got %d", firstVersion, version)
			}
			if len(seen) > 0 {
				prior := mustParseVersion(t, seen[len(seen)-1].Version)
				if version <= prior {
					t.Fatalf("expected strictly increasing versions across reconnect, got prior=%d current=%d", prior, version)
				}
			}
			seen = append(seen, event)
		case <-deadline:
			t.Fatalf("timed out waiting for replay events")
		}
	}
}

type liveFlakySubscribeClient struct {
	base ConvexClient

	mu             sync.Mutex
	subscribeCalls int
}

func newLiveFlakySubscribeClient(base ConvexClient) *liveFlakySubscribeClient {
	return &liveFlakySubscribeClient{base: base}
}

func (c *liveFlakySubscribeClient) Query(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error) {
	return c.base.Query(ctx, name, args)
}

func (c *liveFlakySubscribeClient) Mutation(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error) {
	return c.base.Mutation(ctx, name, args)
}

func (c *liveFlakySubscribeClient) Subscribe(ctx context.Context, name string, args map[string]any) (*convexgo.QuerySubscription, error) {
	c.mu.Lock()
	c.subscribeCalls++
	call := c.subscribeCalls
	c.mu.Unlock()

	if call == 2 {
		return nil, context.DeadlineExceeded
	}

	subscription, err := c.base.Subscribe(ctx, name, args)
	if err != nil {
		return nil, err
	}

	if call != 1 {
		return subscription, nil
	}

	updates := make(chan convexgo.Value, 1)
	go func() {
		defer close(updates)
		select {
		case <-ctx.Done():
			return
		case update, ok := <-subscription.Updates():
			if !ok {
				return
			}
			updates <- update
			return
		}
	}()

	return &convexgo.QuerySubscription{UpdatesCh: updates}, nil
}

func waitForTopic(t *testing.T, stream <-chan controlbackend.Event, topics map[string]struct{}, timeout time.Duration) controlbackend.Event {
	t.Helper()

	deadline := time.After(timeout)
	for {
		select {
		case event, ok := <-stream:
			if !ok {
				t.Fatalf("stream closed while waiting for topic")
			}
			if _, ok := topics[event.Topic]; ok {
				return event
			}
		case <-deadline:
			t.Fatalf("timed out waiting for topic")
		}
	}
}

func mustParseVersion(t *testing.T, raw string) uint64 {
	t.Helper()

	version, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		t.Fatalf("invalid version %q: %v", raw, err)
	}
	return version
}
