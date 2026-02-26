package relay

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
)

type DuplexStream interface {
	io.Reader
	io.Writer
	io.Closer
}

type closeWriter interface {
	CloseWrite() error
}

type DataForwarder struct {
	copyBufferSize int
}

func NewDataForwarder() *DataForwarder {
	return &DataForwarder{copyBufferSize: 32 * 1024}
}

func (f *DataForwarder) Forward(ctx context.Context, left DuplexStream, right DuplexStream) error {
	errCh := make(chan error, 2)
	var once sync.Once
	closeBoth := func() {
		once.Do(func() {
			_ = left.Close()
			_ = right.Close()
		})
	}

	go func() {
		errCh <- f.copyOneWay(right, left)
	}()
	go func() {
		errCh <- f.copyOneWay(left, right)
	}()

	var joined error
	for i := 0; i < 2; i++ {
		select {
		case <-ctx.Done():
			closeBoth()
			joined = errors.Join(joined, ctx.Err())
		case err := <-errCh:
			if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrClosedPipe) {
				joined = errors.Join(joined, err)
			}
		}
	}

	closeBoth()
	return joined
}

func (f *DataForwarder) copyOneWay(dst io.Writer, src io.Reader) error {
	buf := make([]byte, f.copyBufferSize)
	_, err := io.CopyBuffer(dst, src, buf)
	if closer, ok := dst.(closeWriter); ok {
		if closeErr := closer.CloseWrite(); closeErr != nil {
			return fmt.Errorf("close write: %w", closeErr)
		}
	}
	return err
}
