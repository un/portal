package runtime

import (
	"context"
	"errors"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type BackoffConfig struct {
	Base   time.Duration
	Max    time.Duration
	Factor float64
}

type Reconnector struct {
	config BackoffConfig
	sleep  func(context.Context, time.Duration) error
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

		if sleepErr := r.sleep(ctx, delay); sleepErr != nil {
			return sleepErr
		}

		next := time.Duration(float64(delay) * r.config.Factor)
		if next > r.config.Max {
			next = r.config.Max
		}
		delay = next
	}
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
