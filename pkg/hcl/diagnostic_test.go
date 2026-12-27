package hcl

import (
	"testing"

	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
)

func TestConvertHCLDiagnostics(t *testing.T) {
	if got := convertHCLDiagnostics("default.hcl", nil); got != nil {
		t.Fatalf("empty diagnostics = %#v, want nil", got)
	}
	subject := &hcl.Range{
		Filename: "subject.hcl",
		Start:    hcl.Pos{Line: 2, Column: 3},
		End:      hcl.Pos{Line: 2, Column: 7},
	}
	contextRange := &hcl.Range{
		Filename: "context.hcl",
		Start:    hcl.Pos{Line: 5, Column: 1},
		End:      hcl.Pos{Line: 5, Column: 4},
	}
	cases := []struct {
		name       string
		fallback   string
		diagnostic *hcl.Diagnostic
		want       schema.Diagnostic
	}{
		{
			name:     "subject with summary and detail",
			fallback: "fallback.hcl",
			diagnostic: &hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  "Invalid block",
				Detail:   "missing label",
				Subject:  subject,
			},
			want: schema.Diagnostic{
				Severity: schema.SeverityError,
				File:     "subject.hcl",
				Range: schema.Range{
					Start: schema.Position{Line: 2, Column: 3},
					End:   schema.Position{Line: 2, Column: 7},
				},
				Message: "Invalid block: missing label",
			},
		},
		{
			name:     "context warning with detail only",
			fallback: "fallback.hcl",
			diagnostic: &hcl.Diagnostic{
				Severity: hcl.DiagWarning,
				Detail:   "deprecated",
				Context:  contextRange,
			},
			want: schema.Diagnostic{
				Severity: schema.SeverityWarning,
				File:     "context.hcl",
				Range: schema.Range{
					Start: schema.Position{Line: 5, Column: 1},
					End:   schema.Position{Line: 5, Column: 4},
				},
				Message: "deprecated",
			},
		},
		{
			name:     "subject without filename falls back to default",
			fallback: "fallback.hcl",
			diagnostic: &hcl.Diagnostic{
				Severity: hcl.DiagInvalid,
				Summary:  "summary only",
				Subject: &hcl.Range{
					Start: hcl.Pos{Line: 7, Column: 8},
					End:   hcl.Pos{Line: 7, Column: 9},
				},
			},
			want: schema.Diagnostic{
				Severity: schema.SeverityError,
				File:     "fallback.hcl",
				Range: schema.Range{
					Start: schema.Position{Line: 7, Column: 8},
					End:   schema.Position{Line: 7, Column: 9},
				},
				Message: "summary only",
			},
		},
		{
			name:     "no subject or context",
			fallback: "fallback.hcl",
			diagnostic: &hcl.Diagnostic{
				Severity: hcl.DiagError,
			},
			want: schema.Diagnostic{
				Severity: schema.SeverityError,
				File:     "fallback.hcl",
				Range: schema.Range{
					Start: schema.Position{Line: 1, Column: 1},
					End:   schema.Position{Line: 1, Column: 1},
				},
				Message: "",
			},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := convertHCLDiagnostic(testCase.fallback, testCase.diagnostic)
			if got != testCase.want {
				t.Fatalf("convertHCLDiagnostic() = %#v, want %#v", got, testCase.want)
			}
		})
	}
}
