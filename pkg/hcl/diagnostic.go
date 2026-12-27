package hcl

import (
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
)

func convertHCLDiagnostics(defaultFile string, diagnostics hcl.Diagnostics) []schema.Diagnostic {
	if len(diagnostics) == 0 {
		return nil
	}
	converted := make([]schema.Diagnostic, 0, len(diagnostics))
	for _, diagnostic := range diagnostics {
		converted = append(converted, convertHCLDiagnostic(defaultFile, diagnostic))
	}
	return converted
}

func convertHCLDiagnostic(defaultFile string, diagnostic *hcl.Diagnostic) schema.Diagnostic {
	file := defaultFile
	if diagnostic.Subject != nil && diagnostic.Subject.Filename != "" {
		file = diagnostic.Subject.Filename
	} else if diagnostic.Context != nil && diagnostic.Context.Filename != "" {
		file = diagnostic.Context.Filename
	}
	rng := schema.Range{
		Start: schema.Position{Line: 1, Column: 1},
		End:   schema.Position{Line: 1, Column: 1},
	}
	if diagnostic.Subject != nil {
		rng = convertHCLRange(diagnostic.Subject)
	} else if diagnostic.Context != nil {
		rng = convertHCLRange(diagnostic.Context)
	}
	return schema.Diagnostic{
		Severity: convertHCLSeverity(diagnostic.Severity),
		File:     file,
		Range:    rng,
		Message:  convertHCLMessage(diagnostic),
	}
}

func convertHCLRange(rng *hcl.Range) schema.Range {
	return schema.Range{
		Start: schema.Position{Line: rng.Start.Line, Column: rng.Start.Column},
		End:   schema.Position{Line: rng.End.Line, Column: rng.End.Column},
	}
}

func convertHCLSeverity(severity hcl.DiagnosticSeverity) schema.Severity {
	switch severity {
	case hcl.DiagWarning:
		return schema.SeverityWarning
	case hcl.DiagError:
		return schema.SeverityError
	default:
		return schema.SeverityError
	}
}

func convertHCLMessage(diagnostic *hcl.Diagnostic) string {
	switch {
	case diagnostic.Summary != "" && diagnostic.Detail != "":
		return diagnostic.Summary + ": " + diagnostic.Detail
	case diagnostic.Detail != "":
		return diagnostic.Detail
	default:
		return diagnostic.Summary
	}
}
