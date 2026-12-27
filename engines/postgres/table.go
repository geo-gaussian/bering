package postgres

import (
	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

func decodeTable(context beringhcl.BlockContext, block *hclsyntax.Block) ([]schema.Object, []schema.Diagnostic) {
	name, diagnostics := blockLabel(block)
	if diagnostics != nil {
		return nil, diagnostics
	}
	diagnostics = append(diagnostics, checkAttributes(block, "schema", "comment")...)
	schemaName, schemaDiagnostics := decodeSchemaReference(block)
	diagnostics = append(diagnostics, schemaDiagnostics...)
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	comment, commentDiagnostics := decodeString(context, block, "comment", false)
	diagnostics = append(diagnostics, commentDiagnostics...)
	table := relational.Table{Schema: schemaName, Name: name, Comment: comment}
	expanded, expansionDiagnostics := beringhcl.ExpandBlocks(block.Body.Blocks, context.EvalContext, context.File)
	diagnostics = append(diagnostics, expansionDiagnostics...)
	for _, child := range expanded {
		childContext := context
		childContext.EvalContext = child.EvalContext
		childContext.HasEach = child.HasEach
		childContext.EachKey = child.EachKey
		childContext.EachValue = child.EachValue
		childBlock := child.Block
		switch childBlock.Type {
		case "column":
			column, columnDiagnostics := decodeColumn(childContext, childBlock)
			diagnostics = append(diagnostics, columnDiagnostics...)
			table.Columns = append(table.Columns, column)
		case "primary_key":
			if table.PrimaryKey != nil {
				diagnostics = append(diagnostics, diagnosticError(
					childBlock.TypeRange, "table block accepts at most one primary_key block",
				))
				continue
			}
			primaryKey, primaryDiagnostics := decodePrimaryKey(childBlock)
			diagnostics = append(diagnostics, primaryDiagnostics...)
			if len(primaryDiagnostics) == 0 {
				value := primaryKey
				table.PrimaryKey = &value
			}
		case "unique":
			unique, uniqueDiagnostics := decodeUnique(childBlock)
			diagnostics = append(diagnostics, uniqueDiagnostics...)
			table.UniqueConstraints = append(table.UniqueConstraints, unique)
		case "foreign_key":
			foreignKey, foreignDiagnostics := decodeForeignKey(childContext, childBlock, schemaName)
			diagnostics = append(diagnostics, foreignDiagnostics...)
			table.ForeignKeys = append(table.ForeignKeys, foreignKey)
		case "check":
			check, checkDiagnostics := decodeCheck(childContext, childBlock)
			diagnostics = append(diagnostics, checkDiagnostics...)
			table.Checks = append(table.Checks, check)
		case "index":
			index, indexDiagnostics := decodeIndex(childContext, childBlock)
			diagnostics = append(diagnostics, indexDiagnostics...)
			table.Indexes = append(table.Indexes, index)
		default:
			diagnostics = append(diagnostics, diagnosticError(
				childBlock.TypeRange, "table block does not accept nested %q blocks", childBlock.Type,
			))
		}
	}
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	if validationDiagnostics := validateValue(block.TypeRange, "table", table); len(validationDiagnostics) > 0 {
		return nil, validationDiagnostics
	}
	address, addressDiagnostics := makeAddress(block.TypeRange, "table", schemaName, name)
	if len(addressDiagnostics) > 0 {
		return nil, addressDiagnostics
	}
	return []schema.Object{newObject(address, table, block.TypeRange)}, nil
}

func decodeColumn(context beringhcl.BlockContext, block *hclsyntax.Block) (relational.Column, []schema.Diagnostic) {
	name, diagnostics := blockLabel(block)
	if diagnostics != nil {
		return relational.Column{}, diagnostics
	}
	diagnostics = append(diagnostics, checkAttributes(block, "type", "null", "default", "serial", "comment")...)
	typeAttribute, ok := block.Body.Attributes["type"]
	if !ok {
		diagnostics = append(diagnostics, diagnosticError(block.TypeRange, "column block requires attribute %q", "type"))
	} else {
		raw := string(typeAttribute.Expr.Range().SliceBytes(context.Source))
		value, evalDiagnostics := beringhcl.EvalExpression(typeAttribute.Expr, context.EvalContext)
		if len(evalDiagnostics) == 0 && value.IsKnown() && !value.IsNull() &&
			value.Type() == cty.String {
			raw = value.AsString()
		}
		typeRef, err := relational.ParseType(raw)
		if err != nil {
			diagnostics = append(diagnostics, diagnosticError(
				typeAttribute.Expr.Range(), "column %q has invalid type: %v", name, err,
			))
		}
		nullable, nullableDiagnostics := decodeBool(context, block, "null", true)
		diagnostics = append(diagnostics, nullableDiagnostics...)
		defaultValue, defaultDiagnostics := decodeString(context, block, "default", false)
		diagnostics = append(diagnostics, defaultDiagnostics...)
		serial, serialDiagnostics := decodeString(context, block, "serial", false)
		diagnostics = append(diagnostics, serialDiagnostics...)
		comment, commentDiagnostics := decodeString(context, block, "comment", false)
		diagnostics = append(diagnostics, commentDiagnostics...)
		column := relational.Column{
			Name:     name,
			Type:     typeRef,
			Nullable: nullable,
			Default:  defaultValue,
			Serial:   relational.SerialKind(serial),
			Comment:  comment,
		}
		identityCount := 0
		for _, child := range block.Body.Blocks {
			if child.Type != "identity" {
				diagnostics = append(diagnostics, diagnosticError(
					child.TypeRange, "column block does not accept nested %q blocks", child.Type,
				))
				continue
			}
			identityCount++
			if identityCount > 1 {
				diagnostics = append(diagnostics, diagnosticError(
					child.TypeRange, "column block accepts at most one identity block",
				))
				continue
			}
			identity, identityDiagnostics := decodeIdentity(context, child)
			diagnostics = append(diagnostics, identityDiagnostics...)
			column.Identity = identity
		}
		if len(diagnostics) > 0 {
			return relational.Column{}, diagnostics
		}
		return column, nil
	}
	if len(block.Body.Blocks) > 0 {
		for _, child := range block.Body.Blocks {
			diagnostics = append(diagnostics, diagnosticError(
				child.TypeRange, "column block does not accept nested %q blocks", child.Type,
			))
		}
	}
	return relational.Column{}, diagnostics
}

func decodeIdentity(
	context beringhcl.BlockContext, block *hclsyntax.Block,
) (*relational.Identity, []schema.Diagnostic) {
	diagnostics := checkAttributes(block, "kind", "start", "increment")
	diagnostics = append(diagnostics, rejectChildBlocks(block)...)
	kind, kindDiagnostics := decodeString(context, block, "kind", true)
	diagnostics = append(diagnostics, kindDiagnostics...)
	start, startDiagnostics := decodeOptionalInt64(context, block, "start")
	diagnostics = append(diagnostics, startDiagnostics...)
	increment, incrementDiagnostics := decodeOptionalInt64(context, block, "increment")
	diagnostics = append(diagnostics, incrementDiagnostics...)
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	return &relational.Identity{Kind: relational.IdentityKind(kind), Start: start, Increment: increment}, nil
}

func decodePrimaryKey(block *hclsyntax.Block) (relational.PrimaryKey, []schema.Diagnostic) {
	diagnostics := checkAttributes(block, "columns")
	diagnostics = append(diagnostics, rejectChildBlocks(block)...)
	if len(block.Labels) > 1 {
		diagnostics = append(diagnostics, diagnosticError(block.TypeRange, "primary_key block accepts at most one label"))
	}
	columns, columnDiagnostics := decodeColumnNames(block, "columns", true)
	diagnostics = append(diagnostics, columnDiagnostics...)
	if len(diagnostics) > 0 {
		return relational.PrimaryKey{}, diagnostics
	}
	name := ""
	if len(block.Labels) == 1 {
		name = block.Labels[0]
	}
	return relational.PrimaryKey{Name: name, Columns: columns}, nil
}

func decodeUnique(block *hclsyntax.Block) (relational.UniqueConstraint, []schema.Diagnostic) {
	name, diagnostics := blockLabel(block)
	if diagnostics != nil {
		return relational.UniqueConstraint{}, diagnostics
	}
	diagnostics = append(diagnostics, checkAttributes(block, "columns")...)
	diagnostics = append(diagnostics, rejectChildBlocks(block)...)
	columns, columnDiagnostics := decodeColumnNames(block, "columns", true)
	diagnostics = append(diagnostics, columnDiagnostics...)
	if len(diagnostics) > 0 {
		return relational.UniqueConstraint{}, diagnostics
	}
	return relational.UniqueConstraint{Name: name, Columns: columns}, nil
}

func decodeForeignKey(
	context beringhcl.BlockContext, block *hclsyntax.Block, defaultSchema string,
) (relational.ForeignKey, []schema.Diagnostic) {
	name, diagnostics := blockLabel(block)
	if diagnostics != nil {
		return relational.ForeignKey{}, diagnostics
	}
	diagnostics = append(diagnostics, checkAttributes(block,
		"columns", "ref_table", "ref_columns", "on_delete", "on_update", "match")...)
	diagnostics = append(diagnostics, rejectChildBlocks(block)...)
	columns, columnsDiagnostics := decodeColumnNames(block, "columns", true)
	diagnostics = append(diagnostics, columnsDiagnostics...)
	refSchema, refTable, tableDiagnostics := decodeTableReference(block, "ref_table", defaultSchema)
	diagnostics = append(diagnostics, tableDiagnostics...)
	refColumns, refDiagnostics := decodeColumnNames(block, "ref_columns", true)
	diagnostics = append(diagnostics, refDiagnostics...)
	onDelete, deleteDiagnostics := decodeString(context, block, "on_delete", false)
	diagnostics = append(diagnostics, deleteDiagnostics...)
	onUpdate, updateDiagnostics := decodeString(context, block, "on_update", false)
	diagnostics = append(diagnostics, updateDiagnostics...)
	match, matchDiagnostics := decodeString(context, block, "match", false)
	diagnostics = append(diagnostics, matchDiagnostics...)
	if len(diagnostics) > 0 {
		return relational.ForeignKey{}, diagnostics
	}
	return relational.ForeignKey{
		Name:       name,
		Schema:     refSchema,
		Table:      refTable,
		Columns:    columns,
		RefColumns: refColumns,
		OnDelete:   relational.ReferenceAction(onDelete),
		OnUpdate:   relational.ReferenceAction(onUpdate),
		Match:      match,
	}, nil
}

func decodeCheck(
	context beringhcl.BlockContext, block *hclsyntax.Block,
) (relational.CheckConstraint, []schema.Diagnostic) {
	name, diagnostics := blockLabel(block)
	if diagnostics != nil {
		return relational.CheckConstraint{}, diagnostics
	}
	diagnostics = append(diagnostics, checkAttributes(block, "expression")...)
	diagnostics = append(diagnostics, rejectChildBlocks(block)...)
	expression, expressionDiagnostics := decodeString(context, block, "expression", true)
	diagnostics = append(diagnostics, expressionDiagnostics...)
	if len(diagnostics) > 0 {
		return relational.CheckConstraint{}, diagnostics
	}
	return relational.CheckConstraint{Name: name, Expression: expression}, nil
}
