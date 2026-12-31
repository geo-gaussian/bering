// Command Bering manages database schemas as code.
package main

import (
	"fmt"
	"os"

	"github.com/geo-gaussian/bering/command"
	"github.com/geo-gaussian/bering/engines/postgres"
	"github.com/geo-gaussian/bering/pkg/engine"
)

func main() {
	registry := engine.NewRegistry()
	if err := postgres.Register(registry); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	os.Exit(command.Execute(registry, os.Args[1:], os.Stdout, os.Stderr))
}
