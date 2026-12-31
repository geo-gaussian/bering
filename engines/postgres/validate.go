package postgres

import (
	"sort"

	"github.com/geo-gaussian/bering/pkg/engine"
	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
)

// ValidateObjects groups decoded objects by schema and runs the relational
// semantic validation across them.
func ValidateObjects(objects []schema.Object) []schema.Diagnostic {
	schemas := make(map[string]*relational.Schema)
	schemaRanges := make(map[string]hcl.Range)
	var names []string
	var diagnostics []schema.Diagnostic
	for _, raw := range objects {
		object, ok := raw.(Object)
		if !ok {
			diagnostics = append(diagnostics, diagnosticError(hcl.Range{}, "unsupported decoded object"))
			continue
		}
		switch value := object.Value.(type) {
		case relational.Schema:
			if _, exists := schemas[value.Name]; exists {
				diagnostics = append(diagnostics, diagnosticError(object.Range, "duplicate schema %q", value.Name))
				continue
			}
			copyValue := value
			schemas[value.Name] = &copyValue
			schemaRanges[value.Name] = object.Range
			names = append(names, value.Name)
		case relational.Table:
			target, ok := schemas[value.Schema]
			if !ok {
				diagnostics = append(diagnostics, diagnosticError(
					object.Range, "table %q references unknown schema %q", value.Name, value.Schema,
				))
				continue
			}
			target.Tables = append(target.Tables, value)
		case relational.Sequence:
			target, ok := schemas[value.Schema]
			if !ok {
				diagnostics = append(diagnostics, diagnosticError(
					object.Range, "sequence %q references unknown schema %q", value.Name, value.Schema,
				))
				continue
			}
			target.Sequences = append(target.Sequences, value)
		case relational.Extension:
			target, ok := schemas[value.Schema]
			if !ok {
				diagnostics = append(diagnostics, diagnosticError(
					object.Range, "extension %q references unknown schema %q", value.Name, value.Schema,
				))
				continue
			}
			target.Extensions = append(target.Extensions, value)
		case relational.EnumType:
			target, ok := schemas[value.Schema]
			if !ok {
				diagnostics = append(diagnostics, diagnosticError(
					object.Range, "enum %q references unknown schema %q", value.Name, value.Schema,
				))
				continue
			}
			target.EnumTypes = append(target.EnumTypes, value)
		default:
			diagnostics = append(diagnostics, diagnosticError(object.Range, "unsupported decoded value %T", object.Value))
		}
	}
	sort.Strings(names)
	for _, name := range names {
		if err := schemas[name].Validate(); err != nil {
			diagnostics = append(diagnostics, diagnosticError(schemaRanges[name], "schema %q is invalid: %v", name, err))
		}
	}
	schema.SortDiagnostics(diagnostics)
	return diagnostics
}

// ValidateDirectory validates all decoded objects in a schema directory.
func ValidateDirectory(directory *schema.SchemaDirectory) []schema.Diagnostic {
	if directory == nil {
		return nil
	}
	return ValidateObjects(directory.Objects)
}

// Validator implements the engine validation hook for PostgreSQL objects.
type Validator struct{}

var _ engine.SchemaValidator = Validator{}

// ValidateDirectory validates decoded PostgreSQL schema objects.
func (Validator) ValidateDirectory(directory *schema.SchemaDirectory) []schema.Diagnostic {
	return ValidateDirectory(directory)
}
