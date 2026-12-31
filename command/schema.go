package command

import "github.com/spf13/cobra"

func newSchemaCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "schema",
		Short: "Validate, format and inspect database schemas",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	command.AddCommand(newSchemaFormatCommand(), newSchemaInspectCommand())
	return command
}
