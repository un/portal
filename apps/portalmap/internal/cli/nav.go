package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/un/portal/apps/portalmap/internal/navigator"
	"github.com/un/portal/apps/portalmap/internal/state"
)

type navService interface {
	Run(ctx context.Context) error
}

type navDeps struct {
	newStore         func(paths state.Paths) *state.Store
	newService       func(reader navigator.SnapshotReader, options navigator.ServiceOptions) navService
	notifySignals    func(ch chan<- os.Signal)
	stopSignalNotify func(ch chan<- os.Signal)
}

func defaultNavDeps() navDeps {
	return navDeps{
		newStore: func(paths state.Paths) *state.Store {
			return state.NewStore(paths)
		},
		newService: func(reader navigator.SnapshotReader, options navigator.ServiceOptions) navService {
			return navigator.NewService(reader, options)
		},
		notifySignals: func(ch chan<- os.Signal) {
			signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		},
		stopSignalNotify: func(ch chan<- os.Signal) {
			signal.Stop(ch)
		},
	}
}

func executeNav(invocation Invocation, stdout io.Writer, stderr io.Writer, deps navDeps) int {
	deps = normalizeNavDeps(deps)

	paths, err := state.ResolvePaths(invocation.Options.StateFile)
	if err != nil {
		WriteError(stderr, NewCodedError(CodeUsage, "failed to resolve state file paths", err))
		return 1
	}

	scanInterval, err := resolveNavScanInterval(invocation)
	if err != nil {
		WriteError(stderr, err)
		return 1
	}

	store := deps.newStore(paths)
	service := deps.newService(store, navigator.ServiceOptions{
		AliasHost:     navigator.DefaultAliasHost,
		AliasBasePort: navigator.DefaultAliasBasePort,
		ScanInterval:  scanInterval,
		Logger:        stderr,
	})

	fmt.Fprintf(stderr, "portalmap nav: starting on %s aliases with scan interval %s (state=%s)\n", navigator.DefaultAliasHost, scanInterval, paths.StateFile)
	fmt.Fprintf(stdout, "portalmap nav: chooser service running\n")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	signalCh := make(chan os.Signal, 2)
	deps.notifySignals(signalCh)
	defer deps.stopSignalNotify(signalCh)

	go func() {
		select {
		case <-signalCh:
			cancel()
		case <-ctx.Done():
		}
	}()

	if err := service.Run(ctx); err != nil {
		WriteError(stderr, mapNavError(err))
		return 1
	}

	fmt.Fprintln(stderr, "portalmap nav: shutdown complete")
	return 0
}

func resolveNavScanInterval(invocation Invocation) (time.Duration, error) {
	interval := navigator.DefaultScanInterval
	if invocation.Nav == nil {
		return interval, nil
	}
	raw := strings.TrimSpace(invocation.Nav.ScanInterval)
	if raw == "" {
		return interval, nil
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil {
		return 0, NewCodedError(CodeUsage, fmt.Sprintf("invalid --scan-interval %q", raw), err)
	}
	if parsed <= 0 {
		return 0, NewCodedError(CodeUsage, "--scan-interval must be greater than zero", nil)
	}
	return parsed, nil
}

func mapNavError(err error) error {
	if err == nil {
		return nil
	}
	switch state.ErrorCode(err) {
	case state.CodeStateCorrupt:
		return NewCodedError(CodeStateCorrupt, "state file is corrupt", err)
	}
	return NewCodedError(CodeUsage, "navigator failed", err)
}

func normalizeNavDeps(deps navDeps) navDeps {
	defaults := defaultNavDeps()
	if deps.newStore == nil {
		deps.newStore = defaults.newStore
	}
	if deps.newService == nil {
		deps.newService = defaults.newService
	}
	if deps.notifySignals == nil {
		deps.notifySignals = defaults.notifySignals
	}
	if deps.stopSignalNotify == nil {
		deps.stopSignalNotify = defaults.stopSignalNotify
	}
	return deps
}
