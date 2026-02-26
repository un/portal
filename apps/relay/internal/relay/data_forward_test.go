package relay

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"
)

func TestDataForwarderPreservesBidirectionalData(t *testing.T) {
	t.Parallel()

	client, relayLeft := net.Pipe()
	server, relayRight := net.Pipe()
	defer client.Close()
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	forwarder := NewDataForwarder()
	errCh := make(chan error, 1)
	go func() {
		errCh <- forwarder.Forward(ctx, relayLeft, relayRight)
	}()

	clientPayload := []byte("hello-from-client")
	serverPayload := []byte("hello-from-server")

	readServerDone := make(chan []byte, 1)
	go func() {
		buf := make([]byte, len(clientPayload))
		_, _ = io.ReadFull(server, buf)
		readServerDone <- buf
	}()

	readClientDone := make(chan []byte, 1)
	go func() {
		buf := make([]byte, len(serverPayload))
		_, _ = io.ReadFull(client, buf)
		readClientDone <- buf
	}()

	if _, err := client.Write(clientPayload); err != nil {
		t.Fatalf("client write: %v", err)
	}
	if _, err := server.Write(serverPayload); err != nil {
		t.Fatalf("server write: %v", err)
	}

	if got := <-readServerDone; !bytes.Equal(got, clientPayload) {
		t.Fatalf("server received %q want %q", string(got), string(clientPayload))
	}
	if got := <-readClientDone; !bytes.Equal(got, serverPayload) {
		t.Fatalf("client received %q want %q", string(got), string(serverPayload))
	}

	cancel()
	if err := <-errCh; err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("forward ended with error: %v", err)
	}
}

func TestDataForwarderDoesNotDeadlockUnderBackpressure(t *testing.T) {
	t.Parallel()

	client, relayLeft := net.Pipe()
	server, relayRight := net.Pipe()
	defer client.Close()
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	forwarder := NewDataForwarder()
	errCh := make(chan error, 1)
	go func() {
		errCh <- forwarder.Forward(ctx, relayLeft, relayRight)
	}()

	payloadA := bytes.Repeat([]byte("a"), 256*1024)
	payloadB := bytes.Repeat([]byte("b"), 256*1024)

	var wg sync.WaitGroup
	wg.Add(4)

	go func() {
		defer wg.Done()
		_, _ = client.Write(payloadA)
	}()
	go func() {
		defer wg.Done()
		_, _ = server.Write(payloadB)
	}()
	go func() {
		defer wg.Done()
		_, _ = io.CopyN(io.Discard, client, int64(len(payloadB)))
	}()
	go func() {
		defer wg.Done()
		_, _ = io.CopyN(io.Discard, server, int64(len(payloadA)))
	}()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("forwarding deadlocked under backpressure")
	}

	cancel()
	if err := <-errCh; err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("forward ended with error: %v", err)
	}
}
