package runtime

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
)

type StreamEndpoint interface {
	io.Reader
	io.Writer
	io.Closer
}

func BridgeStreams(ctx context.Context, left, right StreamEndpoint) error {
	errCh := make(chan error, 2)
	var once sync.Once

	cancelBoth := func() {
		once.Do(func() {
			_ = left.Close()
			_ = right.Close()
		})
	}

	go func() {
		<-ctx.Done()
		cancelBoth()
	}()

	go copyOneWay(left, right, errCh)
	go copyOneWay(right, left, errCh)

	var firstErr error
	for i := 0; i < 2; i++ {
		err := <-errCh
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}

	cancelBoth()
	return firstErr
}

func copyOneWay(src, dst StreamEndpoint, out chan<- error) {
	_, err := io.Copy(dst, src)
	if cw, ok := dst.(interface{ CloseWrite() error }); ok {
		_ = cw.CloseWrite()
	}
	if cr, ok := src.(interface{ CloseRead() error }); ok {
		_ = cr.CloseRead()
	}

	if err == nil || errors.Is(err, io.EOF) {
		out <- nil
		return
	}

	out <- fmt.Errorf("stream copy failed: %w", err)
}
