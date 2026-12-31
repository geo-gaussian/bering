package command

import (
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/geo-gaussian/bering/pkg/engine"
	"github.com/spf13/cobra"
)

type schemaInspectOptions struct {
	url    string
	output string
}

func newSchemaInspectCommand(registry *engine.Registry) *cobra.Command {
	var options schemaInspectOptions
	command := &cobra.Command{
		Use:   "inspect",
		Short: "Inspect a database and render canonical Bering HCL",
		Long: `Inspect a PostgreSQL database read-only and render canonical Bering HCL v1.

The connection URL must use the postgres:// or postgresql:// scheme.
Unsupported managed objects fail closed without writing HCL, and credentials
in URLs and diagnostics are redacted.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runSchemaInspect(cmd, options, registry)
		},
	}
	command.Flags().StringVar(&options.url, "url", "", "PostgreSQL connection URL")
	command.Flags().StringVar(&options.output, "output", "", "Write canonical HCL to a file atomically")
	return command
}

func runSchemaInspect(
	cmd *cobra.Command, options schemaInspectOptions, registry *engine.Registry,
) error {
	registry = normalizeRegistry(registry)
	scheme, err := schemaURLScheme(options.url)
	if err != nil {
		return err
	}
	descriptor, ok := registry.LookupScheme(scheme)
	if !ok {
		return unsupportedSchemeError(registry, scheme)
	}
	database, err := descriptor.Inspect(cmd.Context(), engine.InspectRequest{URL: options.url})
	if err != nil {
		return err
	}
	content, err := descriptor.RenderDatabase(database)
	if err != nil {
		return err
	}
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
		return "", fmt.Errorf("invalid --url: missing URL scheme; expected scheme://host")
	}
	return strings.ToLower(parsed.Scheme), nil
}

func unsupportedSchemeError(registry *engine.Registry, scheme string) error {
	var schemes []string
	for _, descriptor := range registry.List() {
		schemes = append(schemes, descriptor.Schemes...)
	}
	if len(schemes) == 0 {
		return fmt.Errorf("unsupported URL scheme %q; no engines are registered", scheme)
	}
	sort.Strings(schemes)
	return fmt.Errorf(
		"unsupported URL scheme %q; expected one of %s",
		scheme, strings.Join(schemes, ", "),
	)
}
