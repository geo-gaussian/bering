// Package command defines the Bering command-line interface.
package command

import (
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// Build metadata injected at build time through ldflags.
var (
	Version   = "dev"
	Commit    = "none"
	BuildDate = "unknown"
)

// NewRootCommand builds the root Bering command tree.
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "bering",
		Short: "Bering — declarative database schema management",
		Long: `Bering manages database schemas as code.

It inspects live databases, compares them with HCL schema definitions and
plans or applies migrations. PostgreSQL is the first supported engine.`,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	root.AddCommand(newVersionCommand(), newSchemaCommand())
	return root
}

// Execute runs the CLI with the given arguments and returns the process exit
// code. Diagnostics are written to stderr and normal output to stdout.
func Execute(args []string, stdout, stderr io.Writer) int {
	root := NewRootCommand()
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Err != nil {
			fmt.Fprintln(stderr, "Error:", RedactText(err.Error()))
		}
		return ExitCode(err)
	}
	return 0
}
