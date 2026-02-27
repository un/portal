package runtime

import (
	"context"
	"sort"
	"sync"
	"testing"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type harnessDialer struct {
	mu sync.Mutex

	attempts    int
	failFirst   bool
	dialLatency time.Duration
}

func (d *harnessDialer) OpenPath(ctx context.Context, _ Mapping) error {
	d.mu.Lock()
	d.attempts++
	attempt := d.attempts
	d.mu.Unlock()

	if d.dialLatency > 0 {
		timer := time.NewTimer(d.dialLatency)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}

	if d.failFirst && attempt == 1 {
		return controlbackend.NewBackendError("open", controlbackend.ErrorUnavailable, "transient", nil)
	}

	return nil
}

func (d *harnessDialer) Attempts() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.attempts
}

func BenchmarkOnDemandFirstConnectLatency(b *testing.B) {
	b.ReportAllocs()

	mapping := Mapping{ID: "bench-first-connect", LocalPort: 3000}
	samples := make([]time.Duration, 0, b.N)

	for i := 0; i < b.N; i++ {
		dialer := &harnessDialer{failFirst: true, dialLatency: 120 * time.Millisecond}
		connector := NewOnDemandConnector(dialer, 2*time.Second)

		start := time.Now()
		if err := connector.Connect(context.Background(), mapping); err != nil {
			b.Fatalf("connect failed: %v", err)
		}
		samples = append(samples, time.Since(start))
	}

	reportLatencyMetrics(b, samples)
}

func BenchmarkOnDemandWarmIdleReuseLatency(b *testing.B) {
	b.ReportAllocs()

	mapping := Mapping{ID: "bench-warm-reuse", LocalPort: 3001}
	dialer := &harnessDialer{dialLatency: 120 * time.Millisecond}
	connector := NewOnDemandConnector(dialer, 2*time.Second)

	if err := connector.Connect(context.Background(), mapping); err != nil {
		b.Fatalf("initial connect failed: %v", err)
	}
	connector.OnStreamClosed(mapping.ID)

	samples := make([]time.Duration, 0, b.N)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		start := time.Now()
		if err := connector.Connect(context.Background(), mapping); err != nil {
			b.Fatalf("warm connect failed: %v", err)
		}
		samples = append(samples, time.Since(start))
		connector.OnStreamClosed(mapping.ID)
	}

	b.StopTimer()
	if dialer.Attempts() != 1 {
		b.Fatalf("expected warm path to avoid redial, got %d attempts", dialer.Attempts())
	}

	reportLatencyMetrics(b, samples)
}

func reportLatencyMetrics(b *testing.B, samples []time.Duration) {
	if len(samples) == 0 {
		return
	}

	sorted := append([]time.Duration(nil), samples...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i] < sorted[j]
	})

	b.ReportMetric(float64(durationPercentile(sorted, 0.50).Microseconds())/1000, "p50_ms")
	b.ReportMetric(float64(durationPercentile(sorted, 0.95).Microseconds())/1000, "p95_ms")
	b.ReportMetric(float64(durationPercentile(sorted, 0.99).Microseconds())/1000, "p99_ms")
}

func durationPercentile(sorted []time.Duration, percentile float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	if percentile <= 0 {
		return sorted[0]
	}
	if percentile >= 1 {
		return sorted[len(sorted)-1]
	}

	index := int(percentile * float64(len(sorted)-1))
	return sorted[index]
}
