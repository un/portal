package main

import (
	"os"

	"github.com/un/portal/apps/portalmap/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
