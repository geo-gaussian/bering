package command

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/spf13/cobra"
)

// Hooks keep filesystem failures deterministic in tests without weakening
// production error handling.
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

func newSchemaFormatCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "format [paths...]",
		Short: "Canonically format schema files",
		Long: `Validate schema files and rewrite them in canonical Bering HCL format.

Directories contribute their immediate .hcl and .pg.hcl files in lexical
order. With no paths, the current directory is used.`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, arguments []string) error {
			return runSchemaFormat(cmd, arguments)
		},
	}
	return command
}

func runSchemaFormat(cmd *cobra.Command, arguments []string) error {
	paths, diagnostics := discoverSchemaFiles(arguments)
	if len(diagnostics) > 0 {
		return reportSchemaFormatDiagnostics(cmd, diagnostics)
	}
	files, diagnostics := loadSchemaFiles(paths)
	if len(diagnostics) > 0 {
		return reportSchemaFormatDiagnostics(cmd, diagnostics)
	}
	formatted, diagnostics := formatSchemaFiles(files)
	if len(diagnostics) > 0 {
		return reportSchemaFormatDiagnostics(cmd, diagnostics)
	}
	changes := schemaFileChanges(files, formatted)

	for _, change := range changes {
		if err := writeSchemaFileAtomic(change.path, change.content, change.mode); err != nil {
			return reportSchemaFormatDiagnostics(cmd, []schema.Diagnostic{
				schemaPathDiagnostic(change.path, "cannot write schema file"),
			})
		}
	}
	return nil
}

func discoverSchemaFiles(arguments []string) ([]string, []schema.Diagnostic) {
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
			if !isSchemaFile(argument) {
				diagnostics = append(diagnostics, schemaPathDiagnostic(
					argument, "explicit path is not a schema file; expected .hcl or .pg.hcl",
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
			if entry.IsDir() || !isSchemaFile(entry.Name()) {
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

func isSchemaFile(path string) bool {
	return strings.HasSuffix(filepath.Base(path), ".hcl")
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
