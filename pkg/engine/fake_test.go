package engine

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/geo-gaussian/bering/pkg/schema"
)

type conformanceDecoder struct{}

func (conformanceDecoder) BlockKind() string { return "widget" }

type conformanceInspector struct{ request InspectRequest }

func (i *conformanceInspector) Inspect(
	_ context.Context, request InspectRequest,
) (schema.Database, error) {
	i.request = request
	return schema.Database{Schemas: []schema.Object{}}, nil
}

type conformanceChange struct{}

func (conformanceChange) Summary() string   { return "change" }
func (conformanceChange) Destructive() bool { return true }

type conformanceOperation struct{}

func (conformanceOperation) Summary() string { return "operation" }

type conformanceDiffer struct{ calls int }

func (d *conformanceDiffer) Diff(
	_ context.Context, _, _ schema.Database,
) ([]Change, error) {
	d.calls++
	return []Change{conformanceChange{}}, nil
}

type conformancePlanner struct{ calls int }

func (p *conformancePlanner) Plan(_ context.Context, _ []Change) ([]Operation, error) {
	p.calls++
	return []Operation{conformanceOperation{}}, nil
}

type conformanceApplier struct{ calls int }

func (a *conformanceApplier) Apply(_ context.Context, _ []Operation) (ApplyResult, error) {
	a.calls++
	return ApplyResult{Applied: 1, Skipped: 2}, nil
}

type conformanceValidator struct{ directory *schema.SchemaDirectory }

func (v *conformanceValidator) ValidateDirectory(
	directory *schema.SchemaDirectory,
) []schema.Diagnostic {
	v.directory = directory
	return []schema.Diagnostic{{Severity: schema.SeverityWarning, Message: "check"}}
}

type conformanceRenderer struct{ calls int }

func (r *conformanceRenderer) RenderDatabase(schema.Database) ([]byte, error) {
	r.calls++
	return []byte("widget \"demo\" {}\n"), nil
}

func conformanceDescriptor() EngineDescriptor {
	return EngineDescriptor{
		Name:          "fake",
		Schemes:       []string{"fake", "fake+secure"},
		FileSuffixes:  []string{".fake", ".fake.hcl"},
		Dialect:       "Fake",
		BlockDecoders: []BlockDecoder{conformanceDecoder{}},
		Capabilities: Capabilities{
			Transactional: true, Asynchronous: true, EventuallyConsistent: true,
			RetrySafe: true, InspectComplete: true, DestructiveChanges: true,
		},
		Inspector: &conformanceInspector{},
		Differ:    &conformanceDiffer{},
		Planner:   &conformancePlanner{},
		Applier:   &conformanceApplier{},
		Validator: &conformanceValidator{},
		Renderer:  &conformanceRenderer{},
	}
}

func TestFakeEngineConformanceAndDispatch(t *testing.T) {
	registry := NewRegistry()
	descriptor := conformanceDescriptor()
	if err := registry.Register(descriptor); err != nil {
		t.Fatalf("Register(fake) error = %v", err)
	}
	inspector := descriptor.Inspector.(*conformanceInspector)
	differ := descriptor.Differ.(*conformanceDiffer)
	planner := descriptor.Planner.(*conformancePlanner)
	applier := descriptor.Applier.(*conformanceApplier)
	validator := descriptor.Validator.(*conformanceValidator)
	renderer := descriptor.Renderer.(*conformanceRenderer)
	byName, ok := registry.Lookup("fake")
	if !ok || byName.Name != "fake" || len(byName.BlockDecoders) != 1 {
		t.Fatalf("Lookup(fake) = %#v, %v", byName, ok)
	}
	if byScheme, ok := registry.LookupScheme("FAKE+SECURE"); !ok || byScheme.Name != "fake" {
		t.Fatalf("LookupScheme() = %#v, %v", byScheme, ok)
	}
	if bySuffix, ok := registry.LookupSuffix(".FAKE.HCL"); !ok || bySuffix.Name != "fake" {
		t.Fatalf("LookupSuffix() = %#v, %v", bySuffix, ok)
	}
	if byName.Capabilities != descriptor.Capabilities {
		t.Fatalf("Capabilities = %#v, want %#v", byName.Capabilities, descriptor.Capabilities)
	}

	ctx := context.Background()
	database, err := byName.Inspect(ctx, InspectRequest{URL: "fake://target/app"})
	if err != nil || inspector.request.URL != "fake://target/app" {
		t.Fatalf("Inspect() request = %#v, error = %v", inspector.request, err)
	}
	changes, err := byName.Diff(ctx, database, schema.Database{})
	if err != nil || len(changes) != 1 || changes[0].Summary() != "change" ||
		!changes[0].Destructive() || differ.calls != 1 {
		t.Fatalf("Diff() = %#v, %v; calls = %d", changes, err, differ.calls)
	}
	operations, err := byName.Plan(ctx, changes)
	if err != nil || len(operations) != 1 || operations[0].Summary() != "operation" ||
		planner.calls != 1 {
		t.Fatalf("Plan() = %#v, %v; calls = %d", operations, err, planner.calls)
	}
	result, err := byName.Apply(ctx, operations)
	if err != nil || result != (ApplyResult{Applied: 1, Skipped: 2}) || applier.calls != 1 {
		t.Fatalf("Apply() = %#v, %v; calls = %d", result, err, applier.calls)
	}
	directory := &schema.SchemaDirectory{Files: []string{"schema.fake"}}
	diagnostics := byName.ValidateDirectory(directory)
	if len(diagnostics) != 1 || validator.directory != directory {
		t.Fatalf("ValidateDirectory() = %#v; directory = %v", diagnostics, validator.directory)
	}
	content, err := byName.RenderDatabase(database)
	if err != nil || !bytes.Equal(content, []byte("widget \"demo\" {}\n")) || renderer.calls != 1 {
		t.Fatalf("RenderDatabase() = %q, %v; calls = %d", content, err, renderer.calls)
	}
}

func TestFakeEngineConflictsAndUnknownOperations(t *testing.T) {
	registry := NewRegistry()
	descriptor := conformanceDescriptor()
	if err := registry.Register(descriptor); err != nil {
		t.Fatalf("Register(fake) error = %v", err)
	}
	if err := registry.Register(descriptor); !errors.Is(err, ErrDuplicateEngine) {
		t.Fatalf("duplicate engine error = %v, want ErrDuplicateEngine", err)
	}
	duplicateScheme := conformanceDescriptor()
	duplicateScheme.Name = "other"
	duplicateScheme.FileSuffixes = []string{".other"}
	if err := registry.Register(duplicateScheme); !errors.Is(err, ErrDuplicateScheme) {
		t.Fatalf("duplicate scheme error = %v, want ErrDuplicateScheme", err)
	}
	duplicateSuffix := conformanceDescriptor()
	duplicateSuffix.Name = "second"
	duplicateSuffix.Schemes = []string{"second"}
	if err := registry.Register(duplicateSuffix); !errors.Is(err, ErrDuplicateSuffix) {
		t.Fatalf("duplicate suffix error = %v, want ErrDuplicateSuffix", err)
	}
	if _, ok := registry.Lookup("other"); ok {
		t.Fatal("failed registration stored duplicate scheme engine")
	}
	if _, ok := registry.LookupSuffix(".missing"); ok {
		t.Fatal("LookupSuffix(.missing) succeeded")
	}

	minimal := EngineDescriptor{
		Name: "minimal", Schemes: []string{"minimal"}, FileSuffixes: []string{".minimal"}, Dialect: "Minimal",
	}
	if err := NewRegistry().Register(minimal); err != nil {
		t.Fatalf("Register(minimal) error = %v", err)
	}
	ctx := context.Background()
	database := schema.Database{}
	cases := []struct {
		operation string
		run       func() error
	}{
		{operation: "inspection", run: func() error { _, err := minimal.Inspect(ctx, InspectRequest{}); return err }},
		{operation: "diff", run: func() error { _, err := minimal.Diff(ctx, database, database); return err }},
		{operation: "plan", run: func() error { _, err := minimal.Plan(ctx, nil); return err }},
		{operation: "apply", run: func() error { _, err := minimal.Apply(ctx, nil); return err }},
		{operation: "database rendering", run: func() error { _, err := minimal.RenderDatabase(database); return err }},
	}
	for _, testCase := range cases {
		err := testCase.run()
		if !errors.Is(err, ErrUnsupportedOperation) ||
			!strings.Contains(err.Error(), `engine "minimal"`) ||
			!strings.Contains(err.Error(), "does not support "+testCase.operation) {
			t.Fatalf("%s error = %v, want actionable ErrUnsupportedOperation", testCase.operation, err)
		}
	}
	if diagnostics := minimal.ValidateDirectory(nil); diagnostics != nil {
		t.Fatalf("ValidateDirectory() = %#v, want nil", diagnostics)
	}
}
