// Command Bering manages database schemas as code.
package main

import (
	"os"

	"github.com/geo-gaussian/bering/command"
)

func main() {
	os.Exit(command.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
