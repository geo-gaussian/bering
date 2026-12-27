package engine

import (
	"context"
	"errors"
	"testing"

	"github.com/geo-gaussian/bering/pkg/schema"
)

type fakeDecoder struct{ kind string }

func (d fakeDecoder) BlockKind() string { return d.kind }

type fakeInspector struct{}

func (fakeInspector) Inspect(context.Context, InspectRequest) (schema.Database, error) {
	return schema.Database{}, nil
}

type fakeChange struct{}

func (fakeChange) Summary() string   { return "change" }
func (fakeChange) Destructive() bool { return false }

type fakeOperation struct{}

func (fakeOperation) Summary() string { return "operation" }

type fakeDiffer struct{}

func (fakeDiffer) Diff(context.Context, schema.Database, schema.Database) ([]Change, error) {
	return []Change{fakeChange{}}, nil
}

type fakePlanner struct{}

func (fakePlanner) Plan(context.Context, []Change) ([]Operation, error) {
	return []Operation{fakeOperation{}}, nil
}

type fakeApplier struct{}

func (fakeApplier) Apply(context.Context, []Operation) (ApplyResult, error) {
	return ApplyResult{Applied: 1}, nil
}

func validDescriptor() EngineDescriptor {
	return EngineDescriptor{
		Name:          "postgres",
		Schemes:       []string{"postgres", "postgresql"},
		FileSuffixes:  []string{".pg.hcl"},
		Dialect:       "PostgreSQL",
		BlockDecoders: []BlockDecoder{fakeDecoder{kind: "schema"}, fakeDecoder{kind: "table"}},
		Capabilities: Capabilities{
			Transactional:        true,
			Asynchronous:         false,
			EventuallyConsistent: false,
			RetrySafe:            true,
			InspectComplete:      true,
			DestructiveChanges:   true,
		},
		Inspector: fakeInspector{},
		Differ:    fakeDiffer{},
		Planner:   fakePlanner{},
		Applier:   fakeApplier{},
	}
}

func TestRegistryRegisterAndLookup(t *testing.T) {
	registry := NewRegistry()
	descriptor := validDescriptor()
	if err := registry.Register(descriptor); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	descriptor.Schemes[0] = "mutated"
	descriptor.FileSuffixes[0] = ".mutated"
	descriptor.BlockDecoders[0] = fakeDecoder{kind: "mutated"}

	byName, ok := registry.Lookup("postgres")
	if !ok || byName.Name != "postgres" {
		t.Fatalf("Lookup(postgres) = %#v, %v", byName, ok)
	}
	if _, ok := registry.Lookup("missing"); ok {
		t.Fatal("Lookup(missing) succeeded")
	}
	byName.Schemes[0] = "changed"
	byName.BlockDecoders[0] = fakeDecoder{kind: "changed"}

	for _, scheme := range []string{"postgres", "POSTGRESQL"} {
		got, ok := registry.LookupScheme(scheme)
		if !ok || got.Name != "postgres" {
			t.Fatalf("LookupScheme(%q) = %#v, %v", scheme, got, ok)
		}
	}
	if _, ok := registry.LookupScheme("mysql"); ok {
		t.Fatal("LookupScheme(mysql) succeeded")
	}
	for _, suffix := range []string{".pg.hcl", ".PG.HCL"} {
		got, ok := registry.LookupSuffix(suffix)
		if !ok || got.Name != "postgres" {
			t.Fatalf("LookupSuffix(%q) = %#v, %v", suffix, got, ok)
		}
	}
	if _, ok := registry.LookupSuffix(".my.hcl"); ok {
		t.Fatal("LookupSuffix(.my.hcl) succeeded")
	}
	again, _ := registry.Lookup("postgres")
	if again.Schemes[0] != "postgres" || again.Schemes[1] != "postgresql" {
		t.Fatalf("Lookup() exposed mutable slice: %#v", again.Schemes)
	}
	if again.BlockDecoders[0].BlockKind() != "schema" {
		t.Fatalf("Lookup() exposed mutable decoder slice: %#v", again.BlockDecoders)
	}
}

func TestRegistryListAndZeroValue(t *testing.T) {
	var zero Registry
	if zero.List() != nil {
		t.Fatal("zero Registry.List() should return nil")
	}
	if _, ok := zero.Lookup("missing"); ok {
		t.Fatal("zero Registry.Lookup(missing) succeeded")
	}
	if _, ok := zero.LookupScheme("postgres"); ok {
		t.Fatal("zero Registry.LookupScheme() succeeded")
	}
	if _, ok := zero.LookupSuffix(".pg.hcl"); ok {
		t.Fatal("zero Registry.LookupSuffix() succeeded")
	}
	first := validDescriptor()
	if err := zero.Register(first); err != nil {
		t.Fatalf("zero Registry.Register() error = %v", err)
	}
	second := validDescriptor()
	second.Name = "alpha"
	second.Schemes = []string{"alpha"}
	second.FileSuffixes = []string{".alpha.hcl"}
	second.BlockDecoders = nil
	if err := zero.Register(second); err != nil {
		t.Fatalf("Register(alpha) error = %v", err)
	}
	list := zero.List()
	if len(list) != 2 || list[0].Name != "alpha" || list[1].Name != "postgres" {
		t.Fatalf("List() = %#v", list)
	}
	list[0].Schemes[0] = "mutated"
	alpha, _ := zero.Lookup("alpha")
	if alpha.Schemes[0] != "alpha" {
		t.Fatalf("List() exposed mutable descriptor: %#v", alpha.Schemes)
	}
}

func TestRegistryDuplicates(t *testing.T) {
	registry := NewRegistry()
	if err := registry.Register(validDescriptor()); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if err := registry.Register(validDescriptor()); !errors.Is(err, ErrDuplicateEngine) {
		t.Fatalf("duplicate engine error = %v, want ErrDuplicateEngine", err)
	}
	sameScheme := validDescriptor()
	sameScheme.Name = "other"
	sameScheme.Schemes = []string{"mysql", "postgres"}
	sameScheme.FileSuffixes = []string{".other.hcl"}
	if err := registry.Register(sameScheme); !errors.Is(err, ErrDuplicateScheme) {
		t.Fatalf("duplicate scheme error = %v, want ErrDuplicateScheme", err)
	}
	sameSuffix := validDescriptor()
	sameSuffix.Name = "other"
	sameSuffix.Schemes = []string{"mysql"}
	sameSuffix.FileSuffixes = []string{".other.hcl", ".pg.hcl"}
	if err := registry.Register(sameSuffix); !errors.Is(err, ErrDuplicateSuffix) {
		t.Fatalf("duplicate suffix error = %v, want ErrDuplicateSuffix", err)
	}
	if _, ok := registry.Lookup("other"); ok {
		t.Fatal("failed registration stored engine")
	}
}

func TestRegistryValidation(t *testing.T) {
	mutate := func(change func(*EngineDescriptor)) EngineDescriptor {
		descriptor := validDescriptor()
		change(&descriptor)
		return descriptor
	}
	cases := []struct {
		name       string
		descriptor EngineDescriptor
	}{
		{name: "empty name", descriptor: mutate(func(d *EngineDescriptor) { d.Name = "" })},
		{name: "uppercase name", descriptor: mutate(func(d *EngineDescriptor) { d.Name = "Postgres" })},
		{name: "digit name", descriptor: mutate(func(d *EngineDescriptor) { d.Name = "1postgres" })},
		{name: "bad name character", descriptor: mutate(func(d *EngineDescriptor) { d.Name = "post table" })},
		{name: "empty dialect", descriptor: mutate(func(d *EngineDescriptor) { d.Dialect = "" })},
		{name: "padded dialect", descriptor: mutate(func(d *EngineDescriptor) { d.Dialect = " PostgreSQL" })},
		{name: "control dialect", descriptor: mutate(func(d *EngineDescriptor) { d.Dialect = "PostgreSQL\x01" })},
		{name: "no schemes", descriptor: mutate(func(d *EngineDescriptor) { d.Schemes = nil })},
		{name: "empty scheme", descriptor: mutate(func(d *EngineDescriptor) { d.Schemes = []string{""} })},
		{name: "uppercase scheme", descriptor: mutate(func(d *EngineDescriptor) { d.Schemes = []string{"Postgres"} })},
		{name: "digit scheme", descriptor: mutate(func(d *EngineDescriptor) { d.Schemes = []string{"1db"} })},
		{name: "bad scheme character", descriptor: mutate(func(d *EngineDescriptor) { d.Schemes = []string{"db_name"} })},
		{name: "duplicate scheme", descriptor: mutate(func(d *EngineDescriptor) {
			d.Schemes = []string{"postgres", "postgres"}
		})},
		{name: "no suffixes", descriptor: mutate(func(d *EngineDescriptor) { d.FileSuffixes = nil })},
		{name: "suffix without dot", descriptor: mutate(func(d *EngineDescriptor) { d.FileSuffixes = []string{"pg.hcl"} })},
		{name: "empty suffix", descriptor: mutate(func(d *EngineDescriptor) { d.FileSuffixes = []string{"."} })},
		{name: "uppercase suffix", descriptor: mutate(func(d *EngineDescriptor) { d.FileSuffixes = []string{".PG.hcl"} })},
		{name: "space suffix", descriptor: mutate(func(d *EngineDescriptor) { d.FileSuffixes = []string{".pg hcl"} })},
		{name: "control suffix", descriptor: mutate(func(d *EngineDescriptor) { d.FileSuffixes = []string{".pg\nhcl"} })},
		{name: "duplicate suffix", descriptor: mutate(func(d *EngineDescriptor) {
			d.FileSuffixes = []string{".pg.hcl", ".pg.hcl"}
		})},
		{name: "nil decoder", descriptor: mutate(func(d *EngineDescriptor) { d.BlockDecoders = []BlockDecoder{nil} })},
		{name: "empty block kind", descriptor: mutate(func(d *EngineDescriptor) {
			d.BlockDecoders = []BlockDecoder{fakeDecoder{kind: ""}}
		})},
		{name: "uppercase block kind", descriptor: mutate(func(d *EngineDescriptor) {
			d.BlockDecoders = []BlockDecoder{fakeDecoder{kind: "Table"}}
		})},
		{name: "digit block kind", descriptor: mutate(func(d *EngineDescriptor) {
			d.BlockDecoders = []BlockDecoder{fakeDecoder{kind: "1table"}}
		})},
		{name: "bad block kind", descriptor: mutate(func(d *EngineDescriptor) {
			d.BlockDecoders = []BlockDecoder{fakeDecoder{kind: "bad-kind"}}
		})},
		{name: "duplicate block kind", descriptor: mutate(func(d *EngineDescriptor) {
			d.BlockDecoders = []BlockDecoder{fakeDecoder{kind: "table"}, fakeDecoder{kind: "table"}}
		})},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			registry := NewRegistry()
			if err := registry.Register(testCase.descriptor); !errors.Is(err, ErrInvalidEngine) {
				t.Fatalf("Register() error = %v, want ErrInvalidEngine", err)
			}
		})
	}
	valid := validDescriptor()
	valid.Schemes = []string{"postgres", "postgresql+unix", "db-1.0"}
	valid.FileSuffixes = []string{".pg.hcl", ".v2.pg.hcl"}
	if err := NewRegistry().Register(valid); err != nil {
		t.Fatalf("Register(valid extended schemes) error = %v", err)
	}
}

func TestRegistryConcurrentAccess(t *testing.T) {
	registry := NewRegistry()
	if err := registry.Register(validDescriptor()); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 10; i++ {
			_, _ = registry.Lookup("postgres")
			_, _ = registry.LookupScheme("postgres")
			_, _ = registry.LookupSuffix(".pg.hcl")
			_ = registry.List()
		}
	}()
	for i := 0; i < 10; i++ {
		if _, ok := registry.Lookup("postgres"); !ok {
			t.Fatal("Lookup failed during concurrent access")
		}
	}
	<-done
}

var (
	_ Inspector    = fakeInspector{}
	_ Differ       = fakeDiffer{}
	_ Planner      = fakePlanner{}
	_ Applier      = fakeApplier{}
	_ BlockDecoder = fakeDecoder{}
)
