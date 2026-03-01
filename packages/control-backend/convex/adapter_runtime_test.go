package convex

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	convexgo "github.com/get-convex/convex-go/convex"
	controlbackend "github.com/un/portal/packages/control-backend"
)

type runtimeStubClient struct {
	queryFn     func(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error)
	mutationFn  func(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error)
	subscribeFn func(ctx context.Context, name string, args map[string]any) (*convexgo.QuerySubscription, error)
}

func (s runtimeStubClient) Query(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error) {
	if s.queryFn != nil {
		return s.queryFn(ctx, name, args)
	}
	return convexgo.Success(convexgo.NewValue(identityDTO{OrgID: "org_01", NodeID: "node_01", Subject: "subject_01"})), nil
}

func (s runtimeStubClient) Mutation(ctx context.Context, name string, args map[string]any) (convexgo.FunctionResult, error) {
	if s.mutationFn != nil {
		return s.mutationFn(ctx, name, args)
	}
	return convexgo.Success(convexgo.NewValue(map[string]any{"ok": true})), nil
}

func (s runtimeStubClient) Subscribe(ctx context.Context, name string, args map[string]any) (*convexgo.QuerySubscription, error) {
	if s.subscribeFn != nil {
		return s.subscribeFn(ctx, name, args)
	}
	updates := make(chan convexgo.Value)
	close(updates)
	return &convexgo.QuerySubscription{UpdatesCh: updates}, nil
}

func TestAdapterQueryTimeoutPolicy(t *testing.T) {
	t.Parallel()

	adapter := NewAdapterWithOptions(runtimeStubClient{queryFn: func(ctx context.Context, _ string, _ map[string]any) (convexgo.FunctionResult, error) {
		<-ctx.Done()
		return convexgo.Failure(ctx.Err()), ctx.Err()
	}}, "token_control", AdapterOptions{Timeouts: TimeoutPolicy{Query: 10 * time.Millisecond, Mutation: time.Second, SubscriptionOpen: time.Second, Health: time.Second}})

	_, err := adapter.ValidateSession(context.Background(), "token_control")
	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != controlbackend.ErrorTimeout {
		t.Fatalf("expected timeout code, got %s", backendErr.Code)
	}
}

func TestAdapterMutationHonorsContextCancellation(t *testing.T) {
	t.Parallel()

	adapter := NewAdapterWithOptions(runtimeStubClient{mutationFn: func(ctx context.Context, _ string, _ map[string]any) (convexgo.FunctionResult, error) {
		<-ctx.Done()
		return convexgo.Failure(ctx.Err()), ctx.Err()
	}}, "token_control", AdapterOptions{Timeouts: TimeoutPolicy{Query: time.Second, Mutation: time.Second, SubscriptionOpen: time.Second, Health: time.Second}})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := adapter.UpsertActivePort(ctx, controlbackend.ActivePort{Key: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}, Advertiser: "node_01"})
	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != controlbackend.ErrorUnavailable {
		t.Fatalf("expected unavailable code for canceled context, got %s", backendErr.Code)
	}
}

func TestAdapterReconnectPolicyHasBoundedAttempts(t *testing.T) {
	t.Parallel()

	var (
		mu             sync.Mutex
		subscribeCalls int
		delays         []time.Duration
	)

	adapter := NewAdapterWithOptions(runtimeStubClient{subscribeFn: func(_ context.Context, _ string, _ map[string]any) (*convexgo.QuerySubscription, error) {
		mu.Lock()
		defer mu.Unlock()
		subscribeCalls++
		if subscribeCalls == 1 {
			updates := make(chan convexgo.Value)
			close(updates)
			return &convexgo.QuerySubscription{UpdatesCh: updates}, nil
		}
		return nil, context.DeadlineExceeded
	}}, "token_control", AdapterOptions{
		Timeouts:  TimeoutPolicy{Query: time.Second, Mutation: time.Second, SubscriptionOpen: time.Second, Health: time.Second},
		Reconnect: ReconnectPolicy{InitialBackoff: time.Millisecond, MaxBackoff: 2 * time.Millisecond, MaxAttempts: 3, JitterFraction: 0},
		sleep: func(_ context.Context, delay time.Duration) error {
			mu.Lock()
			delays = append(delays, delay)
			mu.Unlock()
			return nil
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stream, err := adapter.Subscribe(ctx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}

	select {
	case _, ok := <-stream:
		if ok {
			t.Fatalf("expected stream close after reconnect retries")
		}
	case <-time.After(time.Second):
		t.Fatalf("timed out waiting for stream close")
	}

	mu.Lock()
	defer mu.Unlock()
	if subscribeCalls != 4 {
		t.Fatalf("expected 4 subscribe calls (initial + 3 retries), got %d", subscribeCalls)
	}
	if len(delays) != 2 {
		t.Fatalf("expected 2 retry delays, got %d", len(delays))
	}
	if delays[0] != time.Millisecond || delays[1] != 2*time.Millisecond {
		t.Fatalf("unexpected retry delays: %v", delays)
	}
}

func TestAdapterTelemetryHooks(t *testing.T) {
	t.Parallel()

	operations := []OperationTelemetry{}
	retries := []RetryTelemetry{}
	subscriptions := []SubscriptionTelemetry{}
	mu := sync.Mutex{}

	adapter := NewAdapterWithOptions(runtimeStubClient{}, "token_control", AdapterOptions{
		Timeouts:  TimeoutPolicy{Query: time.Second, Mutation: time.Second, SubscriptionOpen: time.Second, Health: time.Second},
		Reconnect: ReconnectPolicy{InitialBackoff: time.Millisecond, MaxBackoff: time.Millisecond, MaxAttempts: 1, JitterFraction: 0},
		Telemetry: TelemetryHooks{
			Operation: func(event OperationTelemetry) {
				mu.Lock()
				defer mu.Unlock()
				operations = append(operations, event)
			},
			Retry: func(event RetryTelemetry) {
				mu.Lock()
				defer mu.Unlock()
				retries = append(retries, event)
			},
			Subscription: func(event SubscriptionTelemetry) {
				mu.Lock()
				defer mu.Unlock()
				subscriptions = append(subscriptions, event)
			},
		},
	})

	if _, err := adapter.ValidateSession(context.Background(), "token_any"); err != nil {
		t.Fatalf("validate session failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	stream, err := adapter.Subscribe(ctx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}
	cancel()
	select {
	case <-stream:
	case <-time.After(time.Second):
		t.Fatalf("timed out waiting for stream close")
	}

	mu.Lock()
	defer mu.Unlock()
	if len(operations) == 0 {
		t.Fatalf("expected operation telemetry events")
	}
	if len(subscriptions) == 0 {
		t.Fatalf("expected subscription telemetry events")
	}
	if len(retries) != 0 {
		t.Fatalf("expected no retry telemetry events, got %d", len(retries))
	}
	if operations[0].Operation == "" || operations[0].Outcome == "" {
		t.Fatalf("unexpected operation telemetry payload: %+v", operations[0])
	}
}
