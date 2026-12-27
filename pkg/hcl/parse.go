package hcl

import (
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

// ParsedFile is one parsed Bering HCL file with its original source.
type ParsedFile struct {
	Path   string
	Source []byte
	Body   *hclsyntax.Body
}

// ParseFile parses one Bering HCL source file into its syntax body and
// converted source-located diagnostics.
func ParseFile(path string, source []byte) (ParsedFile, []schema.Diagnostic) {
	parsed, diagnostics := hclsyntax.ParseConfig(source, path, hcl.Pos{Line: 1, Column: 1})
	return ParsedFile{
		Path:   path,
		Source: source,
		Body:   parsed.Body.(*hclsyntax.Body),
	}, convertHCLDiagnostics(path, diagnostics)
}
