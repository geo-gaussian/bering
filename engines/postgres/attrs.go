package postgres

import (
	"fmt"
	"math/big"
	"sort"

	beringhcl "github.com/geo-gaussian/bering/pkg/hcl"
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

func schemaRange(rng hcl.Range) schema.Range {
	return schema.Range{
		Start: schema.Position{Line: rng.Start.Line, Column: rng.Start.Column},
		End:   schema.Position{Line: rng.End.Line, Column: rng.End.Column},
	}
}

func diagnosticError(rng hcl.Range, format string, args ...any) schema.Diagnostic {
	return schema.Diagnostic{
		Severity: schema.SeverityError,
		File:     rng.Filename,
		Range:    schemaRange(rng),
		Message:  fmt.Sprintf(format, args...),
	}
}

func checkAttributes(block *hclsyntax.Block, allowed ...string) []schema.Diagnostic {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, name := range allowed {
		allowedSet[name] = struct{}{}
	}
	names := make([]string, 0, len(block.Body.Attributes))
	for name := range block.Body.Attributes {
		names = append(names, name)
	}
	sort.Strings(names)
	var diagnostics []schema.Diagnostic
	for _, name := range names {
		if name == "for_each" {
			continue
		}
		if _, ok := allowedSet[name]; ok {
			continue
		}
		attribute := block.Body.Attributes[name]
		diagnostics = append(diagnostics, diagnosticError(
			attribute.NameRange, "%s block has unknown attribute %q", block.Type, name,
		))
	}
	return diagnostics
}

func rejectChildBlocks(block *hclsyntax.Block) []schema.Diagnostic {
	var diagnostics []schema.Diagnostic
	for _, child := range block.Body.Blocks {
		diagnostics = append(diagnostics, diagnosticError(
			child.TypeRange, "%s block does not accept nested %q blocks", block.Type, child.Type,
		))
	}
	return diagnostics
}

func blockLabel(block *hclsyntax.Block) (string, []schema.Diagnostic) {
	if len(block.Labels) != 1 {
		return "", []schema.Diagnostic{diagnosticError(block.TypeRange, "%s block requires exactly one label", block.Type)}
	}
	return block.Labels[0], nil
}

func decodeString(
	context beringhcl.BlockContext, block *hclsyntax.Block, name string, required bool,
) (string, []schema.Diagnostic) {
	attribute, ok := block.Body.Attributes[name]
	if !ok {
		if required {
			return "", []schema.Diagnostic{diagnosticError(block.TypeRange, "%s block requires attribute %q", block.Type, name)}
		}
		return "", nil
	}
	value, diagnostics := beringhcl.EvalExpression(attribute.Expr, context.EvalContext)
	if len(diagnostics) > 0 {
		return "", diagnostics
	}
	if !value.IsKnown() || value.IsNull() || value.Type() != cty.String {
		return "", []schema.Diagnostic{diagnosticError(attribute.Expr.Range(), "%s.%s must be a string", block.Type, name)}
	}
	return value.AsString(), nil
}

func decodeBool(
	context beringhcl.BlockContext, block *hclsyntax.Block, name string, defaultValue bool,
) (bool, []schema.Diagnostic) {
	attribute, ok := block.Body.Attributes[name]
	if !ok {
		return defaultValue, nil
	}
	value, diagnostics := beringhcl.EvalExpression(attribute.Expr, context.EvalContext)
	if len(diagnostics) > 0 {
		return false, diagnostics
	}
	if !value.IsKnown() || value.IsNull() || value.Type() != cty.Bool {
		return false, []schema.Diagnostic{
			diagnosticError(attribute.Expr.Range(), "%s.%s must be a boolean", block.Type, name),
		}
	}
	return value.True(), nil
}

func decodeOptionalInt64(
	context beringhcl.BlockContext, block *hclsyntax.Block, name string,
) (*int64, []schema.Diagnostic) {
	attribute, ok := block.Body.Attributes[name]
	if !ok {
		return nil, nil
	}
	value, diagnostics := beringhcl.EvalExpression(attribute.Expr, context.EvalContext)
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	if !value.IsKnown() || value.IsNull() || value.Type() != cty.Number {
		return nil, []schema.Diagnostic{diagnosticError(attribute.Expr.Range(), "%s.%s must be an integer", block.Type, name)}
	}
	number, accuracy := value.AsBigFloat().Int(nil)
	if accuracy != big.Exact || !number.IsInt64() {
		return nil, []schema.Diagnostic{
			diagnosticError(attribute.Expr.Range(), "%s.%s must be an integer in range", block.Type, name),
		}
	}
	result := number.Int64()
	return &result, nil
}

func decodeStringList(
	context beringhcl.BlockContext, block *hclsyntax.Block, name string,
) ([]string, []schema.Diagnostic) {
	attribute, ok := block.Body.Attributes[name]
	if !ok {
		return nil, []schema.Diagnostic{diagnosticError(block.TypeRange, "%s block requires attribute %q", block.Type, name)}
	}
	value, diagnostics := beringhcl.EvalExpression(attribute.Expr, context.EvalContext)
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	if !value.IsKnown() || value.IsNull() ||
		!(value.Type().IsTupleType() || value.Type().IsListType() || value.Type().IsSetType()) {
		return nil, []schema.Diagnostic{
			diagnosticError(attribute.Expr.Range(), "%s.%s must be a list of strings", block.Type, name),
		}
	}
	result := make([]string, 0, value.LengthInt())
	iterator := value.ElementIterator()
	for iterator.Next() {
		_, element := iterator.Element()
		if !element.IsKnown() || element.IsNull() || element.Type() != cty.String {
			return nil, []schema.Diagnostic{
				diagnosticError(attribute.Expr.Range(), "%s.%s values must be strings", block.Type, name),
			}
		}
		result = append(result, element.AsString())
	}
	return result, nil
}

type referenceValue struct {
	address schema.Address
	rng     hcl.Range
}

func unwrapParens(expression hclsyntax.Expression) hclsyntax.Expression {
	for {
		parenthesized, ok := expression.(*hclsyntax.ParenthesesExpr)
		if !ok {
			return expression
		}
		expression = parenthesized.Expression
	}
}

func referenceAddress(expression hclsyntax.Expression) (schema.Address, []schema.Diagnostic) {
	traversal, ok := unwrapParens(expression).(*hclsyntax.ScopeTraversalExpr)
	if !ok {
		return schema.Address{}, []schema.Diagnostic{
			diagnosticError(expression.Range(), "attribute must be an object reference"),
		}
	}
	address, err := beringhcl.AddressFromTraversal(traversal.Traversal)
	if err != nil {
		return schema.Address{}, []schema.Diagnostic{diagnosticError(expression.Range(), "invalid reference: %v", err)}
	}
	return address, nil
}

func decodeReference(block *hclsyntax.Block, name string) (referenceValue, []schema.Diagnostic) {
	attribute, ok := block.Body.Attributes[name]
	if !ok {
		return referenceValue{}, []schema.Diagnostic{
			diagnosticError(block.TypeRange, "%s block requires attribute %q", block.Type, name),
		}
	}
	address, diagnostics := referenceAddress(attribute.Expr)
	if len(diagnostics) > 0 {
		return referenceValue{}, diagnostics
	}
	return referenceValue{address: address, rng: attribute.Expr.Range()}, nil
}

func decodeReferenceList(block *hclsyntax.Block, name string, required bool) ([]referenceValue, []schema.Diagnostic) {
	attribute, ok := block.Body.Attributes[name]
	if !ok {
		if required {
			return nil, []schema.Diagnostic{diagnosticError(block.TypeRange, "%s block requires attribute %q", block.Type, name)}
		}
		return nil, nil
	}
	tuple, ok := unwrapParens(attribute.Expr).(*hclsyntax.TupleConsExpr)
	if !ok {
		return nil, []schema.Diagnostic{
			diagnosticError(attribute.Expr.Range(), "%s.%s must be a list of references", block.Type, name),
		}
	}
	references := make([]referenceValue, 0, len(tuple.Exprs))
	var diagnostics []schema.Diagnostic
	for _, expression := range tuple.Exprs {
		address, refDiagnostics := referenceAddress(expression)
		if len(refDiagnostics) > 0 {
			diagnostics = append(diagnostics, refDiagnostics...)
			continue
		}
		references = append(references, referenceValue{address: address, rng: expression.Range()})
	}
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	return references, nil
}

func decodeColumnNames(block *hclsyntax.Block, name string, required bool) ([]string, []schema.Diagnostic) {
	references, diagnostics := decodeReferenceList(block, name, required)
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	names := make([]string, 0, len(references))
	for _, reference := range references {
		if reference.address.Kind() != "column" || len(reference.address.Names()) != 1 {
			return nil, []schema.Diagnostic{
				diagnosticError(reference.rng, "%s.%s must reference columns as column.<name>", block.Type, name),
			}
		}
		names = append(names, reference.address.Names()[0])
	}
	return names, nil
}

func decodeSingleColumn(block *hclsyntax.Block, name string) (string, []schema.Diagnostic) {
	reference, diagnostics := decodeReference(block, name)
	if len(diagnostics) > 0 {
		return "", diagnostics
	}
	if reference.address.Kind() != "column" || len(reference.address.Names()) != 1 {
		return "", []schema.Diagnostic{
			diagnosticError(reference.rng, "%s.%s must reference a column as column.<name>", block.Type, name),
		}
	}
	return reference.address.Names()[0], nil
}

func decodeSchemaReference(block *hclsyntax.Block) (string, []schema.Diagnostic) {
	reference, diagnostics := decodeReference(block, "schema")
	if len(diagnostics) > 0 {
		return "", diagnostics
	}
	if reference.address.Kind() != "schema" || len(reference.address.Names()) != 1 {
		return "", []schema.Diagnostic{
			diagnosticError(reference.rng, "%s.schema must reference a schema as schema.<name>", block.Type),
		}
	}
	return reference.address.Names()[0], nil
}

func decodeTableReference(
	block *hclsyntax.Block, name, defaultSchema string,
) (schemaName, tableName string, diagnostic []schema.Diagnostic) {
	reference, diagnostics := decodeReference(block, name)
	if len(diagnostics) > 0 {
		return "", "", diagnostics
	}
	names := reference.address.Names()
	if reference.address.Kind() != "table" || len(names) < 1 || len(names) > 2 {
		return "", "", []schema.Diagnostic{
			diagnosticError(
				reference.rng, "%s.%s must reference a table as table.<name> or table.<schema>.<name>",
				block.Type, name,
			),
		}
	}
	if len(names) == 1 {
		return defaultSchema, names[0], nil
	}
	return names[0], names[1], nil
}
