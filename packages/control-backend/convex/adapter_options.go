package convex

import (
	"context"
	"math"
	"math/rand"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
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

type OperationTelemetry struct {
	Operation string
	Kind      string
	Duration  time.Duration
	Outcome   string
	Code      controlbackend.ErrorCode
}

type RetryTelemetry struct {
	Operation string
	Attempt   int
	Delay     time.Duration
	Code      controlbackend.ErrorCode
}

type SubscriptionTelemetry struct {
	State   string
	Cursor  string
	Attempt int
	Code    controlbackend.ErrorCode
}

type TelemetryHooks struct {
	Operation    func(event OperationTelemetry)
	Retry        func(event RetryTelemetry)
	Subscription func(event SubscriptionTelemetry)
}

type AdapterOptions struct {
	Timeouts  TimeoutPolicy
	Reconnect ReconnectPolicy
	Telemetry TelemetryHooks

	randFloat64 func() float64
	sleep       func(ctx context.Context, delay time.Duration) error
}

func normalizeAdapterOptions(options AdapterOptions) AdapterOptions {
	if options.Timeouts.Query <= 0 {
		options.Timeouts.Query = 2 * time.Second
	}
	if options.Timeouts.Mutation <= 0 {
		options.Timeouts.Mutation = 2 * time.Second
	}
	if options.Timeouts.SubscriptionOpen <= 0 {
		options.Timeouts.SubscriptionOpen = 3 * time.Second
	}
	if options.Timeouts.Health <= 0 {
		options.Timeouts.Health = options.Timeouts.Query
	}

	if options.Reconnect.InitialBackoff <= 0 {
		options.Reconnect.InitialBackoff = 50 * time.Millisecond
	}
	if options.Reconnect.MaxBackoff <= 0 {
		options.Reconnect.MaxBackoff = 2 * time.Second
	}
	if options.Reconnect.MaxBackoff < options.Reconnect.InitialBackoff {
		options.Reconnect.MaxBackoff = options.Reconnect.InitialBackoff
	}
	if options.Reconnect.MaxAttempts <= 0 {
		options.Reconnect.MaxAttempts = 10
	}
	if options.Reconnect.JitterFraction < 0 {
		options.Reconnect.JitterFraction = 0
	}
	if options.Reconnect.JitterFraction > 1 {
		options.Reconnect.JitterFraction = 1
	}

	if options.randFloat64 == nil {
		options.randFloat64 = rand.Float64
	}
	if options.sleep == nil {
		options.sleep = sleepWithContext
	}

	return options
}

func sleepWithContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func backoffDelay(policy ReconnectPolicy, attempt int, randFloat64 func() float64) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	delay := float64(policy.InitialBackoff)
	for i := 1; i < attempt; i++ {
		delay *= 2
		if delay >= float64(policy.MaxBackoff) {
			delay = float64(policy.MaxBackoff)
			break
		}
	}
	if delay > float64(policy.MaxBackoff) {
		delay = float64(policy.MaxBackoff)
	}

	jitterRange := delay * policy.JitterFraction
	if jitterRange > 0 {
		jitter := (randFloat64()*2 - 1) * jitterRange
		delay += jitter
	}

	minDelay := float64(policy.InitialBackoff)
	if delay < minDelay {
		delay = minDelay
	}
	if delay > float64(policy.MaxBackoff) {
		delay = float64(policy.MaxBackoff)
	}

	return time.Duration(math.Round(delay))
}
