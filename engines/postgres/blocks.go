package postgres

import (
	"github.com/geo-gaussian/bering/pkg/engine"
	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

type blockDecoder struct {
	kind   string
	decode func(beringhcl.BlockContext, *hclsyntax.Block) ([]schema.Object, []schema.Diagnostic)
}

func (d blockDecoder) BlockKind() string {
	return d.kind
}

func (d blockDecoder) DecodeBlock(
	context beringhcl.BlockContext, block *hclsyntax.Block,
) ([]schema.Object, []schema.Diagnostic) {
	return d.decode(context, block)
}

// BlockDecoders returns the top-level PostgreSQL dialect block decoders.
func BlockDecoders() []engine.BlockDecoder {
	return []engine.BlockDecoder{
		blockDecoder{kind: "schema", decode: decodeSchema},
		blockDecoder{kind: "enum", decode: decodeEnum},
		blockDecoder{kind: "extension", decode: decodeExtension},
		blockDecoder{kind: "sequence", decode: decodeSequence},
		blockDecoder{kind: "table", decode: decodeTable},
	}
}

func makeAddress(sourceRange hcl.Range, kind string, names ...string) (schema.Address, []schema.Diagnostic) {
	address, err := schema.NewAddress(kind, names...)
	if err != nil {
		return schema.Address{}, []schema.Diagnostic{diagnosticError(sourceRange, "invalid object address: %v", err)}
	}
	return address, nil
}

func validateValue(
	sourceRange hcl.Range, blockType string, validator interface{ Validate() error },
) []schema.Diagnostic {
	if err := validator.Validate(); err != nil {
		return []schema.Diagnostic{diagnosticError(sourceRange, "%s block is invalid: %v", blockType, err)}
	}
	return nil
}

func decodeSchema(context beringhcl.BlockContext, block *hclsyntax.Block) ([]schema.Object, []schema.Diagnostic) {
	name, diagnostics := blockLabel(block)
	if diagnostics != nil {
		return nil, diagnostics
	}
	diagnostics = append(diagnostics, checkAttributes(block, "comment")...)
	diagnostics = append(diagnostics, rejectChildBlocks(block)...)
	comment, commentDiagnostics := decodeString(context, block, "comment", false)
	diagnostics = append(diagnostics, commentDiagnostics...)
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	address, addressDiagnostics := makeAddress(block.TypeRange, "schema", name)
	if len(addressDiagnostics) > 0 {
		return nil, addressDiagnostics
	}
	value := relational.Schema{Name: name, Comment: comment}
	return []schema.Object{newObject(address, value, block.TypeRange)}, nil
}

func decodeEnum(context beringhcl.BlockContext, block *hclsyntax.Block) ([]schema.Object, []schema.Diagnostic) {
	name, diagnostics := blockLabel(block)
	if diagnostics != nil {
		return nil, diagnostics
	}
	diagnostics = append(diagnostics, checkAttributes(block, "schema", "values", "comment")...)
	diagnostics = append(diagnostics, rejectChildBlocks(block)...)
	schemaName, schemaDiagnostics := decodeSchemaReference(block)
	diagnostics = append(diagnostics, schemaDiagnostics...)
	values, valuesDiagnostics := decodeStringList(context, block, "values")
	diagnostics = append(diagnostics, valuesDiagnostics...)
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	comment, commentDiagnostics := decodeString(context, block, "comment", false)
	if len(commentDiagnostics) > 0 {
		return nil, commentDiagnostics
	}
	address, addressDiagnostics := makeAddress(block.TypeRange, "enum", schemaName, name)
	if len(addressDiagnostics) > 0 {
		return nil, addressDiagnostics
	}
	value := relational.EnumType{Schema: schemaName, Name: name, Values: values, Comment: comment}
	if validationDiagnostics := validateValue(block.TypeRange, "enum", value); len(validationDiagnostics) > 0 {
		return nil, validationDiagnostics
	}
	return []schema.Object{newObject(address, value, block.TypeRange)}, nil
}

func decodeExtension(context beringhcl.BlockContext, block *hclsyntax.Block) ([]schema.Object, []schema.Diagnostic) {
	name, diagnostics := blockLabel(block)
	if diagnostics != nil {
		return nil, diagnostics
	}
	diagnostics = append(diagnostics, checkAttributes(block, "schema", "version", "comment")...)
	diagnostics = append(diagnostics, rejectChildBlocks(block)...)
	schemaName, schemaDiagnostics := decodeSchemaReference(block)
	diagnostics = append(diagnostics, schemaDiagnostics...)
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	version, diagnostics := decodeString(context, block, "version", false)
	if diagnostics != nil {
		return nil, diagnostics
	}
	comment, diagnostics := decodeString(context, block, "comment", false)
	if diagnostics != nil {
		return nil, diagnostics
	}
	address, addressDiagnostics := makeAddress(block.TypeRange, "extension", schemaName, name)
	if len(addressDiagnostics) > 0 {
		return nil, addressDiagnostics
	}
	value := relational.Extension{Schema: schemaName, Name: name, Version: version, Comment: comment}
	if validationDiagnostics := validateValue(block.TypeRange, "extension", value); len(validationDiagnostics) > 0 {
		return nil, validationDiagnostics
	}
	return []schema.Object{newObject(address, value, block.TypeRange)}, nil
}

func decodeSequence(context beringhcl.BlockContext, block *hclsyntax.Block) ([]schema.Object, []schema.Diagnostic) {
	name, diagnostics := blockLabel(block)
	if diagnostics != nil {
		return nil, diagnostics
	}
	diagnostics = append(diagnostics, checkAttributes(block,
		"schema", "data_type", "start", "increment", "min_value", "max_value", "cache", "cycle", "comment")...)
	schemaName, schemaDiagnostics := decodeSchemaReference(block)
	diagnostics = append(diagnostics, schemaDiagnostics...)
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	value := relational.Sequence{Schema: schemaName, Name: name}
	var attrDiagnostics []schema.Diagnostic
	value.DataType, attrDiagnostics = decodeString(context, block, "data_type", false)
	diagnostics = append(diagnostics, attrDiagnostics...)
	value.Start, attrDiagnostics = decodeOptionalInt64(context, block, "start")
	diagnostics = append(diagnostics, attrDiagnostics...)
	value.Increment, attrDiagnostics = decodeOptionalInt64(context, block, "increment")
	diagnostics = append(diagnostics, attrDiagnostics...)
	value.MinValue, attrDiagnostics = decodeOptionalInt64(context, block, "min_value")
	diagnostics = append(diagnostics, attrDiagnostics...)
	value.MaxValue, attrDiagnostics = decodeOptionalInt64(context, block, "max_value")
	diagnostics = append(diagnostics, attrDiagnostics...)
	value.Cache, attrDiagnostics = decodeOptionalInt64(context, block, "cache")
	diagnostics = append(diagnostics, attrDiagnostics...)
	value.Cycle, attrDiagnostics = decodeBool(context, block, "cycle", false)
	diagnostics = append(diagnostics, attrDiagnostics...)
	value.Comment, attrDiagnostics = decodeString(context, block, "comment", false)
	diagnostics = append(diagnostics, attrDiagnostics...)
	ownedByCount := 0
	for _, child := range block.Body.Blocks {
		if child.Type != "owned_by" {
			diagnostics = append(diagnostics, diagnosticError(
				child.TypeRange, "sequence block does not accept nested %q blocks", child.Type,
			))
			continue
		}
		ownedByCount++
		if ownedByCount > 1 {
			diagnostics = append(diagnostics, diagnosticError(
				child.TypeRange, "sequence block accepts at most one owned_by block",
			))
			continue
		}
		owner, ownerDiagnostics := decodeOwnedBy(context, child, schemaName)
		diagnostics = append(diagnostics, ownerDiagnostics...)
		value.OwnedBy = owner
	}
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	address, addressDiagnostics := makeAddress(block.TypeRange, "sequence", schemaName, name)
	if len(addressDiagnostics) > 0 {
		return nil, addressDiagnostics
	}
	if validationDiagnostics := validateValue(block.TypeRange, "sequence", value); len(validationDiagnostics) > 0 {
		return nil, validationDiagnostics
	}
	return []schema.Object{newObject(address, value, block.TypeRange)}, nil
}

func decodeOwnedBy(
	context beringhcl.BlockContext, block *hclsyntax.Block, defaultSchema string,
) (*relational.SequenceOwner, []schema.Diagnostic) {
	diagnostics := checkAttributes(block, "table", "column")
	diagnostics = append(diagnostics, rejectChildBlocks(block)...)
	ownerSchema, ownerTable, tableDiagnostics := decodeTableReference(block, "table", defaultSchema)
	diagnostics = append(diagnostics, tableDiagnostics...)
	ownerColumn, columnDiagnostics := decodeSingleColumn(block, "column")
	diagnostics = append(diagnostics, columnDiagnostics...)
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	return &relational.SequenceOwner{Schema: ownerSchema, Table: ownerTable, Column: ownerColumn}, nil
}
