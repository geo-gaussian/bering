package hcl

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/geo-gaussian/bering/pkg/engine"
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

type fakeBlockDecoder struct {
	kind   string
	decode func(BlockContext, *hclsyntax.Block) ([]schema.Object, []schema.Diagnostic)
}

func (d fakeBlockDecoder) BlockKind() string { return d.kind }

func (d fakeBlockDecoder) DecodeBlock(
	context BlockContext, block *hclsyntax.Block,
) ([]schema.Object, []schema.Diagnostic) {
	if d.decode != nil {
		return d.decode(context, block)
	}
	address, _ := schema.NewAddress(block.Type, block.Labels...)
	return []schema.Object{refObject{address: address, label: block.Labels[0]}}, nil
}

type kindOnlyDecoder struct{ kind string }

func (d kindOnlyDecoder) BlockKind() string { return d.kind }

func parseBlockFixture(t *testing.T, names ...string) []ParsedFile {
	t.Helper()
	files := make([]ParsedFile, 0, len(names))
	for _, name := range names {
		path := filepath.Join("testdata", "blocks", name)
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read fixture: %v", err)
		}
		parsed, diagnostics := ParseFile(path, source)
		if len(diagnostics) != 0 {
			t.Fatalf("ParseFile(%s) diagnostics = %#v", name, diagnostics)
		}
		files = append(files, parsed)
	}
	return files
}

func TestBlockRegistryRegisterAndList(t *testing.T) {
	var zero BlockRegistry
	if zero.RegisteredKinds() != nil {
		t.Fatal("empty RegisteredKinds() should be nil")
	}
	if err := zero.Register(nil); !errors.Is(err, ErrInvalidBlock) {
		t.Fatalf("Register(nil) error = %v, want ErrInvalidBlock", err)
	}
	for _, kind := range []string{"", "Table", "1table", "bad-kind", "variable", "locals"} {
		if err := zero.Register(fakeBlockDecoder{kind: kind}); !errors.Is(err, ErrInvalidBlock) {
			t.Fatalf("Register(%q) error = %v, want ErrInvalidBlock", kind, err)
		}
	}
	if err := zero.Register(fakeBlockDecoder{kind: "table"}); err != nil {
		t.Fatalf("Register(table) error = %v", err)
	}
	if err := zero.Register(fakeBlockDecoder{kind: "schema"}); err != nil {
		t.Fatalf("Register(schema) error = %v", err)
	}
	if err := zero.Register(fakeBlockDecoder{kind: "table"}); !errors.Is(err, ErrDuplicateBlock) {
		t.Fatalf("Register(duplicate) error = %v, want ErrDuplicateBlock", err)
	}
	kinds := zero.RegisteredKinds()
	if strings.Join(kinds, ",") != "schema,table" {
		t.Fatalf("RegisteredKinds() = %v", kinds)
	}
	registry := NewBlockRegistry()
	descriptor := engine.EngineDescriptor{
		Name:          "postgres",
		BlockDecoders: []engine.BlockDecoder{fakeBlockDecoder{kind: "schema"}, fakeBlockDecoder{kind: "table"}},
	}
	if err := registry.RegisterEngine(descriptor); err != nil {
		t.Fatalf("RegisterEngine() error = %v", err)
	}
	if len(registry.RegisteredKinds()) != 2 {
		t.Fatalf("RegisterEngine() kinds = %v", registry.RegisteredKinds())
	}
	badDescriptor := engine.EngineDescriptor{
		Name:          "bad",
		BlockDecoders: []engine.BlockDecoder{kindOnlyDecoder{kind: "schema"}},
	}
	if err := NewBlockRegistry().RegisterEngine(badDescriptor); !errors.Is(err, ErrInvalidBlock) {
		t.Fatalf("RegisterEngine(kindOnly) error = %v, want ErrInvalidBlock", err)
	}
	duplicateDescriptor := engine.EngineDescriptor{
		Name:          "duplicate",
		BlockDecoders: []engine.BlockDecoder{fakeBlockDecoder{kind: "table"}, fakeBlockDecoder{kind: "table"}},
	}
	if err := NewBlockRegistry().RegisterEngine(duplicateDescriptor); !errors.Is(err, ErrDuplicateBlock) {
		t.Fatalf("RegisterEngine(duplicate) error = %v, want ErrDuplicateBlock", err)
	}
}

func TestDecodeFilesAndCrossFileResolution(t *testing.T) {
	files := parseBlockFixture(t, "schema.hcl", "tables.hcl")
	evaluated := Evaluate(files, nil)
	if len(evaluated.Diagnostics) != 0 {
		t.Fatalf("Evaluate() diagnostics = %#v", evaluated.Diagnostics)
	}
	registry := NewBlockRegistry()
	if err := registry.RegisterEngine(engine.EngineDescriptor{
		Name:          "postgres",
		BlockDecoders: []engine.BlockDecoder{fakeBlockDecoder{kind: "schema"}, fakeBlockDecoder{kind: "table"}},
	}); err != nil {
		t.Fatalf("RegisterEngine() error = %v", err)
	}
	result := registry.DecodeFiles(files, evaluated)
	if len(result.Diagnostics) != 0 {
		t.Fatalf("DecodeFiles() diagnostics = %#v", result.Diagnostics)
	}
	if len(result.Directory.Files) != 2 || len(result.Directory.Objects) != 4 {
		t.Fatalf("Directory = %#v", result.Directory)
	}
	if len(result.Directory.Variables) != 1 || len(result.Directory.Locals) != 1 {
		t.Fatalf("Directory variables/locals = %#v / %#v", result.Directory.Variables, result.Directory.Locals)
	}
	resolved, err := result.Resolver.ResolveTraversal(testTraversal(t, "table.users"), "table")
	if err != nil || resolved.Address().String() != "table.users" {
		t.Fatalf("cross-file resolve = %#v, %v", resolved, err)
	}
	if _, err := result.Resolver.ResolveTraversal(
		testTraversal(t, "table.missing"), "table",
	); !errors.Is(err, ErrUnknownReference) {
		t.Fatalf("unknown resolve error = %v, want ErrUnknownReference", err)
	}
	if _, err := result.Resolver.ResolveTraversal(
		testTraversal(t, "schema.public"), "table",
	); !errors.Is(err, ErrReferenceKind) {
		t.Fatalf("wrong-kind resolve error = %v, want ErrReferenceKind", err)
	}
	if len(result.Resolver.Objects()) != 4 {
		t.Fatalf("Resolver.Objects() = %#v", result.Resolver.Objects())
	}
}

func TestDecodeFilesUnknownAndDuplicates(t *testing.T) {
	registry := NewBlockRegistry()
	if err := registry.Register(fakeBlockDecoder{kind: "schema"}); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	unknown := parseBlockFixture(t, "unknown.hcl")
	result := registry.DecodeFiles(unknown, nil)
	if len(result.Diagnostics) != 1 || !strings.Contains(result.Diagnostics[0].Message, `unknown block type "mystery"`) {
		t.Fatalf("unknown block diagnostics = %#v", result.Diagnostics)
	}
	if len(result.Directory.Variables) != 0 || len(result.Directory.Locals) != 0 {
		t.Fatalf("nil evaluated maps = %#v / %#v", result.Directory.Variables, result.Directory.Locals)
	}
	schemaFiles := parseBlockFixture(t, "schema.hcl")
	evaluated := Evaluate(schemaFiles, nil)
	evaluated.Diagnostics = append(evaluated.Diagnostics, schema.Diagnostic{
		Severity: schema.SeverityWarning, File: "x.hcl", Message: "kept",
	})
	duplicating := fakeBlockDecoder{
		kind: "schema",
		decode: func(BlockContext, *hclsyntax.Block) ([]schema.Object, []schema.Diagnostic) {
			address, _ := schema.NewAddress("schema", "fixed")
			return []schema.Object{
				refObject{address: address, label: "fixed"},
				nil,
				refObject{address: address, label: "fixed"},
			}, nil
		},
	}
	dupRegistry := NewBlockRegistry()
	if err := dupRegistry.Register(duplicating); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	dupResult := dupRegistry.DecodeFiles(schemaFiles, evaluated)
	if len(dupResult.Directory.Objects) != 1 {
		t.Fatalf("duplicate objects stored = %d, want 1", len(dupResult.Directory.Objects))
	}
	if !hasDiagnosticText(dupResult.Diagnostics, "duplicate schema object") ||
		!hasDiagnosticText(dupResult.Diagnostics, "invalid schema object") ||
		!hasDiagnosticText(dupResult.Diagnostics, "kept") {
		t.Fatalf("duplicate diagnostics = %#v", dupResult.Diagnostics)
	}
}

func hasDiagnosticText(diagnostics []schema.Diagnostic, text string) bool {
	for _, diagnostic := range diagnostics {
		if strings.Contains(diagnostic.Message, text) {
			return true
		}
	}
	return false
}

func TestDecodeBlocksNestedForEach(t *testing.T) {
	registry := NewBlockRegistry()
	parentDecoder := fakeBlockDecoder{
		kind: "parent",
		decode: func(context BlockContext, block *hclsyntax.Block) ([]schema.Object, []schema.Diagnostic) {
			if context.Registry == nil {
				t.Fatal("BlockContext.Registry is nil")
			}
			value, diagnostics := block.Body.Attributes["name"].Expr.Value(context.EvalContext)
			if diagnostics.HasErrors() {
				t.Fatalf("name evaluation error = %v", diagnostics)
			}
			address, _ := schema.NewAddress("parent", value.AsString())
			object := refObject{address: address, label: value.AsString()}
			children, childDiagnostics := context.Registry.DecodeBlocks(context, block.Body.Blocks)
			return append([]schema.Object{object}, children...), childDiagnostics
		},
	}
	childDecoder := fakeBlockDecoder{
		kind: "child",
		decode: func(context BlockContext, block *hclsyntax.Block) ([]schema.Object, []schema.Diagnostic) {
			value, diagnostics := block.Body.Attributes["name"].Expr.Value(context.EvalContext)
			if diagnostics.HasErrors() {
				t.Fatalf("child name evaluation error = %v", diagnostics)
			}
			address, _ := schema.NewAddress("child", value.AsString())
			return []schema.Object{refObject{address: address, label: value.AsString()}}, nil
		},
	}
	for _, decoder := range []fakeBlockDecoder{parentDecoder, childDecoder} {
		if err := registry.Register(decoder); err != nil {
			t.Fatalf("Register() error = %v", err)
		}
	}
	files := parseBlockFixture(t, "nested.hcl")
	result := registry.DecodeFiles(files, Evaluate(files, nil))
	if len(result.Diagnostics) != 0 {
		t.Fatalf("DecodeFiles() diagnostics = %#v", result.Diagnostics)
	}
	if len(result.Directory.Objects) != 4 {
		t.Fatalf("objects = %#v", result.Directory.Objects)
	}
	for _, address := range []string{"parent.a", "parent.b", "child.a", "child.b"} {
		if _, err := result.Resolver.Resolve(address, ""); err != nil {
			t.Fatalf("Resolve(%s) error = %v", address, err)
		}
	}
}

func TestDecodeBlockUnknownAndContext(t *testing.T) {
	registry := NewBlockRegistry()
	files := parseBlockFixture(t, "unknown.hcl")
	objects, diagnostics := registry.DecodeBlock(BlockContext{File: "unknown.hcl"}, files[0].Body.Blocks[0])
	if objects != nil || len(diagnostics) != 1 ||
		!strings.Contains(diagnostics[0].Message, `unknown block type "mystery"`) {
		t.Fatalf("DecodeBlock() = %#v, %#v", objects, diagnostics)
	}
	baseCtx := NewEvalContext(map[string]cty.Value{"x": cty.StringVal("y")}, nil)
	if got := ContextWithEach(baseCtx, cty.StringVal("k"), cty.StringVal("v")); got == nil {
		t.Fatal("ContextWithEach() returned nil")
	}
}

var _ = schema.SeverityError
