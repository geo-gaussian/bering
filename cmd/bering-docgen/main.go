// Command bering-docgen writes the CLI reference and man pages.
package main

import (
	"os"

	"github.com/geo-gaussian/bering/internal/docgen"
)

func main() {
	os.Exit(docgen.Run(os.Args[1:], os.Stdout, os.Stderr))
}
