package postgres

import (
	"os"
	"strings"
	"testing"

	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

type foreignObject struct{ address schema.Address }

func (o foreignObject) Address() schema.Address { return o.address }

func TestValidateObjectsBranches(t *testing.T) {
	address, _ := schema.NewAddress("schema", "public")
	decoded := newObject(address, relational.Schema{Name: "public"}, hcl.Range{})
	if decoded.Address().String() != "schema.public" {
		t.Fatalf("Object.Address() = %q", decoded.Address().String())
	}
	objectRange := hcl.Range{Filename: "manual.hcl", Start: hcl.Pos{Line: 1, Column: 1}, End: hcl.Pos{Line: 1, Column: 2}}
	diagnostics := ValidateObjects([]schema.Object{
		foreignObject{address: address},
		Object{Addr: address, Value: relational.Schema{Name: "public"}, Range: objectRange},
		Object{Addr: address, Value: relational.Schema{Name: "public"}, Range: objectRange},
		Object{Addr: address, Value: "unsupported", Range: objectRange},
		Object{Addr: address, Range: objectRange, Value: relational.Schema{
			Name: "broken", Tables: []relational.Table{{Schema: "broken", Name: "empty"}},
		}},
		Object{Addr: address, Range: objectRange, Value: relational.Table{
			Schema: "public", Name: "users",
			Columns: []relational.Column{{Name: "id", Type: relational.TypeRef{Name: "bigint"}}},
		}},
		Object{Addr: address, Value: relational.Sequence{Schema: "public", Name: "seq"}, Range: objectRange},
		Object{Addr: address, Value: relational.Extension{Schema: "public", Name: "ext"}, Range: objectRange},
		Object{Addr: address, Range: objectRange, Value: relational.EnumType{
			Schema: "public", Name: "status", Values: []string{"a"},
		}},
		Object{Addr: address, Range: objectRange, Value: relational.Table{
			Schema: "missing", Name: "t",
			Columns: []relational.Column{{Name: "id", Type: relational.TypeRef{Name: "bigint"}}},
		}},
		Object{Addr: address, Value: relational.Sequence{Schema: "missing", Name: "s"}, Range: objectRange},
		Object{Addr: address, Value: relational.Extension{Schema: "missing", Name: "e"}, Range: objectRange},
		Object{Addr: address, Range: objectRange, Value: relational.EnumType{
			Schema: "missing", Name: "e", Values: []string{"a"},
		}},
	})
	if len(diagnostics) != 8 {
		t.Fatalf("ValidateObjects() = %#v, want 8 diagnostics", diagnostics)
	}
	for _, message := range []string{
		"unsupported decoded object",
		`duplicate schema "public"`,
		"unsupported decoded value string",
		`schema "broken" is invalid`,
	} {
		if !hasMessage(diagnostics, message) {
			t.Fatalf("missing diagnostic %q in %#v", message, diagnostics)
		}
	}
	if ValidateDirectory(nil) != nil {
		t.Fatal("ValidateDirectory(nil) != nil")
	}
	directory := &schema.SchemaDirectory{Objects: []schema.Object{
		Object{Addr: address, Value: relational.Schema{Name: "public"}, Range: objectRange},
	}}
	if result := ValidateDirectory(directory); len(result) != 0 {
		t.Fatalf("ValidateDirectory() = %#v", result)
	}
	if result := (Validator{}).ValidateDirectory(directory); len(result) != 0 {
		t.Fatalf("Validator.ValidateDirectory() = %#v", result)
	}
}

func TestCheckAttributesSkipsForEach(t *testing.T) {
	source, err := os.ReadFile("testdata/helpers.hcl")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	parsed, diagnostics := beringhcl.ParseFile("testdata/helpers.hcl", source)
	if len(diagnostics) != 0 {
		t.Fatalf("ParseFile() diagnostics = %#v", diagnostics)
	}
	var checkBlock *hclsyntax.Block
	for _, block := range parsed.Body.Blocks {
		if block.Type == "check_attrs" {
			checkBlock = block
		}
	}
	if checkBlock == nil {
		t.Fatal("check_attrs block not found")
	}
	if diagnostics := checkAttributes(checkBlock, "allowed"); len(diagnostics) != 1 {
		t.Fatalf("checkAttributes() = %#v", diagnostics)
	}
}

func hasMessage(diagnostics []schema.Diagnostic, substr string) bool {
	for _, diagnostic := range diagnostics {
		if strings.Contains(diagnostic.Message, substr) {
			return true
		}
	}
	return false
}
