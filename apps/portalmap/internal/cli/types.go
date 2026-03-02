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
	Options CommonOptions
	Run     *RunInvocation
	Status  *StatusInvocation
	GC      *GCInvocation
}

type CommonOptions struct {
	JSON      bool
	StateFile string
}

type RunInvocation struct {
	SuffixFlag *string
	Child      []string
}

type StatusInvocation struct{}

type GCInvocation struct {
	Repair bool
	DryRun bool
}
