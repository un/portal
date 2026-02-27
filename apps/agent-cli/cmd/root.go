package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/auth"
	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/credentials"
	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/enroll"
	runtimepkg "github.com/remcode/l4-tunnel/apps/agent-cli/internal/runtime"
)

type Handler func(context.Context, []string, io.Writer, io.Writer, Deps) error

type Deps struct {
	CredentialStore credentials.Store
	AuthProvider    auth.Provider
	EnrollProvider  enroll.Provider
	ServerRuntime   runtimepkg.ServerRunner
	ClientRuntime   runtimepkg.ClientRunner
}

func DefaultDeps() Deps {
	return Deps{
		CredentialStore: credentials.NewDefaultStore("l4-tunnel-agent"),
		AuthProvider:    auth.NewDemoProvider(),
		EnrollProvider:  enroll.NewDemoProvider(),
		ServerRuntime: &runtimepkg.ServerRuntime{
			Registry:          runtimepkg.NewMemoryServerSessionRegistry(),
			Source:            &runtimepkg.BlockingStreamSource{},
			Handler:           &runtimepkg.DiscardStreamHandler{},
			HeartbeatInterval: 15 * time.Second,
		},
		ClientRuntime: &runtimepkg.ClientRuntime{
			ControlPlane: &runtimepkg.StaticControlPlane{},
			BindManager:  runtimepkg.NewLocalBindManager(),
			SyncInterval: 15 * time.Second,
		},
	}
}

func Execute(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) int {
	if len(args) == 0 {
		writeHelp(stdout)
		return 0
	}

	if args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		writeHelp(stdout)
		return 0
	}

	handlers := commandHandlers()
	handler, ok := handlers[args[0]]
	if !ok {
		_, _ = fmt.Fprintf(stderr, "unknown command %q\n\n", args[0])
		writeHelp(stderr)
		return 2
	}

	if err := handler(ctx, args[1:], stdout, stderr, deps); err != nil {
		if errors.Is(err, errUsage) {
			return 2
		}
		_, _ = fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	return 0
}

var errUsage = errors.New("usage")

func commandHandlers() map[string]Handler {
	return map[string]Handler{
		"login":       loginHandler,
		"enroll":      enrollHandler,
		"run-client":  runClientHandler,
		"run-server":  runServerHandler,
		"status":      stub("status", "Print runtime status and active mappings"),
		"diagnostics": stub("diagnostics", "Print runtime diagnostics bundle"),
	}
}

func stub(name, desc string) Handler {
	return func(_ context.Context, args []string, stdout, _ io.Writer, _ Deps) error {
		if len(args) > 0 && isHelp(args[0]) {
			_, _ = fmt.Fprintf(stdout, "Usage: agent %s\n\n%s\n", name, desc)
			return nil
		}
		if len(args) > 0 {
			return errUsage
		}
		_, _ = fmt.Fprintf(stdout, "%s command scaffold ready\n", name)
		return nil
	}
}

func isHelp(arg string) bool {
	return arg == "-h" || arg == "--help" || strings.EqualFold(arg, "help")
}

func writeHelp(w io.Writer) {
	_, _ = io.WriteString(w, "agent CLI\n\nUsage:\n  agent <command>\n\nCommands:\n")
	commands := make([]string, 0, len(commandHandlers()))
	for name := range commandHandlers() {
		commands = append(commands, name)
	}
	sort.Strings(commands)
	for _, name := range commands {
		line := ""
		switch name {
		case "login":
			line = "  login        Authenticate this device via browser flow\n"
		case "enroll":
			line = "  enroll       Exchange bootstrap credentials for node identity\n"
		case "run-client":
			line = "  run-client   Run local client runtime mode\n"
		case "run-server":
			line = "  run-server   Run remote server runtime mode\n"
		case "status":
			line = "  status       Print runtime status and active mappings\n"
		case "diagnostics":
			line = "  diagnostics  Print runtime diagnostics bundle\n"
		}
		_, _ = io.WriteString(w, line)
	}
}
