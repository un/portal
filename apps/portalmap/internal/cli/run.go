package cli

import (
	"fmt"
	"io"
)

func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	invocation, err := ParseArgs(args)
	if err != nil {
		WriteError(stderr, err)
		printHelp(stderr)
		return 2
	}

	switch invocation.Command {
	case CommandHelp:
		printHelp(stdout)
		return 0
	case CommandRun:
		return executeRun(invocation, stdout, stderr, defaultRunDeps())
	case CommandStatus:
		return executeStatus(invocation, stdout, stderr)
	case CommandDoctor:
		return executeDoctor(invocation, stdout, stderr)
	case CommandNav:
		return executeNav(invocation, stdout, stderr, defaultNavDeps())
	case CommandGC:
		return executeGC(invocation, stdout, stderr)
	default:
		WriteError(stderr, NewCodedError(CodeUsage, "unknown command", nil))
		printHelp(stderr)
		return 2
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintln(w, "portalmap")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  portalmap -s 00 -- <command ...>")
	fmt.Fprintln(w, "  portalmap --suffix 00 -- <command ...>")
	fmt.Fprintln(w, "  portalmap run -s 00 -- <command ...>")
	fmt.Fprintln(w, "  portalmap status")
	fmt.Fprintln(w, "  portalmap doctor")
	fmt.Fprintln(w, "  portalmap nav [--scan-interval 2s]")
	fmt.Fprintln(w, "  portalmap gc")
}
