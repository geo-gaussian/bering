package hcl

import (
	"testing"

	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

func TestFunctionsCuratedCopy(t *testing.T) {
	functions := Functions()
	want := []string{
		"coalesce", "concat", "contains", "format", "join", "jsondecode",
		"jsonencode", "keys", "length", "lookup", "lower", "merge", "replace",
		"split", "trim", "trimprefix", "trimspace", "trimsuffix", "upper",
		"values",
	}
	if len(functions) != len(want) {
		t.Fatalf("Functions() has %d entries, want %d", len(functions), len(want))
	}
	for _, name := range want {
		if _, ok := functions[name]; !ok {
			t.Fatalf("Functions() missing %q", name)
		}
	}
	delete(functions, "lower")
	if _, ok := Functions()["lower"]; !ok {
		t.Fatal("Functions() returned shared map")
	}
}

func TestFunctionExpressions(t *testing.T) {
	source := []byte(`
variable "name" {
  default = "bering"
}
locals {
  upper_name = upper(var.name)
  parts      = split("-", "a-b")
  encoded    = jsonencode({ name = local.upper_name })
}
`)
	parsed, diagnostics := ParseFile("functions.hcl", source)
	if len(diagnostics) != 0 {
		t.Fatalf("ParseFile() diagnostics = %#v", diagnostics)
	}
	result := Evaluate([]ParsedFile{parsed}, nil)
	if len(result.Diagnostics) != 0 {
		t.Fatalf("Evaluate() diagnostics = %#v", result.Diagnostics)
	}
	if got := result.Locals["upper_name"]; !got.RawEquals(cty.StringVal("BERING")) {
		t.Fatalf("upper_name = %#v", got)
	}
	if got := result.Locals["parts"]; !got.RawEquals(cty.ListVal([]cty.Value{cty.StringVal("a"), cty.StringVal("b")})) {
		t.Fatalf("parts = %#v", got)
	}
	if got := result.Locals["encoded"]; !got.RawEquals(cty.StringVal(`{"name":"BERING"}`)) {
		t.Fatalf("encoded = %#v", got)
	}
}

func TestEvalExpressionAndContext(t *testing.T) {
	expr, diagnostics := hclsyntax.ParseExpression([]byte(`upper(var.name)`), "expr.hcl", hcl.Pos{Line: 1, Column: 1})
	if diagnostics.HasErrors() {
		t.Fatalf("ParseExpression() error = %v", diagnostics)
	}
	ctx := NewEvalContext(map[string]cty.Value{"name": cty.StringVal("bering")}, nil)
	value, evalDiagnostics := EvalExpression(expr, ctx)
	if len(evalDiagnostics) != 0 || !value.RawEquals(cty.StringVal("BERING")) {
		t.Fatalf("EvalExpression() = %#v, %#v", value, evalDiagnostics)
	}
	empty := NewEvalContext(nil, nil)
	if _, ok := empty.Variables["var"]; !ok {
		t.Fatal("empty context missing var object")
	}
	if _, ok := empty.Variables["local"]; !ok {
		t.Fatal("empty context missing local object")
	}
	bad, diagnostics := hclsyntax.ParseExpression([]byte(`missing_function("x")`), "bad.hcl", hcl.Pos{Line: 1, Column: 1})
	if diagnostics.HasErrors() {
		t.Fatalf("ParseExpression(bad) error = %v", diagnostics)
	}
	if _, diagnostics := EvalExpression(bad, ctx); len(diagnostics) == 0 {
		t.Fatal("EvalExpression(bad) returned no diagnostics")
	}
}

func TestParseVarOverrides(t *testing.T) {
	overrides, diagnostics := ParseVarOverrides([]string{"name=value", "empty=", "num=3"})
	if len(diagnostics) != 0 {
		t.Fatalf("ParseVarOverrides() diagnostics = %#v", diagnostics)
	}
	if overrides["name"] != "value" || overrides["empty"] != "" || overrides["num"] != "3" {
		t.Fatalf("ParseVarOverrides() = %#v", overrides)
	}
	_, diagnostics = ParseVarOverrides([]string{"missing", "=value", " name=value", "name =value", "a=1", "a=2"})
	if len(diagnostics) != 5 {
		t.Fatalf("ParseVarOverrides() diagnostics = %#v, want 5", diagnostics)
	}
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity != schema.SeverityError || diagnostic.File != "command line" {
			t.Fatalf("unexpected diagnostic %#v", diagnostic)
		}
	}
}
