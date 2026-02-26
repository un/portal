package main

import (
	"fmt"

	controlbackend "github.com/tidy-planet/l4-tunnel/packages/control-backend"
)

func main() {
	fmt.Printf("agent-cli bootstrapped with %s\n", controlbackend.PackageName)
}
