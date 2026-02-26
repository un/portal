package main

import (
	"context"
	"os"

	"github.com/remcode/l4-tunnel/apps/agent-cli/cmd"
)

func main() {
	os.Exit(cmd.Execute(context.Background(), os.Args[1:], os.Stdout, os.Stderr, cmd.DefaultDeps()))
}
