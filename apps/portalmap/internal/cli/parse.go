package cli

import (
	"fmt"
	"strings"
)

func ParseArgs(args []string) (Invocation, error) {
	if len(args) == 0 {
		return Invocation{Command: CommandHelp}, nil
	}

	first := args[0]
	switch first {
	case "help", "-h", "--help":
		return Invocation{Command: CommandHelp}, nil
	case "status":
		return parseSingleton(CommandStatus, args)
	case "doctor":
		return parseSingleton(CommandDoctor, args)
	case "nav":
		return parseSingleton(CommandNav, args)
	case "gc":
		return parseSingleton(CommandGC, args)
	default:
		return parseRunArgs(args)
	}
}

func parseSingleton(command CommandKind, args []string) (Invocation, error) {
	if len(args) > 1 {
		return Invocation{}, NewCodedError(CodeUsage, fmt.Sprintf("unexpected extra args for %s", command), nil)
	}
	return Invocation{Command: command}, nil
}

func parseRunArgs(args []string) (Invocation, error) {
	var suffixFlag *string
	separator := -1

	for i := 0; i < len(args); i++ {
		token := args[i]

		if token == "--" {
			separator = i
			break
		}

		switch {
		case token == "-s" || token == "--suffix":
			if i+1 >= len(args) {
				return Invocation{}, NewCodedError(CodeUsage, "suffix flag requires a value", nil)
			}
			value := args[i+1]
			suffixFlag = &value
			i++
		case strings.HasPrefix(token, "--suffix="):
			value := strings.TrimPrefix(token, "--suffix=")
			suffixFlag = &value
		case strings.HasPrefix(token, "-"):
			return Invocation{}, NewCodedError(CodeUsage, fmt.Sprintf("unknown flag %q", token), nil)
		default:
			return Invocation{}, NewCodedError(CodeUsage, "run command requires -- separator before child command", nil)
		}
	}

	if separator < 0 {
		return Invocation{}, NewCodedError(CodeUsage, "run command requires -- separator before child command", nil)
	}

	child := args[separator+1:]
	if len(child) == 0 {
		return Invocation{}, NewCodedError(CodeUsage, "missing child command after --", nil)
	}

	return Invocation{
		Command: CommandRun,
		Run: &RunInvocation{
			SuffixFlag: suffixFlag,
			Child:      child,
		},
	}, nil
}
