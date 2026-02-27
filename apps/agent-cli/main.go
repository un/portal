package main

import (
	"context"
	"os"

	"github.com/un/portal/apps/agent-cli/cmd"
)

func main() {
	os.Exit(cmd.Execute(context.Background(), os.Args[1:], os.Stdout, os.Stderr, cmd.DefaultDeps()))
}
