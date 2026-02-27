package relay

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"net"
	"sort"
	"sync"
	"testing"
	"time"
)

func BenchmarkDataForwarderThroughput(b *testing.B) {
	b.ReportAllocs()

	const payloadSize = 512 * 1024
	payload := bytes.Repeat([]byte("x"), payloadSize)
	totalBytes := float64(payloadSize * 2)
	b.SetBytes(int64(totalBytes))

	forwarder := NewDataForwarder()
	throughputSamples := make([]float64, 0, b.N)

	for i := 0; i < b.N; i++ {
		client, relayLeft := net.Pipe()
		server, relayRight := net.Pipe()

		ctx, cancel := context.WithCancel(context.Background())
		errCh := make(chan error, 1)
		go func() {
			errCh <- forwarder.Forward(ctx, relayLeft, relayRight)
		}()

		start := time.Now()

		var wg sync.WaitGroup
		wg.Add(4)

		errResult := make(chan error, 4)

		go func() {
			defer wg.Done()
			_, err := io.Copy(client, bytes.NewReader(payload))
			errResult <- err
		}()
		go func() {
			defer wg.Done()
			_, err := io.Copy(server, bytes.NewReader(payload))
			errResult <- err
		}()
		go func() {
			defer wg.Done()
			_, err := io.CopyN(io.Discard, client, int64(payloadSize))
			errResult <- err
		}()
		go func() {
			defer wg.Done()
			_, err := io.CopyN(io.Discard, server, int64(payloadSize))
			errResult <- err
		}()

		done := make(chan struct{})
		go func() {
			wg.Wait()
			close(done)
		}()

		select {
		case <-done:
		case <-time.After(5 * time.Second):
			cancel()
			b.Fatal("throughput benchmark timed out")
		}

		close(errResult)
		for err := range errResult {
			if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed) {
				cancel()
				b.Fatalf("throughput copy error: %v", err)
			}
		}

		elapsed := time.Since(start)
		throughputSamples = append(throughputSamples, mibPerSecond(totalBytes, elapsed))

		cancel()
		if err := <-errCh; err != nil && !errors.Is(err, context.Canceled) {
			b.Fatalf("forwarder error: %v", err)
		}

		_ = client.Close()
		_ = server.Close()
		_ = relayLeft.Close()
		_ = relayRight.Close()
	}

	reportThroughputMetrics(b, throughputSamples)
}

func reportThroughputMetrics(b *testing.B, samples []float64) {
	if len(samples) == 0 {
		return
	}

	sorted := append([]float64(nil), samples...)
	sort.Float64s(sorted)

	b.ReportMetric(floatPercentile(sorted, 0.50), "p50_mib_s")
	b.ReportMetric(floatPercentile(sorted, 0.95), "p95_mib_s")
	b.ReportMetric(floatPercentile(sorted, 0.99), "p99_mib_s")
}

func floatPercentile(sorted []float64, percentile float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if percentile <= 0 {
		return sorted[0]
	}
	if percentile >= 1 {
		return sorted[len(sorted)-1]
	}

	index := int(math.Round(percentile * float64(len(sorted)-1)))
	if index < 0 {
		index = 0
	}
	if index >= len(sorted) {
		index = len(sorted) - 1
	}
	return sorted[index]
}

func mibPerSecond(totalBytes float64, elapsed time.Duration) float64 {
	if elapsed <= 0 {
		return 0
	}
	return (totalBytes / elapsed.Seconds()) / (1024 * 1024)
}
