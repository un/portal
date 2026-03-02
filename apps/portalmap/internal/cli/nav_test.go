package cli

import (
	"bytes"
	"context"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/un/portal/apps/portalmap/internal/navigator"
	"github.com/un/portal/apps/portalmap/internal/state"
)

func TestExecuteNavLifecycle(t *testing.T) {
	invocation := Invocation{
		Command: CommandNav,
		Options: CommonOptions{StateFile: t.TempDir() + "/portalmap.state.json"},
		Nav:     &NavInvocation{ScanInterval: "20ms"},
	}

	svc := &stubNavService{runStarted: make(chan struct{})}
	deps := navDeps{
		newStore: func(paths state.Paths) *state.Store {
			return state.NewStore(paths)
		},
		newService: func(reader navigator.SnapshotReader, options navigator.ServiceOptions) navService {
			if options.ScanInterval != 20*time.Millisecond {
				t.Fatalf("expected scan interval 20ms, got %s", options.ScanInterval)
			}
			return svc
		},
		notifySignals: func(ch chan<- os.Signal) {
			go func() {
				<-svc.runStarted
				ch <- syscall.SIGTERM
			}()
		},
		stopSignalNotify: func(ch chan<- os.Signal) {},
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := executeNav(invocation, &stdout, &stderr, deps)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d stderr=%s", code, stderr.String())
	}
	if !svc.runCalled {
		t.Fatal("expected nav service run to be called")
	}
}

func TestExecuteNavInvalidScanInterval(t *testing.T) {
	invocation := Invocation{
		Command: CommandNav,
		Options: CommonOptions{StateFile: t.TempDir() + "/portalmap.state.json"},
		Nav:     &NavInvocation{ScanInterval: "not-a-duration"},
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := executeNav(invocation, &stdout, &stderr, navDeps{})
	if code == 0 {
		t.Fatalf("expected non-zero for invalid scan interval stderr=%s", stderr.String())
	}
	if !bytes.Contains(stderr.Bytes(), []byte(CodeUsage)) {
		t.Fatalf("expected usage code in stderr, got %s", stderr.String())
	}
}

type stubNavService struct {
	runStarted chan struct{}
	runCalled  bool
}

func (s *stubNavService) Run(ctx context.Context) error {
	s.runCalled = true
	close(s.runStarted)
	<-ctx.Done()
	return nil
}
