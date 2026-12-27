package postgres

import (
	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

func decodeIndex(context beringhcl.BlockContext, block *hclsyntax.Block) (relational.Index, []schema.Diagnostic) {
	name, diagnostics := blockLabel(block)
	if diagnostics != nil {
		return relational.Index{}, diagnostics
	}
	diagnostics = append(diagnostics, checkAttributes(block,
		"unique", "method", "entries", "include", "predicate", "comment")...)
	diagnostics = append(diagnostics, rejectChildBlocks(block)...)
	unique, uniqueDiagnostics := decodeBool(context, block, "unique", false)
	diagnostics = append(diagnostics, uniqueDiagnostics...)
	method, methodDiagnostics := decodeString(context, block, "method", false)
	diagnostics = append(diagnostics, methodDiagnostics...)
	include, includeDiagnostics := decodeColumnNames(block, "include", false)
	diagnostics = append(diagnostics, includeDiagnostics...)
	predicate, predicateDiagnostics := decodeString(context, block, "predicate", false)
	diagnostics = append(diagnostics, predicateDiagnostics...)
	comment, commentDiagnostics := decodeString(context, block, "comment", false)
	diagnostics = append(diagnostics, commentDiagnostics...)
	entries, entryDiagnostics := decodeIndexEntries(context, block)
	diagnostics = append(diagnostics, entryDiagnostics...)
	if len(diagnostics) > 0 {
		return relational.Index{}, diagnostics
	}
	return relational.Index{
		Name:      name,
		Unique:    unique,
		Method:    method,
		Entries:   entries,
		Include:   include,
		Predicate: predicate,
		Comment:   comment,
	}, nil
}

func decodeIndexEntries(
	context beringhcl.BlockContext, block *hclsyntax.Block,
) ([]relational.IndexEntry, []schema.Diagnostic) {
	attribute, ok := block.Body.Attributes["entries"]
	if !ok {
		return nil, []schema.Diagnostic{diagnosticError(block.TypeRange, "index block requires attribute %q", "entries")}
	}
	tuple, ok := unwrapParens(attribute.Expr).(*hclsyntax.TupleConsExpr)
	if !ok {
		return nil, []schema.Diagnostic{diagnosticError(attribute.Expr.Range(), "index.entries must be a list of objects")}
	}
	var entries []relational.IndexEntry
	var diagnostics []schema.Diagnostic
	for _, expression := range tuple.Exprs {
		objectExpression, ok := unwrapParens(expression).(*hclsyntax.ObjectConsExpr)
		if !ok {
			diagnostics = append(diagnostics, diagnosticError(expression.Range(), "index entry must be an object"))
			continue
		}
		entry, entryDiagnostics := decodeIndexEntry(context, objectExpression)
		diagnostics = append(diagnostics, entryDiagnostics...)
		if len(entryDiagnostics) == 0 {
			entries = append(entries, entry)
		}
	}
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	return entries, nil
}

func decodeIndexEntry(
	context beringhcl.BlockContext, expression *hclsyntax.ObjectConsExpr,
) (relational.IndexEntry, []schema.Diagnostic) {
	var entry relational.IndexEntry
	var diagnostics []schema.Diagnostic
	seen := make(map[string]struct{})
	for _, item := range expression.Items {
		value, keyDiagnostics := item.KeyExpr.Value(nil)
		if keyDiagnostics.HasErrors() || !value.IsKnown() || value.IsNull() || value.Type() != cty.String {
			diagnostics = append(diagnostics, diagnosticError(item.KeyExpr.Range(), "index entry key must be a string literal"))
			continue
		}
		key := value.AsString()
		if _, duplicate := seen[key]; duplicate {
			diagnostics = append(diagnostics, diagnosticError(item.KeyExpr.Range(), "index entry duplicates key %q", key))
			continue
		}
		seen[key] = struct{}{}
		switch key {
		case "column":
			reference, referenceDiagnostics := referenceAddress(item.ValueExpr)
			diagnostics = append(diagnostics, referenceDiagnostics...)
			if len(referenceDiagnostics) > 0 {
				continue
			}
			if reference.Kind() != "column" || len(reference.Names()) != 1 {
				diagnostics = append(diagnostics, diagnosticError(
					item.ValueExpr.Range(), "index entry column must reference column.<name>",
				))
				continue
			}
			entry.Column = reference.Names()[0]
		case "expression":
			value, valueDiagnostics := beringhcl.EvalExpression(item.ValueExpr, context.EvalContext)
			diagnostics = append(diagnostics, valueDiagnostics...)
			if len(valueDiagnostics) > 0 {
				continue
			}
			if !value.IsKnown() || value.IsNull() || value.Type() != cty.String {
				diagnostics = append(diagnostics, diagnosticError(
					item.ValueExpr.Range(), "index entry expression must be a string",
				))
				continue
			}
			entry.Expression = value.AsString()
		case "opclass", "order", "nulls":
			value, valueDiagnostics := beringhcl.EvalExpression(item.ValueExpr, context.EvalContext)
			diagnostics = append(diagnostics, valueDiagnostics...)
			if len(valueDiagnostics) > 0 {
				continue
			}
			if !value.IsKnown() || value.IsNull() || value.Type() != cty.String {
				diagnostics = append(diagnostics, diagnosticError(item.ValueExpr.Range(), "index entry %s must be a string", key))
				continue
			}
			switch key {
			case "opclass":
				entry.OpClass = value.AsString()
			case "order":
				entry.Order = relational.IndexOrder(value.AsString())
			case "nulls":
				entry.Nulls = relational.NullsOrder(value.AsString())
			}
		default:
			diagnostics = append(diagnostics, diagnosticError(item.KeyExpr.Range(), "index entry has unknown key %q", key))
		}
	}
	if (entry.Column == "") == (entry.Expression == "") {
		diagnostics = append(diagnostics, diagnosticError(
			expression.Range(), "index entry must set exactly one of column or expression",
		))
	}
	if len(diagnostics) > 0 {
		return relational.IndexEntry{}, diagnostics
	}
	return entry, nil
}
