package runtime

import (
	"context"
	"errors"
	"math/rand"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type BackoffConfig struct {
	Base   time.Duration
	Max    time.Duration
	Factor float64
	Jitter float64
}

type Reconnector struct {
	config BackoffConfig
	sleep  func(context.Context, time.Duration) error
	random func() float64
}

func NewReconnector(config BackoffConfig) *Reconnector {
	if config.Base <= 0 {
		config.Base = 200 * time.Millisecond
	}
	if config.Max <= 0 || config.Max < config.Base {
		config.Max = 5 * time.Second
	}
	if config.Factor < 1.1 {
		config.Factor = 2
	}
	if config.Jitter < 0 {
		config.Jitter = 0
	}
	if config.Jitter > 1 {
		config.Jitter = 1
	}

	return &Reconnector{
		config: config,
		sleep: func(ctx context.Context, d time.Duration) error {
			timer := time.NewTimer(d)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
				return nil
			}
		},
		random: rand.Float64,
	}
}

func (r *Reconnector) Run(ctx context.Context, op func(context.Context) error) error {
	if r == nil {
		r = NewReconnector(BackoffConfig{})
	}

	delay := r.config.Base
	for {
		err := op(ctx)
		if err == nil {
			return nil
		}

		if errors.Is(err, context.Canceled) {
			return err
		}

		retry := retryCategoryForError(err)
		switch retry {
		case controlbackend.RetryNever:
			return err
		case controlbackend.RetryImmediate:
			continue
		}

		sleepDelay := r.jitteredDelay(delay)
		if sleepErr := r.sleep(ctx, sleepDelay); sleepErr != nil {
			return sleepErr
		}

		next := time.Duration(float64(delay) * r.config.Factor)
		if next > r.config.Max {
			next = r.config.Max
		}
		delay = next
	}
}

func (r *Reconnector) jitteredDelay(base time.Duration) time.Duration {
	if r == nil || r.config.Jitter <= 0 {
		return base
	}

	rnd := r.random
	if rnd == nil {
		rnd = rand.Float64
	}

	multiplier := 1 - r.config.Jitter + (2 * r.config.Jitter * rnd())
	if multiplier < 0 {
		multiplier = 0
	}

	jittered := time.Duration(float64(base) * multiplier)
	if jittered <= 0 {
		return time.Millisecond
	}

	return jittered
}

func retryCategoryForError(err error) controlbackend.RetryCategory {
	var backendErr *controlbackend.BackendError
	if errors.As(err, &backendErr) {
		if backendErr.Retry == "" {
			return controlbackend.RetryCategoryForCode(backendErr.Code)
		}
		return backendErr.Retry
	}

	wrapped := controlbackend.WrapError("reconnect", err)
	if wrapped == nil {
		return controlbackend.RetryBackoff
	}
	return wrapped.Retry
}
