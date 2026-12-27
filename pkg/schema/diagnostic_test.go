package schema

import (
	"reflect"
	"testing"
)

func TestDiagnosticString(t *testing.T) {
	d := Diagnostic{
		Severity: SeverityError,
		File:     "schema.hcl",
		Range:    Range{Start: Position{Line: 2, Column: 5}, End: Position{Line: 2, Column: 9}},
		Message:  "invalid column",
	}
	if got, want := d.String(), "schema.hcl:2:5: error: invalid column"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	d.Hint = "did you mean id?"
	if got, want := d.String(), "schema.hcl:2:5: error: invalid column\nhint: did you mean id?"; got != want {
		t.Fatalf("String() with hint = %q, want %q", got, want)
	}
}

func TestSortDiagnosticsDeterministic(t *testing.T) {
	base := func(
		severity Severity, file string, startLine, startColumn, endLine, endColumn int,
		message, hint string,
	) Diagnostic {
		return Diagnostic{
			Severity: severity,
			File:     file,
			Range: Range{
				Start: Position{Line: startLine, Column: startColumn},
				End:   Position{Line: endLine, Column: endColumn},
			},
			Message: message,
			Hint:    hint,
		}
	}
	input := []Diagnostic{
		base(SeverityWarning, "b.hcl", 1, 1, 1, 2, "warn", ""),
		base(SeverityError, "a.hcl", 2, 1, 2, 2, "line two", ""),
		base(SeverityError, "a.hcl", 1, 3, 1, 4, "col three", ""),
		base(SeverityError, "a.hcl", 1, 2, 1, 4, "col two", ""),
		base(SeverityError, "a.hcl", 1, 2, 2, 1, "end line two", ""),
		base(SeverityError, "a.hcl", 1, 2, 3, 1, "end line three", ""),
		base(SeverityError, "a.hcl", 1, 2, 1, 3, "end line", ""),
		base(SeverityError, "a.hcl", 1, 2, 1, 2, "end col", ""),
		base(SeverityWarning, "a.hcl", 1, 2, 1, 2, "end col", ""),
		base(SeverityError, "a.hcl", 1, 2, 1, 2, "message b", ""),
		base(SeverityError, "a.hcl", 1, 2, 1, 2, "message a", "z hint"),
		base(SeverityError, "a.hcl", 1, 2, 1, 2, "message a", "a hint"),
	}
	want := []Diagnostic{
		base(SeverityError, "a.hcl", 1, 2, 1, 2, "end col", ""),
		base(SeverityError, "a.hcl", 1, 2, 1, 2, "message a", "a hint"),
		base(SeverityError, "a.hcl", 1, 2, 1, 2, "message a", "z hint"),
		base(SeverityError, "a.hcl", 1, 2, 1, 2, "message b", ""),
		base(SeverityWarning, "a.hcl", 1, 2, 1, 2, "end col", ""),
		base(SeverityError, "a.hcl", 1, 2, 1, 3, "end line", ""),
		base(SeverityError, "a.hcl", 1, 2, 1, 4, "col two", ""),
		base(SeverityError, "a.hcl", 1, 2, 2, 1, "end line two", ""),
		base(SeverityError, "a.hcl", 1, 2, 3, 1, "end line three", ""),
		base(SeverityError, "a.hcl", 1, 3, 1, 4, "col three", ""),
		base(SeverityError, "a.hcl", 2, 1, 2, 2, "line two", ""),
		base(SeverityWarning, "b.hcl", 1, 1, 1, 2, "warn", ""),
	}
	SortDiagnostics(input)
	if !reflect.DeepEqual(input, want) {
		t.Fatalf("SortDiagnostics() =\n%#v\nwant\n%#v", input, want)
	}
}
