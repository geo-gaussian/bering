package hcl

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/geo-gaussian/bering/pkg/schema"
)

// LoadResult is the result of loading a schema directory.
type LoadResult struct {
	Directory   *schema.SchemaDirectory
	Files       []ParsedFile
	Diagnostics []schema.Diagnostic
}

var readFile = os.ReadFile

// LoadDirectory discovers immediate .hcl and .pg.hcl files in lexical order,
// parses them and returns sorted diagnostics.
func LoadDirectory(dir string) (*LoadResult, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read schema directory %s: %w", dir, err)
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".hcl") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	result := &LoadResult{Directory: &schema.SchemaDirectory{}}
	for _, name := range names {
		path := filepath.Join(dir, name)
		source, err := readFile(path)
		if err != nil {
			return nil, fmt.Errorf("read schema file %s: %w", path, err)
		}
		result.Directory.Files = append(result.Directory.Files, path)
		parsed, diagnostics := ParseFile(path, source)
		result.Files = append(result.Files, parsed)
		result.Diagnostics = append(result.Diagnostics, diagnostics...)
	}
	schema.SortDiagnostics(result.Diagnostics)
	return result, nil
}
