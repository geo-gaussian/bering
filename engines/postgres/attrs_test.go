package postgres

import (
	"os"
	"strings"
	"testing"

	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

func helperBlocks(t *testing.T) (map[string]*hclsyntax.Block, []byte) {
	t.Helper()
	source, err := os.ReadFile("testdata/helpers.hcl")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	parsed, diagnostics := beringhcl.ParseFile("testdata/helpers.hcl", source)
	if len(diagnostics) != 0 {
		t.Fatalf("ParseFile() diagnostics = %#v", diagnostics)
	}
	blocks := make(map[string]*hclsyntax.Block)
	for _, block := range parsed.Body.Blocks {
		blocks[block.Type] = block
	}
	return blocks, source
}

func helperContext(source []byte) beringhcl.BlockContext {
	return beringhcl.BlockContext{
		File: "testdata/helpers.hcl", Source: source,
		EvalContext: beringhcl.NewEvalContext(nil, nil),
	}
}

func TestAttributeHelpers(t *testing.T) {
	blocks, source := helperBlocks(t)
	ctx := helperContext(source)
	if diagnostics := checkAttributes(blocks["check_attrs"], "allowed"); len(diagnostics) != 1 ||
		!strings.Contains(diagnostics[0].Message, `unknown attribute "unknown"`) {
		t.Fatalf("checkAttributes() = %#v", diagnostics)
	}
	if diagnostics := rejectChildBlocks(blocks["refs_block"]); len(diagnostics) != 1 ||
		!strings.Contains(diagnostics[0].Message, `nested "child"`) {
		t.Fatalf("rejectChildBlocks() = %#v", diagnostics)
	}
	if label, diagnostics := blockLabel(blocks["single_label"]); label != "one" || len(diagnostics) != 0 {
		t.Fatalf("blockLabel(single) = %q, %#v", label, diagnostics)
	}
	if _, diagnostics := blockLabel(blocks["double_label"]); len(diagnostics) != 1 {
		t.Fatalf("blockLabel(double) = %#v", diagnostics)
	}
	if _, diagnostics := blockLabel(blocks["check_attrs"]); len(diagnostics) != 1 {
		t.Fatalf("blockLabel(none) = %#v", diagnostics)
	}

	block := blocks["string_block"]
	if value, diagnostics := decodeString(ctx, block, "good", true); value != "ok" || len(diagnostics) != 0 {
		t.Fatalf("decodeString(good) = %q, %#v", value, diagnostics)
	}
	if value, diagnostics := decodeString(ctx, block, "boolean", false); value != "" && len(diagnostics) == 0 {
		t.Fatalf("unexpected boolean string: %q", value)
	}
	if _, diagnostics := decodeString(ctx, block, "missing", true); len(diagnostics) != 1 {
		t.Fatalf("decodeString(missing required) = %#v", diagnostics)
	}
	if value, diagnostics := decodeString(ctx, block, "missing", false); value != "" || len(diagnostics) != 0 {
		t.Fatalf("decodeString(missing optional) = %q, %#v", value, diagnostics)
	}
	if _, diagnostics := decodeString(ctx, block, "number", false); len(diagnostics) != 1 {
		t.Fatalf("decodeString(number) = %#v", diagnostics)
	}
	if _, diagnostics := decodeString(ctx, block, "error", false); len(diagnostics) == 0 {
		t.Fatal("decodeString(error) returned no diagnostics")
	}

	if value, diagnostics := decodeBool(ctx, block, "boolean", false); !value || len(diagnostics) != 0 {
		t.Fatalf("decodeBool(boolean) = %v, %#v", value, diagnostics)
	}
	if value, diagnostics := decodeBool(ctx, block, "missing", true); !value || len(diagnostics) != 0 {
		t.Fatalf("decodeBool(missing) = %v, %#v", value, diagnostics)
	}
	if _, diagnostics := decodeBool(ctx, block, "number", false); len(diagnostics) != 1 {
		t.Fatalf("decodeBool(number) = %#v", diagnostics)
	}
	if _, diagnostics := decodeBool(ctx, block, "error", false); len(diagnostics) == 0 {
		t.Fatal("decodeBool(error) returned no diagnostics")
	}

	if value, diagnostics := decodeOptionalInt64(ctx, block, "int"); value == nil ||
		*value != 42 || len(diagnostics) != 0 {
		t.Fatalf("decodeOptionalInt64(int) = %v, %#v", value, diagnostics)
	}
	if value, diagnostics := decodeOptionalInt64(ctx, block, "missing"); value != nil || len(diagnostics) != 0 {
		t.Fatalf("decodeOptionalInt64(missing) = %v, %#v", value, diagnostics)
	}
	for _, name := range []string{"float", "big", "list", "error"} {
		if _, diagnostics := decodeOptionalInt64(ctx, block, name); len(diagnostics) == 0 {
			t.Fatalf("decodeOptionalInt64(%s) returned no diagnostics", name)
		}
	}

	listValues, listDiagnostics := decodeStringList(ctx, block, "list")
	if strings.Join(listValues, ",") != "a,b" || len(listDiagnostics) != 0 {
		t.Fatalf("decodeStringList(list) = %v, %#v", listValues, listDiagnostics)
	}
	for _, name := range []string{"missing", "badlist", "items", "error"} {
		if _, diagnostics := decodeStringList(ctx, block, name); len(diagnostics) == 0 {
			t.Fatalf("decodeStringList(%s) returned no diagnostics", name)
		}
	}
}

func TestReferenceHelpers(t *testing.T) {
	blocks, _ := helperBlocks(t)
	refs := blocks["refs_block"]

	goodRef, goodDiagnostics := decodeReference(refs, "good")
	if goodRef.address.String() != "schema.public" || len(goodDiagnostics) != 0 {
		t.Fatalf("decodeReference(good) = %#v, %#v", goodRef, goodDiagnostics)
	}
	parenRef, parenDiagnostics := decodeReference(refs, "paren")
	if parenRef.address.String() != "schema.public" || len(parenDiagnostics) != 0 {
		t.Fatalf("decodeReference(paren) = %#v, %#v", parenRef, parenDiagnostics)
	}
	for _, name := range []string{"missing", "bad_text", "root_only"} {
		if _, diagnostics := decodeReference(refs, name); len(diagnostics) == 0 {
			t.Fatalf("decodeReference(%s) returned no diagnostics", name)
		}
	}

	if refsList, diagnostics := decodeReferenceList(refs, "list", true); len(refsList) != 2 || len(diagnostics) != 0 {
		t.Fatalf("decodeReferenceList(list) = %#v, %#v", refsList, diagnostics)
	}
	parenList, parenListDiagnostics := decodeReferenceList(refs, "paren_list", true)
	if len(parenList) != 1 || len(parenListDiagnostics) != 0 {
		t.Fatalf("decodeReferenceList(paren_list) = %#v, %#v", parenList, parenListDiagnostics)
	}
	if refsList, diagnostics := decodeReferenceList(refs, "missing", false); refsList != nil || len(diagnostics) != 0 {
		t.Fatalf("decodeReferenceList(missing optional) = %#v, %#v", refsList, diagnostics)
	}
	for _, name := range []string{"missing", "bad_list", "bad_list_item", "error"} {
		if _, diagnostics := decodeReferenceList(refs, name, true); len(diagnostics) == 0 {
			t.Fatalf("decodeReferenceList(%s, required) returned no diagnostics", name)
		}
	}

	names, namingDiagnostics := decodeColumnNames(refs, "columns", true)
	if strings.Join(names, ",") != "id,email" || len(namingDiagnostics) != 0 {
		t.Fatalf("decodeColumnNames(columns) = %v, %#v", names, namingDiagnostics)
	}
	if _, diagnostics := decodeColumnNames(refs, "bad_columns", true); len(diagnostics) != 1 {
		t.Fatalf("decodeColumnNames(bad_columns) = %#v", diagnostics)
	}
	if _, diagnostics := decodeColumnNames(refs, "bad_list", true); len(diagnostics) != 1 {
		t.Fatalf("decodeColumnNames(bad_list) = %#v", diagnostics)
	}
	if _, diagnostics := decodeColumnNames(refs, "bad_item_kind", true); len(diagnostics) != 1 {
		t.Fatalf("decodeColumnNames(bad_item_kind) = %#v", diagnostics)
	}
	if names, diagnostics := decodeColumnNames(refs, "missing", false); len(names) != 0 || len(diagnostics) != 0 {
		t.Fatalf("decodeColumnNames(missing optional) = %v, %#v", names, diagnostics)
	}

	if name, diagnostics := decodeSingleColumn(refs, "column_good"); name != "id" || len(diagnostics) != 0 {
		t.Fatalf("decodeSingleColumn(good) = %q, %#v", name, diagnostics)
	}
	if name, diagnostics := decodeSingleColumn(refs, "column_paren"); name != "id" || len(diagnostics) != 0 {
		t.Fatalf("decodeSingleColumn(paren) = %q, %#v", name, diagnostics)
	}
	for _, name := range []string{"missing", "column_bad_kind", "column_multi"} {
		if _, diagnostics := decodeSingleColumn(refs, name); len(diagnostics) == 0 {
			t.Fatalf("decodeSingleColumn(%s) returned no diagnostics", name)
		}
	}

	schemaName, schemaDiagnostics := decodeSchemaReference(blocks["schema_good"])
	if schemaName != "public" || len(schemaDiagnostics) != 0 {
		t.Fatalf("decodeSchemaReference(good) = %q, %#v", schemaName, schemaDiagnostics)
	}
	for _, blockName := range []string{
		"schema_missing", "schema_bad_kind", "schema_too_many", "schema_bad_text", "schema_root",
	} {
		if _, diagnostics := decodeSchemaReference(blocks[blockName]); len(diagnostics) == 0 {
			t.Fatalf("decodeSchemaReference(%s) returned no diagnostics", blockName)
		}
	}

	if schemaName, tableName, diagnostics := decodeTableReference(
		refs, "table_simple", "public",
	); schemaName != "public" || tableName != "users" || len(diagnostics) != 0 {
		t.Fatalf("decodeTableReference(simple) = %q %q, %#v", schemaName, tableName, diagnostics)
	}
	if schemaName, tableName, diagnostics := decodeTableReference(
		refs, "table_qualified", "ignored",
	); schemaName != "public" || tableName != "users" || len(diagnostics) != 0 {
		t.Fatalf("decodeTableReference(qualified) = %q %q, %#v", schemaName, tableName, diagnostics)
	}
	for _, name := range []string{"missing", "table_bad_kind", "table_too_many", "bad_text", "root_only"} {
		if _, _, diagnostics := decodeTableReference(refs, name, "public"); len(diagnostics) == 0 {
			t.Fatalf("decodeTableReference(%s) returned no diagnostics", name)
		}
	}
	_ = cty.NilVal
}
