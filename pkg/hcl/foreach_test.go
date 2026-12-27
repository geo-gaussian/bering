package hcl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

func parseFixture(t *testing.T, name string) ParsedFile {
	t.Helper()
	path := filepath.Join("testdata", "foreach", name)
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	parsed, diagnostics := ParseFile(path, source)
	if len(diagnostics) != 0 {
		t.Fatalf("ParseFile(%s) diagnostics = %#v", name, diagnostics)
	}
	return parsed
}

func TestExpandFilesMapFixture(t *testing.T) {
	file := parseFixture(t, "map.hcl")
	parsed, diagnostics := ParseFile(file.Path, file.Source)
	if len(diagnostics) != 0 {
		t.Fatalf("ParseFile() diagnostics = %#v", diagnostics)
	}
	evaluated := Evaluate([]ParsedFile{parsed}, nil)
	if len(evaluated.Diagnostics) != 0 {
		t.Fatalf("Evaluate() diagnostics = %#v", evaluated.Diagnostics)
	}
	expanded, diagnostics := ExpandFiles([]ParsedFile{parsed}, evaluated.Variables, evaluated.Locals)
	if len(diagnostics) != 0 {
		t.Fatalf("ExpandFiles() diagnostics = %#v", diagnostics)
	}
	if len(expanded) != 3 {
		t.Fatalf("len(expanded) = %d, want 3", len(expanded))
	}
	var names, keys, values []string
	for _, block := range expanded {
		if block.Block.Type == "locals" {
			if block.HasEach {
				t.Fatalf("locals block unexpectedly has each: %#v", block)
			}
			continue
		}
		if !block.HasEach || block.Block.Type != "dynamic_column" {
			t.Fatalf("unexpected block %#v", block)
		}
		keys = append(keys, block.EachKey.AsString())
		values = append(values, block.EachValue.AsString())
		name, nameDiagnostics := EvalExpression(block.Block.Body.Attributes["name"].Expr, block.EvalContext)
		if len(nameDiagnostics) != 0 {
			t.Fatalf("name eval diagnostics = %#v", nameDiagnostics)
		}
		names = append(names, name.AsString())
	}
	if strings.Join(keys, ",") != "created_at,email" {
		t.Fatalf("keys = %v", keys)
	}
	if strings.Join(names, ",") != "created_at,email" {
		t.Fatalf("names = %v", names)
	}
	if strings.Join(values, ",") != "timestamp,text" {
		t.Fatalf("values = %v", values)
	}
}

func TestExpandFilesListFixture(t *testing.T) {
	file := parseFixture(t, "list.hcl")
	expanded, diagnostics := ExpandBlocks(file.Body.Blocks, NewEvalContext(nil, nil), file.Path)
	if len(diagnostics) != 0 {
		t.Fatalf("ExpandBlocks() diagnostics = %#v", diagnostics)
	}
	if len(expanded) != 2 {
		t.Fatalf("len(expanded) = %d, want 2", len(expanded))
	}
	if expanded[0].EachKey.AsString() != "0" || expanded[0].EachValue.AsString() != "beta" {
		t.Fatalf("first block = %#v", expanded[0])
	}
	if expanded[1].EachKey.AsString() != "1" || expanded[1].EachValue.AsString() != "alpha" {
		t.Fatalf("second block = %#v", expanded[1])
	}
	value, evalDiagnostics := EvalExpression(expanded[1].Block.Body.Attributes["value"].Expr, expanded[1].EvalContext)
	if len(evalDiagnostics) != 0 || value.AsString() != "alpha" {
		t.Fatalf("value eval = %#v, %#v", value, evalDiagnostics)
	}
}

func TestExpandSetAndNonForEach(t *testing.T) {
	parsed, diagnostics := ParseFile("set.hcl", []byte(`
dynamic "item" {
  for_each = var.items
  name     = each.key
}
plain "static" {}
`))
	if len(diagnostics) != 0 {
		t.Fatalf("ParseFile() diagnostics = %#v", diagnostics)
	}
	items := cty.SetVal([]cty.Value{cty.StringVal("z"), cty.StringVal("a")})
	expanded, diagnostics := ExpandFiles([]ParsedFile{parsed}, map[string]cty.Value{"items": items}, nil)
	if len(diagnostics) != 0 {
		t.Fatalf("ExpandFiles() diagnostics = %#v", diagnostics)
	}
	if len(expanded) != 3 {
		t.Fatalf("len(expanded) = %d, want 3", len(expanded))
	}
	if expanded[0].EachKey.AsString() != "a" || expanded[0].EachValue.AsString() != "a" {
		t.Fatalf("first expanded = %#v", expanded[0])
	}
	if expanded[1].EachKey.AsString() != "z" {
		t.Fatalf("second expanded = %#v", expanded[1])
	}
	if expanded[2].HasEach || expanded[2].Block.Type != "plain" || expanded[2].EvalContext == nil {
		t.Fatalf("plain block = %#v", expanded[2])
	}
	plain, _ := ExpandBlocks(parsed.Body.Blocks[1:], nil, parsed.Path)
	if len(plain) != 1 || plain[0].EvalContext == nil || plain[0].HasEach {
		t.Fatalf("ExpandBlocks(nil base) = %#v", plain)
	}
}

func TestExpandEmptyAndDuplicates(t *testing.T) {
	empty := parseFixture(t, "empty.hcl")
	expanded, diagnostics := ExpandBlocks(empty.Body.Blocks, nil, empty.Path)
	if len(expanded) != 0 || len(diagnostics) != 0 {
		t.Fatalf("empty expansion = %#v, %#v", expanded, diagnostics)
	}
	duplicate := parseFixture(t, "duplicate.hcl")
	expanded, diagnostics = ExpandBlocks(duplicate.Body.Blocks, nil, duplicate.Path)
	if len(expanded) != 1 || len(diagnostics) != 1 {
		t.Fatalf("duplicate expansion = %d blocks, %#v", len(expanded), diagnostics)
	}
	if !strings.Contains(diagnostics[0].Message, `duplicate generated dynamic_column name "same"`) {
		t.Fatalf("duplicate diagnostic = %q", diagnostics[0].Message)
	}
}

func TestExpandDuplicateAcrossFilesAndNoName(t *testing.T) {
	first, _ := ParseFile("a.hcl", []byte("dynamic \"x\" {\n  for_each = [\"a\"]\n  name = \"same\"\n}\n"))
	second, _ := ParseFile("b.hcl", []byte("dynamic \"x\" {\n  for_each = [\"a\"]\n  name = \"same\"\n}\n"))
	expanded, diagnostics := ExpandFiles([]ParsedFile{first, second}, nil, nil)
	if len(expanded) != 1 || len(diagnostics) == 0 {
		t.Fatalf("cross-file duplicate = %d blocks, %#v", len(expanded), diagnostics)
	}
	noName, _ := ParseFile("c.hcl", []byte("dynamic \"label\" {\n  for_each = [\"a\", \"b\"]\n}\n"))
	expanded, diagnostics = ExpandBlocks(noName.Body.Blocks, nil, noName.Path)
	if len(expanded) != 1 || len(diagnostics) == 0 || !strings.Contains(diagnostics[0].Message, `duplicate generated dynamic name "label"`) {
		t.Fatalf("no-name duplicate = %d blocks, %#v", len(expanded), diagnostics)
	}
	noLabel, _ := ParseFile("d.hcl", []byte("dynamic {\n  for_each = [\"a\", \"b\"]\n}\n"))
	expanded, diagnostics = ExpandBlocks(noLabel.Body.Blocks, nil, noLabel.Path)
	if len(expanded) != 1 || len(diagnostics) == 0 || !strings.Contains(diagnostics[0].Message, `duplicate generated dynamic name "dynamic"`) {
		t.Fatalf("no-label duplicate = %d blocks, %#v", len(expanded), diagnostics)
	}
}

func TestExpandErrors(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{name: "eval error", source: `dynamic "x" { for_each = local.missing }`},
		{name: "null collection", source: `dynamic "x" { for_each = null }`},
		{name: "wrong type", source: `dynamic "x" { for_each = "text" }`},
		{name: "null list item", source: `dynamic "x" { for_each = ["a", null] }`},
		{name: "null map item", source: `dynamic "x" { for_each = { a = null } }`},
		{name: "null set item", source: `dynamic "x" { for_each = var.set }`},
		{name: "invalid name eval", source: "dynamic \"x\" {\n  for_each = [\"a\"]\n  name = local.missing\n}"},
		{name: "non-string name", source: "dynamic \"x\" {\n  for_each = [\"a\"]\n  name = 5\n}"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			parsed, diagnostics := ParseFile("error.hcl", []byte(testCase.source))
			if len(diagnostics) != 0 {
				t.Fatalf("ParseFile() diagnostics = %#v", diagnostics)
			}
			variables := map[string]cty.Value{
				"set": cty.SetVal([]cty.Value{cty.NullVal(cty.String)}),
			}
			expanded, diagnostics := ExpandFiles([]ParsedFile{parsed}, variables, nil)
			if len(diagnostics) == 0 {
				t.Fatalf("ExpandFiles() returned no diagnostics (blocks=%d)", len(expanded))
			}
		})
	}
}

func TestContextWithEach(t *testing.T) {
	base := NewEvalContext(map[string]cty.Value{"name": cty.StringVal("bering")}, nil)
	ctx := ContextWithEach(base, cty.StringVal("k"), cty.StringVal("v"))
	expr, diagnostics := hclsyntax.ParseExpression([]byte(`"${each.key}:${each.value}:${var.name}"`), "each.hcl", hcl.Pos{Line: 1, Column: 1})
	if diagnostics.HasErrors() {
		t.Fatalf("ParseExpression() error = %v", diagnostics)
	}
	value, evalDiagnostics := EvalExpression(expr, ctx)
	if len(evalDiagnostics) != 0 || value.AsString() != "k:v:bering" {
		t.Fatalf("EvalExpression() = %#v, %#v", value, evalDiagnostics)
	}
	if _, ok := base.Variables["each"]; ok {
		t.Fatal("ContextWithEach mutated base variables")
	}
	nilBase := ContextWithEach(nil, cty.StringVal("k"), cty.StringVal("v"))
	if nilBase.Functions == nil {
		t.Fatal("ContextWithEach(nil) missing functions")
	}
}
