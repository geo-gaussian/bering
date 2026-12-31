package command

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/geo-gaussian/bering/pkg/engine"
	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/spf13/cobra"
)

// Hooks keep filesystem failures and engine setup deterministic in tests
// without weakening production error handling.
var (
	schemaStatPath     = os.Stat
	schemaReadDir      = os.ReadDir
	schemaReadFile     = os.ReadFile
	schemaAbsPath      = filepath.Abs
	schemaFormatSource = beringhcl.Format
	schemaCreateTemp   = os.CreateTemp
	schemaChmodTemp    = func(file *os.File, mode fs.FileMode) error { return file.Chmod(mode) }
	schemaCloseTemp    = func(file *os.File) error { return file.Close() }
	schemaRenamePath   = os.Rename
	schemaRemovePath   = os.Remove
)

type schemaFormatOptions struct {
	check     bool
	variables []string
}

type loadedSchemaFile struct {
	path   string
	mode   fs.FileMode
	parsed beringhcl.ParsedFile
}

type formattedSchemaFile struct {
	path    string
	mode    fs.FileMode
	content []byte
}

type schemaChange struct {
	path    string
	mode    fs.FileMode
	content []byte
}

func newSchemaFormatCommand(registry *engine.Registry) *cobra.Command {
	var options schemaFormatOptions
	command := &cobra.Command{
		Use:   "format [paths...]",
		Short: "Validate and canonically format schema files",
		Long: `Validate schema files and rewrite them in canonical Bering HCL format.

Directories contribute their immediate .hcl and .pg.hcl files in lexical
order. With no paths, the current directory is used.`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, arguments []string) error {
			return runSchemaFormat(cmd, arguments, options, registry)
		},
	}
	command.Flags().BoolVar(&options.check, "check", false, "Report unformatted files without writing changes")
	command.Flags().StringArrayVar(
		&options.variables, "var", nil, "Override a declared variable as name=value (repeatable)",
	)
	return command
}

func runSchemaFormat(
	cmd *cobra.Command, arguments []string, options schemaFormatOptions, registry *engine.Registry,
) error {
	registry = normalizeRegistry(registry)
	overrides, variableDiagnostics := beringhcl.ParseVarOverrides(options.variables)
	paths, discoveryDiagnostics := discoverSchemaFiles(registry, arguments)
	diagnostics := append(variableDiagnostics, discoveryDiagnostics...)
	if len(diagnostics) > 0 {
		return reportSchemaFormatDiagnostics(cmd, diagnostics)
	}

	files, diagnostics := loadSchemaFiles(paths)
	if len(diagnostics) > 0 {
		return reportSchemaFormatDiagnostics(cmd, diagnostics)
	}
	parsedFiles := make([]beringhcl.ParsedFile, len(files))
	for index, file := range files {
		parsedFiles[index] = file.parsed
	}

	blocks, descriptors, diagnostics := schemaBlockRegistry(registry, files)
	if len(diagnostics) > 0 {
		return reportSchemaFormatDiagnostics(cmd, diagnostics)
	}
	evaluated := beringhcl.Evaluate(parsedFiles, overrides)
	decoded := blocks.DecodeFiles(parsedFiles, evaluated)
	diagnostics = append(diagnostics, decoded.Diagnostics...)
	for _, descriptor := range descriptors {
		diagnostics = append(diagnostics, descriptor.ValidateDirectory(decoded.Directory)...)
	}
	if len(diagnostics) > 0 {
		return reportSchemaFormatDiagnostics(cmd, diagnostics)
	}

	formatted, diagnostics := formatSchemaFiles(files)
	if len(diagnostics) > 0 {
		return reportSchemaFormatDiagnostics(cmd, diagnostics)
	}
	changes := schemaFileChanges(files, formatted)

	if options.check {
		for _, change := range changes {
			fmt.Fprintln(cmd.OutOrStdout(), change.path)
		}
		if len(changes) > 0 {
			return NewExitError(1, nil)
		}
		return nil
	}
	for _, change := range changes {
		if err := writeSchemaFileAtomic(change.path, change.content, change.mode); err != nil {
			return reportSchemaFormatDiagnostics(cmd, []schema.Diagnostic{
				schemaPathDiagnostic(change.path, "cannot write schema file"),
			})
		}
	}
	return nil
}

func schemaBlockRegistry(
	registry *engine.Registry, files []loadedSchemaFile,
) (*beringhcl.BlockRegistry, []engine.EngineDescriptor, []schema.Diagnostic) {
	used := make(map[string]engine.EngineDescriptor)
	for _, file := range files {
		descriptor, ok := schemaFileDescriptor(registry, file.path)
		if !ok {
			return nil, nil, []schema.Diagnostic{
				schemaPathDiagnostic(file.path, schemaSuffixMessage(registry)),
			}
		}
		used[descriptor.Name] = descriptor
	}
	names := make([]string, 0, len(used))
	for name := range used {
		names = append(names, name)
	}
	sort.Strings(names)
	blocks := beringhcl.NewBlockRegistry()
	descriptors := make([]engine.EngineDescriptor, 0, len(names))
	for _, name := range names {
		descriptor := used[name]
		descriptors = append(descriptors, descriptor)
		if err := blocks.RegisterEngine(descriptor); err != nil {
			return nil, nil, []schema.Diagnostic{
				schemaPathDiagnostic(
					"command line", fmt.Sprintf("cannot initialise schema validators: %v", err),
				),
			}
		}
	}
	return blocks, descriptors, nil
}

func discoverSchemaFiles(
	registry *engine.Registry, arguments []string,
) ([]string, []schema.Diagnostic) {
	if len(arguments) == 0 {
		arguments = []string{"."}
	}
	var paths []string
	var diagnostics []schema.Diagnostic
	seen := make(map[string]struct{})
	add := func(candidate string) {
		cleaned := filepath.Clean(candidate)
		absolute, err := schemaAbsPath(cleaned)
		if err != nil {
			diagnostics = append(diagnostics, schemaPathDiagnostic(cleaned, "cannot resolve schema path"))
			return
		}
		key := filepath.Clean(absolute)
		if _, duplicate := seen[key]; duplicate {
			return
		}
		seen[key] = struct{}{}
		paths = append(paths, cleaned)
	}
	for _, argument := range arguments {
		info, err := schemaStatPath(argument)
		if err != nil {
			diagnostics = append(diagnostics, schemaPathDiagnostic(argument, "cannot access schema path"))
			continue
		}
		if !info.IsDir() {
			if _, ok := schemaFileDescriptor(registry, argument); !ok {
				diagnostics = append(diagnostics, schemaPathDiagnostic(
					argument, "explicit path is not a schema file; "+schemaSuffixMessage(registry),
				))
				continue
			}
			add(argument)
			continue
		}
		entries, err := schemaReadDir(argument)
		if err != nil {
			diagnostics = append(diagnostics, schemaPathDiagnostic(argument, "cannot read schema directory"))
			continue
		}
		var names []string
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if _, ok := schemaFileDescriptor(registry, entry.Name()); !ok {
				continue
			}
			names = append(names, entry.Name())
		}
		sort.Strings(names)
		for _, name := range names {
			add(filepath.Join(argument, name))
		}
	}
	sort.Strings(paths)
	schema.SortDiagnostics(diagnostics)
	return paths, diagnostics
}

func schemaFileDescriptor(
	registry *engine.Registry, path string,
) (engine.EngineDescriptor, bool) {
	name := strings.ToLower(filepath.Base(path))
	longest := 0
	var matched engine.EngineDescriptor
	for _, descriptor := range registry.List() {
		for _, suffix := range descriptor.FileSuffixes {
			if len(suffix) > longest && strings.HasSuffix(name, suffix) {
				matched = descriptor
				longest = len(suffix)
			}
		}
	}
	return matched, longest > 0
}

func schemaSuffixMessage(registry *engine.Registry) string {
	var suffixes []string
	for _, descriptor := range registry.List() {
		suffixes = append(suffixes, descriptor.FileSuffixes...)
	}
	sort.Strings(suffixes)
	if len(suffixes) == 0 {
		return "no engine file suffixes are registered"
	}
	return "expected one of " + strings.Join(suffixes, ", ")
}

func loadSchemaFiles(paths []string) ([]loadedSchemaFile, []schema.Diagnostic) {
	files := make([]loadedSchemaFile, 0, len(paths))
	var diagnostics []schema.Diagnostic
	for _, path := range paths {
		info, err := schemaStatPath(path)
		if err != nil {
			diagnostics = append(diagnostics, schemaPathDiagnostic(path, "cannot read schema file metadata"))
			continue
		}
		source, err := schemaReadFile(path)
		if err != nil {
			diagnostics = append(diagnostics, schemaPathDiagnostic(path, "cannot read schema file"))
			continue
		}
		parsed, parseDiagnostics := beringhcl.ParseFile(path, source)
		diagnostics = append(diagnostics, parseDiagnostics...)
		files = append(files, loadedSchemaFile{path: path, mode: info.Mode(), parsed: parsed})
	}
	schema.SortDiagnostics(diagnostics)
	return files, diagnostics
}

func formatSchemaFiles(files []loadedSchemaFile) ([]formattedSchemaFile, []schema.Diagnostic) {
	formatted := make([]formattedSchemaFile, 0, len(files))
	var diagnostics []schema.Diagnostic
	for _, file := range files {
		content, formatDiagnostics := schemaFormatSource(file.parsed.Source, file.path)
		diagnostics = append(diagnostics, formatDiagnostics...)
		formatted = append(formatted, formattedSchemaFile{
			path:    file.path,
			mode:    file.mode,
			content: content,
		})
	}
	schema.SortDiagnostics(diagnostics)
	return formatted, diagnostics
}

func schemaFileChanges(files []loadedSchemaFile, formatted []formattedSchemaFile) []schemaChange {
	var changes []schemaChange
	for index, file := range files {
		if bytes.Equal(file.parsed.Source, formatted[index].content) {
			continue
		}
		changes = append(changes, schemaChange{
			path:    file.path,
			mode:    file.mode,
			content: formatted[index].content,
		})
	}
	return changes
}

func writeSchemaFileAtomic(path string, content []byte, mode fs.FileMode) error {
	temp, err := schemaCreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	removeTemp := true
	defer func() {
		if removeTemp {
			_ = schemaRemovePath(tempName)
		}
	}()
	if _, err := temp.Write(content); err != nil {
		_ = schemaCloseTemp(temp)
		return err
	}
	if err := schemaChmodTemp(temp, mode.Perm()); err != nil {
		_ = schemaCloseTemp(temp)
		return err
	}
	if err := schemaCloseTemp(temp); err != nil {
		return err
	}
	if err := schemaRenamePath(tempName, path); err != nil {
		return err
	}
	removeTemp = false
	return nil
}

func reportSchemaFormatDiagnostics(cmd *cobra.Command, diagnostics []schema.Diagnostic) error {
	schema.SortDiagnostics(diagnostics)
	for _, diagnostic := range diagnostics {
		fmt.Fprintln(cmd.ErrOrStderr(), RedactText(diagnostic.String()))
	}
	return NewExitError(1, nil)
}

func schemaPathDiagnostic(path, message string) schema.Diagnostic {
	position := schema.Position{Line: 1, Column: 1}
	return schema.Diagnostic{
		Severity: schema.SeverityError,
		File:     path,
		Range:    schema.Range{Start: position, End: position},
		Message:  message,
	}
}
