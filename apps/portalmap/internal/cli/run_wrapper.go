package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/un/portal/apps/portalmap/internal/allocator"
	"github.com/un/portal/apps/portalmap/internal/config"
	"github.com/un/portal/apps/portalmap/internal/envmap"
	"github.com/un/portal/apps/portalmap/internal/identity"
	"github.com/un/portal/apps/portalmap/internal/state"
)

const (
	defaultBindFailureAttempts = 3
	defaultBindFailureWindow   = 3 * time.Second
)

type runDeps struct {
	getwd             func() (string, error)
	getpid            func() int
	environ           func() []string
	now               func() time.Time
	newStore          func(paths state.Paths) *state.Store
	newAllocator      func(store *state.Store) leaseManager
	commandFactory    func(name string, args ...string) *exec.Cmd
	notifySignals     func(ch chan<- os.Signal)
	stopSignalNotify  func(ch chan<- os.Signal)
	heartbeatInterval time.Duration
	bindFailAttempts  int
	bindFailWindow    time.Duration
	lifecycleHook     func(event string)
}

type leaseManager interface {
	StartLease(req allocator.StartRequest) (allocator.StartResult, error)
	Heartbeat(req allocator.HeartbeatRequest) (allocator.HeartbeatResult, error)
	StopLease(req allocator.StopRequest) (allocator.StopResult, error)
}

type runResolvedContext struct {
	repoID             string
	worktreeID         string
	servicePackageName string
	serviceSuffixes    map[string]int
	suffix             int
	suffixSource       string
	injectURLs         bool
	injectServicesJSON bool
	statePaths         state.Paths
	startRequest       allocator.StartRequest
	stopRequest        allocator.StopRequest
	runNoRetry         bool
	childCommand       []string
	runtimeWorkingDir  string
}

func defaultRunDeps() runDeps {
	return runDeps{
		getwd:   os.Getwd,
		getpid:  os.Getpid,
		environ: os.Environ,
		now:     time.Now,
		newStore: func(paths state.Paths) *state.Store {
			return state.NewStore(paths)
		},
		newAllocator: func(store *state.Store) leaseManager {
			return allocator.NewManager(store)
		},
		commandFactory: exec.Command,
		notifySignals: func(ch chan<- os.Signal) {
			signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		},
		stopSignalNotify: func(ch chan<- os.Signal) {
			signal.Stop(ch)
		},
		heartbeatInterval: allocator.HeartbeatInterval,
		bindFailAttempts:  defaultBindFailureAttempts,
		bindFailWindow:    defaultBindFailureWindow,
	}
}

func executeRun(invocation Invocation, stdout io.Writer, stderr io.Writer, deps runDeps) int {
	deps = normalizeRunDeps(deps)

	ctx, mappedErr := resolveRunContext(invocation, deps)
	if mappedErr != nil {
		WriteError(stderr, mappedErr)
		return 1
	}

	manager := deps.newAllocator(deps.newStore(ctx.statePaths))
	maxAttempts := deps.bindFailAttempts
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	if ctx.runNoRetry {
		maxAttempts = 1
	}

	attempted := make([]int, 0, maxAttempts)
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		startReq := ctx.startRequest
		startReq.PID = deps.getpid()
		startReq.PIDStartHint = deps.now().UTC()
		startReq.AvoidPrefixes = append([]int(nil), attempted...)

		startResult, err := manager.StartLease(startReq)
		if err != nil {
			WriteError(stderr, mapRunError("failed to start lease", err))
			return 1
		}
		emitLifecycleEvent(deps, "start_lease")
		attempted = append(attempted, startResult.Prefix)

		childExitCode, childErr, retry := runChildAttempt(ctx, deps, manager, startResult, stdout, stderr)
		if childErr != nil {
			WriteError(stderr, childErr)
			return 1
		}

		if retry && attempt < maxAttempts {
			fmt.Fprintf(stderr, "portalmap: bind conflict detected; retrying allocation (%d/%d)\n", attempt+1, maxAttempts)
			continue
		}

		if retry {
			WriteError(stderr, NewCodedError(CodeChildBindFailed, fmt.Sprintf("child failed to bind after %d attempts (prefixes=%s)", maxAttempts, formatPrefixes(attempted)), nil))
			return 1
		}

		if invocation.Options.Verbose {
			fmt.Fprintf(stdout, "portalmap run: suffix=%02d source=%s prefix=%d port=%d\n", ctx.suffix, ctx.suffixSource, startResult.Prefix, startResult.Port)
		}
		return childExitCode
	}

	WriteError(stderr, NewCodedError(CodeChildBindFailed, "child failed to bind after retry exhaustion", nil))
	return 1
}

func runChildAttempt(ctx runResolvedContext, deps runDeps, manager leaseManager, startResult allocator.StartResult, stdout io.Writer, stderr io.Writer) (int, error, bool) {
	stopReq := ctx.stopRequest
	stopReq.ServiceKey = startResult.ServiceKey

	payload, err := envmap.BuildPayload(ctx.serviceSuffixes, envmap.BuildOptions{
		Prefix:             startResult.Prefix,
		CurrentPackageName: ctx.servicePackageName,
		RepoID:             ctx.repoID,
		WorktreeID:         ctx.worktreeID,
		InjectURLs:         ctx.injectURLs,
		InjectServicesJSON: ctx.injectServicesJSON,
	})
	if err != nil {
		_ = stopLease(manager, stopReq, deps)
		return 1, mapRunError("failed to build run environment", err), false
	}

	child := deps.commandFactory(ctx.childCommand[0], ctx.childCommand[1:]...)
	child.Dir = ctx.runtimeWorkingDir
	child.Env = injectRunEnv(deps.environ(), payload.Overrides)
	child.Stdin = os.Stdin
	child.Stdout = stdout

	var stderrCapture bytes.Buffer
	child.Stderr = io.MultiWriter(stderr, &stderrCapture)

	if err := child.Start(); err != nil {
		emitLifecycleEvent(deps, "child_start_failed")
		_ = stopLease(manager, stopReq, deps)
		return 1, NewCodedError(CodeUsage, fmt.Sprintf("failed to launch child command %q", ctx.childCommand[0]), err), false
	}
	emitLifecycleEvent(deps, "child_started")

	signalCh := make(chan os.Signal, 4)
	deps.notifySignals(signalCh)

	heartbeatStop := make(chan struct{})
	heartbeatDone := make(chan struct{})
	go heartbeatLoop(heartbeatLoopInput{
		stop:    heartbeatStop,
		done:    heartbeatDone,
		stderr:  stderr,
		deps:    deps,
		manager: manager,
		request: allocator.HeartbeatRequest{
			RepoID:             ctx.repoID,
			WorktreeID:         ctx.worktreeID,
			ServicePackageName: ctx.servicePackageName,
			ServiceKey:         startResult.ServiceKey,
			PID:                child.Process.Pid,
			PIDStartHint:       deps.now().UTC(),
		},
	})

	waitDone := make(chan waitResult, 1)
	start := deps.now()
	go func() {
		err := child.Wait()
		waitDone <- waitResult{exitCode: exitCodeFromWait(err)}
	}()

	for {
		select {
		case sig := <-signalCh:
			if child.Process != nil {
				_ = child.Process.Signal(sig)
			}
		case waited := <-waitDone:
			close(heartbeatStop)
			<-heartbeatDone
			deps.stopSignalNotify(signalCh)
			emitLifecycleEvent(deps, "child_exited")

			if err := stopLease(manager, stopReq, deps); err != nil {
				return 1, err, false
			}

			runtime := deps.now().Sub(start)
			retry := shouldRetryBindFailure(waited.exitCode, stderrCapture.String(), runtime, deps.bindFailWindow, startResult.Port)
			return waited.exitCode, nil, retry
		}
	}
}

type heartbeatLoopInput struct {
	stop    <-chan struct{}
	done    chan<- struct{}
	stderr  io.Writer
	deps    runDeps
	manager leaseManager
	request allocator.HeartbeatRequest
}

func heartbeatLoop(input heartbeatLoopInput) {
	defer close(input.done)
	ticker := time.NewTicker(input.deps.heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-input.stop:
			emitLifecycleEvent(input.deps, "heartbeat_stopped")
			return
		case <-ticker.C:
			emitLifecycleEvent(input.deps, "heartbeat_tick")
			if _, err := input.manager.Heartbeat(input.request); err != nil {
				fprintf(input.stderr, "portalmap: heartbeat warning: %v\n", err)
			}
		}
	}
}

func stopLease(manager leaseManager, req allocator.StopRequest, deps runDeps) error {
	emitLifecycleEvent(deps, "stop_lease")
	_, err := manager.StopLease(req)
	if err != nil {
		return mapRunError("failed to stop lease", err)
	}
	return nil
}

func resolveRunContext(invocation Invocation, deps runDeps) (runResolvedContext, error) {
	if invocation.Run == nil || len(invocation.Run.Child) == 0 {
		return runResolvedContext{}, NewCodedError(CodeUsage, "run command requires a child command after --", nil)
	}

	cwd, err := deps.getwd()
	if err != nil {
		return runResolvedContext{}, NewCodedError(CodeUsage, "failed to resolve working directory", err)
	}

	repoCtx, err := config.DiscoverRepo(cwd, invocation.Run.RepoRoot)
	if err != nil {
		return runResolvedContext{}, mapRunError("failed to discover repository", err)
	}

	packageCtx, err := config.DiscoverPackages(cwd, repoCtx.RepoRoot)
	if err != nil {
		return runResolvedContext{}, mapRunError("failed to discover package context", err)
	}

	suffixResolution, err := config.ResolveSuffixWithRepoOverride(cwd, invocation.Run.RepoRoot, invocation.Run.SuffixFlag)
	if err != nil {
		return runResolvedContext{}, mapRunError("failed to resolve suffix", err)
	}
	if shouldInferRootInvocationService(packageCtx, suffixResolution) {
		inferred, inferErr := inferRootInvocationServicePackage(repoCtx.RepoRoot, packageCtx.ServicePackage.Name, suffixResolution.Suffix)
		if inferErr != nil {
			return runResolvedContext{}, mapRunError("failed to infer root-invoked service package", inferErr)
		}
		if inferred != "" {
			suffixResolution.PackageName = inferred
		}
	}
	if strings.TrimSpace(suffixResolution.PackageName) == "" {
		suffixResolution.PackageName = packageCtx.ServicePackage.Name
		suffixResolution.RepoRoot = repoCtx.RepoRoot
	}

	serviceSuffixMap, err := config.BuildServiceSuffixMap(repoCtx.RepoRoot, packageCtx, suffixResolution)
	if err != nil {
		return runResolvedContext{}, mapRunError("failed to build sibling suffix map", err)
	}

	currentPackageName := suffixResolution.PackageName
	currentService, ok := serviceSuffixMap.Services[currentPackageName]
	if !ok {
		return runResolvedContext{}, NewCodedError(CodeUsage, fmt.Sprintf("service %q is missing from resolved suffix map", currentPackageName), nil)
	}

	serviceSuffixes := make(map[string]int, len(serviceSuffixMap.Services))
	for packageName, service := range serviceSuffixMap.Services {
		serviceSuffixes[packageName] = service.Suffix
	}

	statePaths, err := state.ResolvePaths(invocation.Options.StateFile)
	if err != nil {
		return runResolvedContext{}, NewCodedError(CodeUsage, "failed to resolve state file paths", err)
	}

	repoID, err := identity.DeriveRepoID(repoCtx.GitCommonDir)
	if err != nil {
		return runResolvedContext{}, NewCodedError(CodeUsage, "failed to derive repo identity", err)
	}

	worktreeID, err := identity.DeriveWorktreeID(repoCtx.RepoRoot)
	if err != nil {
		return runResolvedContext{}, NewCodedError(CodeUsage, "failed to derive worktree identity", err)
	}

	repoPackageName := ""
	if packageCtx.RootPackage != nil {
		repoPackageName = packageCtx.RootPackage.Name
	}

	servicePackageName := currentPackageName
	serviceKey := identity.ServiceKey(worktreeID, servicePackageName)

	return runResolvedContext{
		repoID:             repoID,
		worktreeID:         worktreeID,
		servicePackageName: servicePackageName,
		serviceSuffixes:    serviceSuffixes,
		suffix:             currentService.Suffix,
		suffixSource:       currentService.Source,
		injectURLs:         serviceSuffixMap.InjectURLs,
		injectServicesJSON: serviceSuffixMap.InjectServicesJSON,
		statePaths:         statePaths,
		startRequest: allocator.StartRequest{
			RepoID:             repoID,
			GitCommonDir:       repoCtx.GitCommonDir,
			RepoPackageName:    repoPackageName,
			WorktreeID:         worktreeID,
			WorktreePath:       repoCtx.RepoRoot,
			WorktreeBranch:     repoCtx.Branch,
			ServicePackageName: servicePackageName,
			ServiceKey:         serviceKey,
			Suffix:             currentService.Suffix,
		},
		stopRequest: allocator.StopRequest{
			RepoID:             repoID,
			WorktreeID:         worktreeID,
			ServicePackageName: servicePackageName,
			ServiceKey:         serviceKey,
		},
		runNoRetry:        invocation.Run.NoRetry,
		childCommand:      invocation.Run.Child,
		runtimeWorkingDir: cwd,
	}, nil
}

func shouldInferRootInvocationService(packageCtx config.PackageContext, suffixResolution config.SuffixResolution) bool {
	if suffixResolution.Source != config.SourceCLI {
		return false
	}
	if strings.TrimSpace(packageCtx.RootPackagePath) == "" {
		return false
	}
	return packageCtx.ServicePackagePath == packageCtx.RootPackagePath
}

func inferRootInvocationServicePackage(repoRoot string, rootPackageName string, suffix int) (string, error) {
	candidates := map[string]struct{}{}

	rootConfig, err := config.LoadRootConfig(repoRoot)
	if err != nil {
		if !errors.Is(err, config.ErrConfigNotFound) {
			return "", err
		}
	} else {
		for packageName, service := range rootConfig.Services {
			if service.Suffix != nil && *service.Suffix == suffix {
				candidates[packageName] = struct{}{}
			}
		}
	}

	graph, graphErr := config.DiscoverPackageGraph(repoRoot)
	if graphErr == nil {
		for _, packageName := range graph.PackageNames {
			pkg := graph.Packages[packageName]
			if pkg.PackageJSON.Portalmap.Suffix != nil && *pkg.PackageJSON.Portalmap.Suffix == suffix {
				candidates[packageName] = struct{}{}
			}
		}
	}

	delete(candidates, rootPackageName)

	if len(candidates) == 0 {
		return "", nil
	}

	names := make([]string, 0, len(candidates))
	for packageName := range candidates {
		names = append(names, packageName)
	}
	sort.Strings(names)

	if len(names) > 1 {
		return "", fmt.Errorf("%w: explicit suffix %02d matched multiple services in root invocation (%s); use app invocation or disambiguate suffix mapping", config.ErrSuffixCollision, suffix, strings.Join(names, ", "))
	}

	return names[0], nil
}

func normalizeRunDeps(deps runDeps) runDeps {
	defaults := defaultRunDeps()
	if deps.getwd == nil {
		deps.getwd = defaults.getwd
	}
	if deps.getpid == nil {
		deps.getpid = defaults.getpid
	}
	if deps.environ == nil {
		deps.environ = defaults.environ
	}
	if deps.now == nil {
		deps.now = defaults.now
	}
	if deps.newStore == nil {
		deps.newStore = defaults.newStore
	}
	if deps.newAllocator == nil {
		deps.newAllocator = defaults.newAllocator
	}
	if deps.commandFactory == nil {
		deps.commandFactory = defaults.commandFactory
	}
	if deps.notifySignals == nil {
		deps.notifySignals = defaults.notifySignals
	}
	if deps.stopSignalNotify == nil {
		deps.stopSignalNotify = defaults.stopSignalNotify
	}
	if deps.heartbeatInterval <= 0 {
		deps.heartbeatInterval = defaults.heartbeatInterval
	}
	if deps.bindFailAttempts <= 0 {
		deps.bindFailAttempts = defaults.bindFailAttempts
	}
	if deps.bindFailWindow <= 0 {
		deps.bindFailWindow = defaults.bindFailWindow
	}
	return deps
}

func mapRunError(message string, err error) error {
	if err == nil {
		return nil
	}

	var coded *CodedError
	if errors.As(err, &coded) {
		return coded
	}

	var envCollision *envmap.CollisionError
	if errors.As(err, &envCollision) {
		return NewCodedError(CodeEnvNameCollision, "normalized env variable names collide between services", err)
	}

	switch {
	case errors.Is(err, config.ErrSuffixUnresolved):
		return NewCodedError(CodeSuffixUnresolved, "suffix is required via --suffix, package.json, or portalmap.config.json", err)
	case errors.Is(err, config.ErrSuffixCollision):
		return NewCodedError(CodeSuffixCollision, "suffix definitions conflict between app and root config", err)
	case errors.Is(err, config.ErrConfigNotFound):
		return NewCodedError(CodeConfigNotFound, "portalmap.config.json was not found at repository root", err)
	case errors.Is(err, config.ErrRepoNotFound):
		return NewCodedError(CodeUsage, "current directory is not a git worktree; run inside a repository or pass --repo-root", err)
	case errors.Is(err, config.ErrServicePackageNotFound):
		return NewCodedError(CodeUsage, "could not find service package.json in this worktree", err)
	case errors.Is(err, config.ErrServicePackageNameMissing):
		return NewCodedError(CodeUsage, "service package.json must include a name", err)
	}

	switch state.ErrorCode(err) {
	case state.CodeStateLockTimeout:
		return NewCodedError(CodeStateLockTimeout, "timed out acquiring state lock", err)
	case state.CodeStateCorrupt:
		return NewCodedError(CodeStateCorrupt, "state file is corrupt", err)
	}

	switch allocator.ErrorCode(err) {
	case allocator.CodePrefixPoolExhausted:
		return NewCodedError(CodePrefixPoolExhausted, "prefix pool is exhausted", err)
	case allocator.CodeInvariantViolation:
		return NewCodedError(CodeStateCorrupt, "allocator invariant violated; run `portalmap gc --repair --dry-run`", err)
	}

	return NewCodedError(CodeUsage, message, err)
}

func injectRunEnv(base []string, overrides map[string]string) []string {
	env := make([]string, 0, len(base)+len(overrides))
	for _, entry := range base {
		key, _, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if _, shadowed := overrides[key]; shadowed {
			continue
		}
		env = append(env, entry)
	}
	for key, value := range overrides {
		env = append(env, key+"="+value)
	}
	return env
}

func shouldRetryBindFailure(exitCode int, stderrText string, runtime time.Duration, startupWindow time.Duration, bindPort int) bool {
	if exitCode == 0 {
		return false
	}
	if startupWindow > 0 && runtime > startupWindow {
		return false
	}

	normalized := strings.ToLower(stderrText)
	if strings.Contains(normalized, "eaddrinuse") {
		return true
	}
	if strings.Contains(normalized, "address already in use") {
		return true
	}
	if strings.Contains(normalized, "bind: only one usage") {
		return true
	}
	if portAppearsOccupied(bindPort) {
		return true
	}
	return false
}

func portAppearsOccupied(port int) bool {
	if port <= 0 || port > 65535 {
		return false
	}
	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	conn, err := net.DialTimeout("tcp", address, 75*time.Millisecond)
	if err == nil {
		_ = conn.Close()
		return true
	}
	listener, listenErr := net.Listen("tcp", address)
	if listenErr != nil {
		return true
	}
	_ = listener.Close()
	return false
}

func exitCodeFromWait(waitErr error) int {
	if waitErr == nil {
		return 0
	}

	var exitErr *exec.ExitError
	if errors.As(waitErr, &exitErr) {
		if code := exitErr.ExitCode(); code >= 0 {
			return code
		}
		if status, ok := exitErr.Sys().(syscall.WaitStatus); ok && status.Signaled() {
			return 128 + int(status.Signal())
		}
	}
	return 1
}

type waitResult struct {
	exitCode int
}

func emitLifecycleEvent(deps runDeps, event string) {
	if deps.lifecycleHook != nil {
		deps.lifecycleHook(event)
	}
}

func formatPrefixes(prefixes []int) string {
	parts := make([]string, 0, len(prefixes))
	for _, prefix := range prefixes {
		parts = append(parts, strconv.Itoa(prefix))
	}
	return strings.Join(parts, ",")
}
