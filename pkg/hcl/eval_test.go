package hcl

import (
	"strings"
	"testing"

	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/zclconf/go-cty/cty"
)

func evaluateSource(t *testing.T, source string, overrides map[string]string) *EvalResult {
	t.Helper()
	parsed, diagnostics := ParseFile("eval.hcl", []byte(source))
	if len(diagnostics) != 0 {
		t.Fatalf("ParseFile() diagnostics = %#v", diagnostics)
	}
	return Evaluate([]ParsedFile{parsed}, overrides)
}

func hasDiagnosticContaining(result *EvalResult, substr string) bool {
	for _, diagnostic := range result.Diagnostics {
		if strings.Contains(diagnostic.Message, substr) {
			return true
		}
	}
	return false
}

func TestEvaluateVariablesAndOverrides(t *testing.T) {
	source := `
variable "environment" {
  type        = string
  default     = "production"
  description = "deployment environment"
}
variable "replicas" {
  type    = number
  default = 3
}
variable "untyped" {
  default = 5
}
variable "required" {
  type = bool
}
`
	result := evaluateSource(t, source, map[string]string{"required": "true"})
	if len(result.Diagnostics) != 0 {
		t.Fatalf("Evaluate() diagnostics = %#v", result.Diagnostics)
	}
	if !result.Variables["environment"].RawEquals(cty.StringVal("production")) {
		t.Fatalf("environment = %#v", result.Variables["environment"])
	}
	if !result.Variables["replicas"].RawEquals(cty.NumberIntVal(3)) {
		t.Fatalf("replicas = %#v", result.Variables["replicas"])
	}
	if !result.Variables["untyped"].RawEquals(cty.NumberIntVal(5)) {
		t.Fatalf("untyped = %#v", result.Variables["untyped"])
	}
	if !result.Variables["required"].RawEquals(cty.True) {
		t.Fatalf("required = %#v", result.Variables["required"])
	}

	overridden := evaluateSource(t, source, map[string]string{
		"environment": "staging",
		"replicas":    "7",
		"required":    "false",
	})
	if len(overridden.Diagnostics) != 0 {
		t.Fatalf("overridden diagnostics = %#v", overridden.Diagnostics)
	}
	if !overridden.Variables["environment"].RawEquals(cty.StringVal("staging")) {
		t.Fatalf("environment override = %#v", overridden.Variables["environment"])
	}
	if !overridden.Variables["replicas"].RawEquals(cty.NumberIntVal(7)) {
		t.Fatalf("replicas override = %#v", overridden.Variables["replicas"])
	}
	if !overridden.Variables["required"].RawEquals(cty.False) {
		t.Fatalf("required override = %#v", overridden.Variables["required"])
	}

	literalOverride := evaluateSource(t, `variable "items" {}`, map[string]string{"items": "[1, 2]"})
	wantItems := cty.TupleVal([]cty.Value{cty.NumberIntVal(1), cty.NumberIntVal(2)})
	if len(literalOverride.Diagnostics) != 0 ||
		!literalOverride.Variables["items"].RawEquals(wantItems) {
		t.Fatalf("literal override = %#v, %#v", literalOverride.Variables["items"], literalOverride.Diagnostics)
	}
	fallbackOverride := evaluateSource(t, `variable "items" { type = string }`, map[string]string{"items": "plain-name"})
	if len(fallbackOverride.Diagnostics) != 0 ||
		!fallbackOverride.Variables["items"].RawEquals(cty.StringVal("plain-name")) {
		t.Fatalf("fallback override = %#v, %#v", fallbackOverride.Variables["items"], fallbackOverride.Diagnostics)
	}
	parseFailure := evaluateSource(t, `variable "items" { type = string }`, map[string]string{"items": "["})
	if len(parseFailure.Diagnostics) != 0 || !parseFailure.Variables["items"].RawEquals(cty.StringVal("[")) {
		t.Fatalf("parse failure override = %#v, %#v", parseFailure.Variables["items"], parseFailure.Diagnostics)
	}
}

func TestEvaluateVariableErrors(t *testing.T) {
	t.Run("duplicate variable", func(t *testing.T) {
		result := evaluateSource(t, `variable "x" { default = 1 }
variable "x" { default = 2 }`, nil)
		if !hasDiagnosticContaining(result, `duplicate variable "x"`) {
			t.Fatalf("diagnostics = %#v", result.Diagnostics)
		}
		if !result.Variables["x"].RawEquals(cty.NumberIntVal(1)) {
			t.Fatalf("x = %#v", result.Variables["x"])
		}
	})
	t.Run("missing label", func(t *testing.T) {
		result := evaluateSource(t, `variable { default = 1 }`, nil)
		if !hasDiagnosticContaining(result, "exactly one label") {
			t.Fatalf("diagnostics = %#v", result.Diagnostics)
		}
	})
	t.Run("unknown attribute", func(t *testing.T) {
		result := evaluateSource(t, `variable "x" {
  bad     = 1
  default = 2
}`, nil)
		if !hasDiagnosticContaining(result, `unknown variable attribute "bad"`) {
			t.Fatalf("diagnostics = %#v", result.Diagnostics)
		}
	})
	t.Run("invalid type constraint", func(t *testing.T) {
		result := evaluateSource(t, `variable "x" {
  type    = list(string, number)
  default = "a"
}`, nil)
		if len(result.Diagnostics) == 0 {
			t.Fatal("expected type constraint diagnostics")
		}
	})
	t.Run("description not string and eval error", func(t *testing.T) {
		result := evaluateSource(t, `variable "a" {
  description = 5
  default     = 1
}
variable "b" {
  description = var.missing
  default     = 1
}`, nil)
		if !hasDiagnosticContaining(result, "description must be a string") {
			t.Fatalf("diagnostics = %#v", result.Diagnostics)
		}
		if len(result.Diagnostics) < 2 {
			t.Fatalf("diagnostics = %#v", result.Diagnostics)
		}
	})
	t.Run("invalid override and unknown override", func(t *testing.T) {
		result := evaluateSource(t, `variable "count" { type = number }`, map[string]string{"count": "lots", "unknown": "1"})
		if !hasDiagnosticContaining(result, `invalid value for variable "count"`) ||
			!hasDiagnosticContaining(result, `unknown variable override "unknown"`) {
			t.Fatalf("diagnostics = %#v", result.Diagnostics)
		}
	})
	t.Run("missing value", func(t *testing.T) {
		result := evaluateSource(t, `variable "required" { type = string }`, nil)
		if !hasDiagnosticContaining(result, `variable "required" requires a value`) {
			t.Fatalf("diagnostics = %#v", result.Diagnostics)
		}
	})
	t.Run("invalid default", func(t *testing.T) {
		result := evaluateSource(t, `variable "count" {
  type    = number
  default = "many"
}`, nil)
		if !hasDiagnosticContaining(result, `invalid default for variable "count"`) {
			t.Fatalf("diagnostics = %#v", result.Diagnostics)
		}
	})
	t.Run("default evaluation error", func(t *testing.T) {
		result := evaluateSource(t, `variable "x" { default = var.other }`, nil)
		if len(result.Diagnostics) == 0 {
			t.Fatal("expected default evaluation diagnostics")
		}
	})
}

func TestEvaluateLocals(t *testing.T) {
	source := `
variable "env" {
  default = "dev"
}
locals {
  base  = "app"
  name  = "${local.base}_${var.env}"
  alias = local.name
}
`
	result := evaluateSource(t, source, nil)
	if len(result.Diagnostics) != 0 {
		t.Fatalf("Evaluate() diagnostics = %#v", result.Diagnostics)
	}
	for name, want := range map[string]string{"base": "app", "name": "app_dev", "alias": "app_dev"} {
		if !result.Locals[name].RawEquals(cty.StringVal(want)) {
			t.Fatalf("local %q = %#v, want %q", name, result.Locals[name], want)
		}
	}
}

func TestEvaluateLocalErrors(t *testing.T) {
	t.Run("duplicate and labelled locals", func(t *testing.T) {
		result := evaluateSource(t, `locals "bad" { a = 1 }
locals { a = 2 }`, nil)
		if !hasDiagnosticContaining(result, "must not have labels") ||
			!hasDiagnosticContaining(result, `duplicate local "a"`) {
			t.Fatalf("diagnostics = %#v", result.Diagnostics)
		}
		if !result.Locals["a"].RawEquals(cty.NumberIntVal(1)) {
			t.Fatalf("a = %#v", result.Locals["a"])
		}
	})
	t.Run("unknown local", func(t *testing.T) {
		result := evaluateSource(t, `locals { a = local.missing }`, nil)
		if !hasDiagnosticContaining(result, `references unknown local "missing"`) {
			t.Fatalf("diagnostics = %#v", result.Diagnostics)
		}
	})
	t.Run("cycle", func(t *testing.T) {
		result := evaluateSource(t, `locals {
  a = local.b
  b = local.a
}`, nil)
		if !hasDiagnosticContaining(result, "cyclic local reference") {
			t.Fatalf("diagnostics = %#v", result.Diagnostics)
		}
	})
	t.Run("evaluation error", func(t *testing.T) {
		result := evaluateSource(t, `locals { a = unknown_function() }`, nil)
		if len(result.Diagnostics) == 0 {
			t.Fatal("expected local evaluation diagnostics")
		}
	})
}

func TestEvaluateDirectoryResults(t *testing.T) {
	parsed, diagnostics := ParseFile("dir.hcl", []byte(`variable "a" { default = 1 }
locals { b = var.a }`))
	if len(diagnostics) != 0 {
		t.Fatalf("ParseFile() diagnostics = %#v", diagnostics)
	}
	loaded := &LoadResult{
		Directory: &schema.SchemaDirectory{Files: []string{"dir.hcl"}},
		Files:     []ParsedFile{parsed},
	}
	result := EvaluateDirectory(loaded, nil)
	if len(result.Diagnostics) != 0 || len(loaded.Diagnostics) != 0 {
		t.Fatalf("EvaluateDirectory() diagnostics = %#v, loaded = %#v", result.Diagnostics, loaded.Diagnostics)
	}
	if len(loaded.Directory.Variables) != 1 || len(loaded.Directory.Locals) != 1 {
		t.Fatalf("directory variables/locals = %#v / %#v", loaded.Directory.Variables, loaded.Directory.Locals)
	}
	nilDirectory := &LoadResult{Files: []ParsedFile{parsed}}
	EvaluateDirectory(nilDirectory, nil)
	if len(nilDirectory.Diagnostics) != 0 {
		t.Fatalf("nil directory diagnostics = %#v", nilDirectory.Diagnostics)
	}
}
