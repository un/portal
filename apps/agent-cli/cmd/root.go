package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/un/portal/apps/agent-cli/internal/auth"
	"github.com/un/portal/apps/agent-cli/internal/credentials"
	"github.com/un/portal/apps/agent-cli/internal/enroll"
	runtimepkg "github.com/un/portal/apps/agent-cli/internal/runtime"
	controlbackend "github.com/un/portal/packages/control-backend"
	"github.com/un/portal/packages/control-backend/mock"
	backendruntime "github.com/un/portal/packages/control-backend/runtime"
)

type Handler func(context.Context, []string, io.Writer, io.Writer, Deps) error

type ControlBackendSurface interface {
	controlbackend.AuthValidator
	controlbackend.ActivePortWriter
}

type Deps struct {
	CredentialStore credentials.Store
	AuthProvider    auth.Provider
	EnrollProvider  enroll.Provider
	ServerRuntime   runtimepkg.ServerRunner
	ClientRuntime   runtimepkg.ClientRunner

	ControlBackend ControlBackendSurface
	BackendConfig  backendruntime.Config
	AgentMode      string
	RelayURL       string

	InitError error
}

func DefaultDeps() Deps {
	deps := Deps{
		CredentialStore: credentials.NewDefaultStore("portal-agent"),
		ServerRuntime: &runtimepkg.ServerRuntime{
			Registry:          runtimepkg.NewMemoryServerSessionRegistry(),
			Source:            &runtimepkg.BlockingStreamSource{},
			Handler:           &runtimepkg.DiscardStreamHandler{},
			HeartbeatInterval: 15 * time.Second,
		},
		ClientRuntime: &runtimepkg.ClientRuntime{BindManager: runtimepkg.NewLocalBindManager(), SyncInterval: 15 * time.Second},
		AgentMode:     strings.ToLower(strings.TrimSpace(os.Getenv("AGENT_MODE"))),
		RelayURL:      strings.TrimSpace(os.Getenv("RELAY_URL")),
	}
	if deps.AgentMode == "" {
		deps.AgentMode = "client"
	}

	config, err := backendruntime.LoadConfig()
	if err != nil {
		deps.InitError = fmt.Errorf("load control backend config: %w", err)
		deps.AuthProvider = auth.NewMockProvider()
		deps.EnrollProvider = enroll.NewMockProvider()
		return deps
	}
	if config.Mode == backendruntime.ModeMock && strings.TrimSpace(config.ControlToken) == "" {
		config.ControlToken = "mock-control-token"
	}

	backend, err := backendruntime.NewBackend(config, backendruntime.FactoryOptions{
		MockFactory: func(config backendruntime.Config) (controlbackend.ControlBackend, error) {
			storage := mock.NewStorage()
			if token := strings.TrimSpace(config.ControlToken); token != "" {
				if err := storage.LoadFixture(mock.Fixture{Identities: []mock.IdentityFixture{{
					Token: token,
					Identity: controlbackend.Identity{
						OrgID:   "org-mock",
						NodeID:  "node-mock-control",
						Subject: "control-mock",
					},
				}}}); err != nil {
					return nil, err
				}
			}
			return storage, nil
		},
	})
	if err != nil {
		deps.InitError = fmt.Errorf("construct control backend: %w", err)
	}
	deps.BackendConfig = config
	deps.ControlBackend = backend

	scope := controlbackend.SubscriptionScope{
		OrgID:     strings.ToLower(strings.TrimSpace(os.Getenv("AGENT_ORG_ID"))),
		NetworkID: strings.ToLower(strings.TrimSpace(os.Getenv("AGENT_NETWORK_ID"))),
		NodeID:    strings.ToLower(strings.TrimSpace(os.Getenv("AGENT_NODE_ID"))),
	}
	if clientRuntime, ok := deps.ClientRuntime.(*runtimepkg.ClientRuntime); ok {
		clientRuntime.ControlPlane = runtimepkg.NewBackendControlPlane(backend, scope)
		clientRuntime.CursorStore = runtimepkg.NewCredentialCursorStore(deps.CredentialStore)
		clientRuntime.HealthStore = deps.CredentialStore
		bindConfig, bindErr := runtimepkg.LoadBindPolicyConfigFromEnv(os.LookupEnv)
		if bindErr != nil {
			deps.InitError = firstError(deps.InitError, fmt.Errorf("load bind policy config: %w", bindErr))
		} else if bindManager, ok := clientRuntime.BindManager.(*runtimepkg.LocalBindManager); ok {
			runtimepkg.ApplyBindPolicyConfig(bindManager, bindConfig)
		}
	}
	if serverRuntime, ok := deps.ServerRuntime.(*runtimepkg.ServerRuntime); ok {
		serverRuntime.HealthStore = deps.CredentialStore
	}

	if config.Mode == backendruntime.ModeLive {
		liveAuth, authErr := auth.NewLiveProvider(config.Endpoint, auth.LiveProviderOptions{})
		if authErr != nil {
			deps.InitError = firstError(deps.InitError, fmt.Errorf("configure auth provider: %w", authErr))
		} else {
			deps.AuthProvider = liveAuth
		}

		liveEnroll, enrollErr := enroll.NewLiveProvider(config.Endpoint, enroll.LiveProviderOptions{})
		if enrollErr != nil {
			deps.InitError = firstError(deps.InitError, fmt.Errorf("configure enroll provider: %w", enrollErr))
		} else {
			deps.EnrollProvider = liveEnroll
		}
	} else {
		deps.AuthProvider = auth.NewMockProvider()
		deps.EnrollProvider = enroll.NewMockProvider()
	}

	if deps.AuthProvider == nil {
		deps.AuthProvider = auth.NewMockProvider()
	}
	if deps.EnrollProvider == nil {
		deps.EnrollProvider = enroll.NewMockProvider()
	}

	return deps
}

func Execute(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) int {
	if len(args) == 0 {
		writeHelp(stdout)
		return ExitCodeSuccess
	}

	if args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		writeHelp(stdout)
		return ExitCodeSuccess
	}

	handler, ok := commandHandlers()[args[0]]
	if !ok {
		_, _ = fmt.Fprintf(stderr, "unknown command %q\n\n", args[0])
		writeHelp(stderr)
		return ExitCodeUsage
	}

	if err := handler(ctx, args[1:], stdout, stderr, deps); err != nil {
		exitCode := classifyExitCode(err)
		if errors.Is(err, errUsage) {
			exitCode = ExitCodeUsage
		}
		_, _ = fmt.Fprintf(stderr, "error: %s\n", redactSensitiveText(err.Error(), deps.BackendConfig.ControlToken))
		return exitCode
	}

	return ExitCodeSuccess
}

var errUsage = errors.New("usage")

func commandHandlers() map[string]Handler {
	return map[string]Handler{
		"login":       loginHandler,
		"enroll":      enrollHandler,
		"run-client":  runClientHandler,
		"run-server":  runServerHandler,
		"status":      statusHandler,
		"diagnostics": diagnosticsHandler,
		"probe":       probeHandler,
	}
}

func isHelp(arg string) bool {
	return arg == "-h" || arg == "--help" || strings.EqualFold(arg, "help")
}

func writeHelp(w io.Writer) {
	_, _ = io.WriteString(w, "agent CLI\n\nUsage:\n  agent <command> [flags]\n\nCommands:\n")
	commands := make([]string, 0, len(commandHandlers()))
	for name := range commandHandlers() {
		commands = append(commands, name)
	}
	sort.Strings(commands)
	for _, name := range commands {
		line := ""
		switch name {
		case "login":
			line = "  login        Start browser login and persist session\n"
		case "enroll":
			line = "  enroll       Exchange bootstrap token and persist node identity\n"
		case "run-client":
			line = "  run-client   Run local client runtime mode with startup preflight\n"
		case "run-server":
			line = "  run-server   Run remote server runtime mode with startup preflight\n"
		case "status":
			line = "  status       Print runtime status in human or JSON format\n"
		case "diagnostics":
			line = "  diagnostics  Print diagnostics bundle in human or JSON format\n"
		case "probe":
			line = "  probe        Run liveness/readiness probe checks\n"
		}
		_, _ = io.WriteString(w, line)
	}
	_, _ = io.WriteString(w, "\nExit codes:\n  0 success\n  1 generic failure\n  2 usage error\n  3 auth required\n  4 conflict\n  5 unavailable\n  6 preflight failed\n")
}

func firstError(existing error, next error) error {
	if existing != nil {
		return existing
	}
	return next
}
