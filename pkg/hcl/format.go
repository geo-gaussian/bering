package hcl

import (
	"bytes"

	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclwrite"
)

// Format parses and canonically formats a Bering HCL document while preserving
// comments and object order. It returns nil output when errors are present.
func Format(source []byte, filename string) ([]byte, []schema.Diagnostic) {
	normalized := normalizeLineEndings(source)
	file, diagnostics := hclwrite.ParseConfig(normalized, filename, hcl.Pos{Line: 1, Column: 1})
	converted := convertHCLDiagnostics(filename, diagnostics)
	if diagnostics.HasErrors() {
		return nil, converted
	}
	return hclwrite.Format(file.Bytes()), converted
}

func normalizeLineEndings(source []byte) []byte {
	if !bytes.Contains(source, []byte("\r")) {
		return source
	}
	normalized := bytes.ReplaceAll(source, []byte("\r\n"), []byte("\n"))
	return bytes.ReplaceAll(normalized, []byte("\r"), []byte("\n"))
}
