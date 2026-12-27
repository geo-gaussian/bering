package hcl

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

// ExpandedBlock is one block after for_each expansion, carrying the each scope
// needed to evaluate its expressions.
type ExpandedBlock struct {
	Block       *hclsyntax.Block
	File        string
	EachKey     cty.Value
	EachValue   cty.Value
	HasEach     bool
	EvalContext *hcl.EvalContext
}

type forEachEntry struct {
	key   cty.Value
	value cty.Value
}

type expander struct {
	seen map[string]map[string]struct{}
}

func newExpander() *expander {
	return &expander{seen: make(map[string]map[string]struct{})}
}

// ContextWithEach returns a copy of base with each.key and each.value added.
func ContextWithEach(base *hcl.EvalContext, key, value cty.Value) *hcl.EvalContext {
	if base == nil {
		base = NewEvalContext(nil, nil)
	}
	variables := make(map[string]cty.Value, len(base.Variables)+1)
	for name, variable := range base.Variables {
		variables[name] = variable
	}
	variables["each"] = cty.ObjectVal(map[string]cty.Value{"key": key, "value": value})
	return &hcl.EvalContext{Variables: variables, Functions: base.Functions}
}

// ExpandBlocks expands for_each blocks in source order with deterministic
// collection ordering and duplicate generated-name detection.
func ExpandBlocks(blocks hclsyntax.Blocks, base *hcl.EvalContext, file string) ([]ExpandedBlock, []schema.Diagnostic) {
	expanded, diagnostics := newExpander().expandBlocks(blocks, base, file)
	schema.SortDiagnostics(diagnostics)
	return expanded, diagnostics
}

// ExpandFiles expands top-level blocks of each file with a shared generated
// name namespace.
func ExpandFiles(files []ParsedFile, variables, locals map[string]cty.Value) ([]ExpandedBlock, []schema.Diagnostic) {
	base := NewEvalContext(variables, locals)
	exp := newExpander()
	var expanded []ExpandedBlock
	var diagnostics []schema.Diagnostic
	for _, file := range files {
		fileBlocks, fileDiagnostics := exp.expandBlocks(file.Body.Blocks, base, file.Path)
		expanded = append(expanded, fileBlocks...)
		diagnostics = append(diagnostics, fileDiagnostics...)
	}
	schema.SortDiagnostics(diagnostics)
	return expanded, diagnostics
}

func (e *expander) expandBlocks(
	blocks hclsyntax.Blocks, base *hcl.EvalContext, file string,
) ([]ExpandedBlock, []schema.Diagnostic) {
	if base == nil {
		base = NewEvalContext(nil, nil)
	}
	var expanded []ExpandedBlock
	var diagnostics []schema.Diagnostic
	for _, block := range blocks {
		attribute, ok := block.Body.Attributes["for_each"]
		if !ok {
			expanded = append(expanded, ExpandedBlock{Block: block, File: file, EvalContext: base})
			continue
		}
		value, evalDiagnostics := attribute.Expr.Value(base)
		if evalDiagnostics.HasErrors() {
			diagnostics = append(diagnostics, convertHCLDiagnostics(file, evalDiagnostics)...)
			continue
		}
		entries, err := forEachEntries(value)
		if err != nil {
			diagnostics = append(diagnostics, errorDiagnostic(attribute.Expr.Range(), err.Error()))
			continue
		}
		for _, entry := range entries {
			eachContext := ContextWithEach(base, entry.key, entry.value)
			name, nameRange, nameDiagnostics := generatedBlockName(block, eachContext, file)
			if len(nameDiagnostics) > 0 {
				diagnostics = append(diagnostics, nameDiagnostics...)
				continue
			}
			if e.register(block.Type, name) {
				diagnostics = append(diagnostics, errorDiagnostic(
					nameRange, fmt.Sprintf("duplicate generated %s name %q", block.Type, name),
				))
				continue
			}
			expanded = append(expanded, ExpandedBlock{
				Block:       block,
				File:        file,
				EachKey:     entry.key,
				EachValue:   entry.value,
				HasEach:     true,
				EvalContext: eachContext,
			})
		}
	}
	return expanded, diagnostics
}

func (e *expander) register(blockType, name string) bool {
	names := e.seen[blockType]
	if names == nil {
		names = make(map[string]struct{})
		e.seen[blockType] = names
	}
	if _, duplicate := names[name]; duplicate {
		return true
	}
	names[name] = struct{}{}
	return false
}

func generatedBlockName(
	block *hclsyntax.Block, ctx *hcl.EvalContext, file string,
) (string, hcl.Range, []schema.Diagnostic) {
	if attribute, ok := block.Body.Attributes["name"]; ok {
		value, evalDiagnostics := attribute.Expr.Value(ctx)
		if evalDiagnostics.HasErrors() {
			return "", attribute.Expr.Range(), convertHCLDiagnostics(file, evalDiagnostics)
		}
		if !value.IsKnown() || value.IsNull() || value.Type() != cty.String {
			return "", attribute.Expr.Range(), []schema.Diagnostic{
				errorDiagnostic(attribute.Expr.Range(), "generated block name must be a string"),
			}
		}
		return value.AsString(), attribute.Expr.Range(), nil
	}
	if len(block.Labels) > 0 {
		return strings.Join(block.Labels, "."), block.TypeRange, nil
	}
	return block.Type, block.TypeRange, nil
}

func forEachEntries(value cty.Value) ([]forEachEntry, error) {
	if value.IsNull() {
		return nil, fmt.Errorf("for_each value must not be null")
	}
	typ := value.Type()
	switch {
	case typ.IsMapType(), typ.IsObjectType():
		var entries []forEachEntry
		iterator := value.ElementIterator()
		for iterator.Next() {
			key, element := iterator.Element()
			if element.IsNull() {
				return nil, fmt.Errorf("for_each values must not be null")
			}
			entries = append(entries, forEachEntry{key: key, value: element})
		}
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].key.AsString() < entries[j].key.AsString()
		})
		return entries, nil
	case typ.IsListType(), typ.IsTupleType():
		values := value.AsValueSlice()
		entries := make([]forEachEntry, 0, len(values))
		for index, element := range values {
			if element.IsNull() {
				return nil, fmt.Errorf("for_each values must not be null")
			}
			entries = append(entries, forEachEntry{key: cty.StringVal(strconv.Itoa(index)), value: element})
		}
		return entries, nil
	case typ.IsSetType():
		iterator := value.ElementIterator()
		var entries []forEachEntry
		for iterator.Next() {
			_, element := iterator.Element()
			if element.IsNull() {
				return nil, fmt.Errorf("for_each values must not be null")
			}
			entries = append(entries, forEachEntry{key: element, value: element})
		}
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].value.GoString() < entries[j].value.GoString()
		})
		return entries, nil
	default:
		return nil, fmt.Errorf("for_each requires a map, list or set")
	}
}
