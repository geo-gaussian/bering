package postgres

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/geo-gaussian/bering/pkg/engine"
	"github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/geo-gaussian/bering/pkg/relational"
)

func decodeFixtures(t *testing.T, names ...string) *hcl.DecodeResult {
	t.Helper()
	files := make([]hcl.ParsedFile, 0, len(names))
	for _, name := range names {
		path := filepath.Join("testdata", name)
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read fixture: %v", err)
		}
		parsed, diagnostics := hcl.ParseFile(path, source)
		if len(diagnostics) != 0 {
			t.Fatalf("ParseFile(%s) diagnostics = %#v", name, diagnostics)
		}
		files = append(files, parsed)
	}
	evaluated := hcl.Evaluate(files, nil)
	if len(evaluated.Diagnostics) != 0 {
		t.Fatalf("Evaluate() diagnostics = %#v", evaluated.Diagnostics)
	}
	registry := hcl.NewBlockRegistry()
	descriptor := engine.EngineDescriptor{Name: "postgres", BlockDecoders: BlockDecoders()}
	if err := registry.RegisterEngine(descriptor); err != nil {
		t.Fatalf("RegisterEngine() error = %v", err)
	}
	return registry.DecodeFiles(files, evaluated)
}

func TestBlockDecodersRegistered(t *testing.T) {
	decoders := BlockDecoders()
	if len(decoders) != 5 {
		t.Fatalf("BlockDecoders() = %d, want 5", len(decoders))
	}
	registry := hcl.NewBlockRegistry()
	if err := registry.RegisterEngine(engine.EngineDescriptor{Name: "postgres", BlockDecoders: decoders}); err != nil {
		t.Fatalf("RegisterEngine() error = %v", err)
	}
	if got := strings.Join(registry.RegisteredKinds(), ","); got != "enum,extension,schema,sequence,table" {
		t.Fatalf("RegisteredKinds() = %q", got)
	}
	for _, decoder := range decoders {
		if decoder.BlockKind() == "" {
			t.Fatal("empty block kind")
		}
	}
}

func TestDecodeValidFixture(t *testing.T) {
	result := decodeFixtures(t, "valid.hcl")
	if len(result.Diagnostics) != 0 {
		t.Fatalf("DecodeFiles() diagnostics = %#v", result.Diagnostics)
	}
	if len(result.Directory.Objects) != 8 {
		t.Fatalf("decoded objects = %d, want 8", len(result.Directory.Objects))
	}
	if diagnostics := ValidateObjects(result.Directory.Objects); len(diagnostics) != 0 {
		t.Fatalf("ValidateObjects() diagnostics = %#v", diagnostics)
	}
	found := map[string]any{}
	for _, raw := range result.Directory.Objects {
		object := raw.(Object)
		found[object.Addr.String()] = object.Value
	}
	if _, ok := found["schema.public"].(relational.Schema); !ok {
		t.Fatalf("schema.public missing or wrong type: %#v", found["schema.public"])
	}
	if _, ok := found["schema.app"].(relational.Schema); !ok {
		t.Fatal("schema.app missing")
	}
	status, ok := found["enum.public.work_status"].(relational.EnumType)
	if !ok || strings.Join(status.Values, ",") != "pending,in_progress,done" {
		t.Fatalf("enum = %#v", status)
	}
	extension, ok := found["extension.public.postgis"].(relational.Extension)
	if !ok || extension.Version != "3.5.0" {
		t.Fatalf("extension = %#v", extension)
	}
	sequence, ok := found["sequence.public.users_id_seq"].(relational.Sequence)
	if !ok || sequence.OwnedBy == nil || sequence.OwnedBy.Table != "users" || sequence.OwnedBy.Column != "id" {
		t.Fatalf("sequence = %#v", sequence)
	}
	users, ok := found["table.public.users"].(relational.Table)
	if !ok || len(users.Columns) != 6 || len(users.Indexes) != 1 {
		t.Fatalf("table users = %#v", users)
	}
}
