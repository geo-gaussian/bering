package command

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/geo-gaussian/bering/engines/postgres"
	"github.com/geo-gaussian/bering/pkg/engine"
	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/spf13/cobra"
)

var schemaInspector engine.Inspector = postgres.Inspector{}

type schemaInspectOptions struct {
	url    string
	output string
}

func newSchemaInspectCommand() *cobra.Command {
	var options schemaInspectOptions
	command := &cobra.Command{
		Use:   "inspect",
		Short: "Inspect a database and render canonical Bering HCL",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runSchemaInspect(cmd, options)
		},
	}
	command.Flags().StringVar(&options.url, "url", "", "PostgreSQL connection URL")
	command.Flags().StringVar(&options.output, "output", "", "Write canonical HCL to a file atomically")
	return command
}

func runSchemaInspect(cmd *cobra.Command, options schemaInspectOptions) error {
	scheme, err := schemaURLScheme(options.url)
	if err != nil {
		return err
	}
	registry, err := newSchemaEngineRegistry()
	if err != nil {
		return fmt.Errorf("cannot initialise schema engines: %w", err)
	}
	descriptor, ok := registry.LookupScheme(scheme)
	if !ok {
		return fmt.Errorf(
			"unsupported URL scheme %q; expected postgres or postgresql", scheme,
		)
	}
	if descriptor.Inspector == nil {
		return fmt.Errorf("engine %q does not support inspection", descriptor.Name)
	}
	database, err := descriptor.Inspector.Inspect(cmd.Context(), engine.InspectRequest{URL: options.url})
	if err != nil {
		return err
	}
	schemas, err := postgres.SchemasFromDatabase(database)
	if err != nil {
		return err
	}
	content := beringhcl.WriteSchemas(schemas)
	if options.output == "" {
		if _, err := cmd.OutOrStdout().Write(content); err != nil {
			return fmt.Errorf("write schema output: %w", err)
		}
		return nil
	}
	if err := writeSchemaFileAtomic(options.output, content, 0o644); err != nil {
		return fmt.Errorf("write schema output %q: %w", options.output, err)
	}
	return nil
}

func schemaURLScheme(rawURL string) (string, error) {
	if strings.TrimSpace(rawURL) == "" {
		return "", fmt.Errorf("--url is required")
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("invalid --url: %s", RedactText(err.Error()))
	}
	if parsed.Scheme == "" {
		return "", fmt.Errorf("invalid --url: missing URL scheme; expected postgres or postgresql")
	}
	return strings.ToLower(parsed.Scheme), nil
}

func newSchemaEngineRegistry() (*engine.Registry, error) {
	registry := engine.NewRegistry()
	descriptor := engine.EngineDescriptor{
		Name:          "postgres",
		Schemes:       []string{"postgres", "postgresql"},
		FileSuffixes:  []string{".hcl", ".pg.hcl"},
		Dialect:       "postgresql",
		BlockDecoders: schemaBlockDecoders(),
		Capabilities: engine.Capabilities{
			Transactional:   true,
			InspectComplete: true,
		},
		Inspector: schemaInspector,
	}
	if err := registry.Register(descriptor); err != nil {
		return nil, err
	}
	return registry, nil
}
