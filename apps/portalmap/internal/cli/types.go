package cli

type CommandKind string

const (
	CommandHelp   CommandKind = "help"
	CommandRun    CommandKind = "run"
	CommandStatus CommandKind = "status"
	CommandDoctor CommandKind = "doctor"
	CommandNav    CommandKind = "nav"
	CommandGC     CommandKind = "gc"
)

type Invocation struct {
	Command CommandKind
	Run     *RunInvocation
}

type RunInvocation struct {
	SuffixFlag *string
	Child      []string
}
