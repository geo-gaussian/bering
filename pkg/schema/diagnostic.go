package schema

import (
	"fmt"
	"sort"
	"strings"
)

// Severity classifies a diagnostic.
type Severity string

const (
	// SeverityError marks a blocking validation or parsing error.
	SeverityError Severity = "error"
	// SeverityWarning marks a non-blocking diagnostic.
	SeverityWarning Severity = "warning"
)

// Position is a one-based line and column in a source file.
type Position struct {
	Line   int
	Column int
}

// Range is a source range with start and end positions.
type Range struct {
	Start Position
	End   Position
}

// Diagnostic is a source-located message produced while loading, validating or
// inspecting a schema.
type Diagnostic struct {
	Severity Severity
	File     string
	Range    Range
	Message  string
	Hint     string
}

// String renders the diagnostic deterministically.
func (d Diagnostic) String() string {
	base := fmt.Sprintf("%s:%d:%d: %s: %s",
		d.File, d.Range.Start.Line, d.Range.Start.Column, d.Severity, d.Message)
	if d.Hint == "" {
		return base
	}
	return base + "\nhint: " + d.Hint
}

// SortDiagnostics orders diagnostics by file, start position, end position,
// severity, message and hint so output is deterministic.
func SortDiagnostics(diagnostics []Diagnostic) {
	sort.SliceStable(diagnostics, func(i, j int) bool {
		return diagnosticLess(diagnostics[i], diagnostics[j])
	})
}

func diagnosticLess(a, b Diagnostic) bool {
	if c := strings.Compare(a.File, b.File); c != 0 {
		return c < 0
	}
	if a.Range.Start.Line != b.Range.Start.Line {
		return a.Range.Start.Line < b.Range.Start.Line
	}
	if a.Range.Start.Column != b.Range.Start.Column {
		return a.Range.Start.Column < b.Range.Start.Column
	}
	if a.Range.End.Line != b.Range.End.Line {
		return a.Range.End.Line < b.Range.End.Line
	}
	if a.Range.End.Column != b.Range.End.Column {
		return a.Range.End.Column < b.Range.End.Column
	}
	if a.Severity != b.Severity {
		return a.Severity < b.Severity
	}
	if a.Message != b.Message {
		return a.Message < b.Message
	}
	return a.Hint < b.Hint
}
