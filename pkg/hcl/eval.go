package hcl

import (
	"fmt"
	"sort"
	"strings"

	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/ext/typeexpr"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"
)

// EvalResult holds evaluated variables and locals plus deterministic
// diagnostics.
type EvalResult struct {
	Variables   map[string]cty.Value
	Locals      map[string]cty.Value
	Diagnostics []schema.Diagnostic
}

type variableDefinition struct {
	name  string
	block *hclsyntax.Block
	file  string
}

type localDefinition struct {
	name string
	expr hclsyntax.Expression
	rng  hcl.Range
	file string
}

// ParseVarOverrides parses repeatable --var name=value arguments into raw
// override values.
func ParseVarOverrides(arguments []string) (map[string]string, []schema.Diagnostic) {
	overrides := make(map[string]string, len(arguments))
	var diagnostics []schema.Diagnostic
	for _, argument := range arguments {
		name, value, ok := strings.Cut(argument, "=")
		if !ok || name == "" || name != strings.TrimSpace(name) {
			diagnostics = append(diagnostics, commandDiagnostic(fmt.Sprintf("invalid --var %q: expected name=value", argument)))
			continue
		}
		if _, duplicate := overrides[name]; duplicate {
			diagnostics = append(diagnostics, commandDiagnostic(fmt.Sprintf("duplicate --var %q", name)))
			continue
		}
		overrides[name] = value
	}
	schema.SortDiagnostics(diagnostics)
	return overrides, diagnostics
}

func commandDiagnostic(message string) schema.Diagnostic {
	return schema.Diagnostic{
		Severity: schema.SeverityError,
		File:     "command line",
		Range: schema.Range{
			Start: schema.Position{Line: 1, Column: 1},
			End:   schema.Position{Line: 1, Column: 1},
		},
		Message: message,
	}
}

func errorDiagnostic(rng hcl.Range, message string) schema.Diagnostic {
	return schema.Diagnostic{
		Severity: schema.SeverityError,
		File:     rng.Filename,
		Range:    convertHCLRange(&rng),
		Message:  message,
	}
}

// NewEvalContext builds an HCL evaluation context with var/local objects and
// the curated standard function table.
func NewEvalContext(variables, locals map[string]cty.Value) *hcl.EvalContext {
	return &hcl.EvalContext{
		Variables: map[string]cty.Value{
			"var":   objectValue(variables),
			"local": objectValue(locals),
		},
		Functions: Functions(),
	}
}

func objectValue(values map[string]cty.Value) cty.Value {
	if len(values) == 0 {
		return cty.EmptyObjectVal
	}
	return cty.ObjectVal(values)
}

// EvalExpression evaluates one expression and converts its diagnostics.
func EvalExpression(expr hclsyntax.Expression, ctx *hcl.EvalContext) (cty.Value, []schema.Diagnostic) {
	value, diagnostics := expr.Value(ctx)
	return value, convertHCLDiagnostics(expr.Range().Filename, diagnostics)
}

// Evaluate evaluates variable defaults/overrides and locals across files.
func Evaluate(files []ParsedFile, overrides map[string]string) *EvalResult {
	result := &EvalResult{
		Variables: make(map[string]cty.Value),
		Locals:    make(map[string]cty.Value),
	}
	result.Variables = evaluateVariables(files, overrides, &result.Diagnostics)
	result.Locals = evaluateLocals(files, result.Variables, &result.Diagnostics)
	schema.SortDiagnostics(result.Diagnostics)
	return result
}

// EvaluateDirectory evaluates a loaded directory and stores results on the
// directory and load result.
func EvaluateDirectory(loaded *LoadResult, overrides map[string]string) *EvalResult {
	result := Evaluate(loaded.Files, overrides)
	if loaded.Directory != nil {
		variables := make(map[string]any, len(result.Variables))
		for name, value := range result.Variables {
			variables[name] = value
		}
		locals := make(map[string]any, len(result.Locals))
		for name, value := range result.Locals {
			locals[name] = value
		}
		loaded.Directory.Variables = variables
		loaded.Directory.Locals = locals
	}
	loaded.Diagnostics = append(loaded.Diagnostics, result.Diagnostics...)
	schema.SortDiagnostics(loaded.Diagnostics)
	return result
}

func evaluateVariables(
	files []ParsedFile, overrides map[string]string, diagnostics *[]schema.Diagnostic,
) map[string]cty.Value {
	var definitions []variableDefinition
	seen := make(map[string]struct{})
	for _, file := range files {
		for _, block := range file.Body.Blocks {
			if block.Type != "variable" {
				continue
			}
			if len(block.Labels) != 1 {
				*diagnostics = append(*diagnostics, errorDiagnostic(block.TypeRange, "variable block requires exactly one label"))
				continue
			}
			name := block.Labels[0]
			if _, duplicate := seen[name]; duplicate {
				*diagnostics = append(*diagnostics, errorDiagnostic(block.TypeRange, fmt.Sprintf("duplicate variable %q", name)))
				continue
			}
			seen[name] = struct{}{}
			definitions = append(definitions, variableDefinition{name: name, block: block, file: file.Path})
		}
	}
	values := make(map[string]cty.Value)
	for _, definition := range definitions {
		if value, ok := evaluateVariable(definition, overrides, diagnostics); ok {
			values[definition.name] = value
		}
	}
	var unknown []string
	for name := range overrides {
		if _, ok := seen[name]; !ok {
			unknown = append(unknown, name)
		}
	}
	sort.Strings(unknown)
	for _, name := range unknown {
		*diagnostics = append(*diagnostics, commandDiagnostic(fmt.Sprintf("unknown variable override %q", name)))
	}
	return values
}

func evaluateVariable(
	definition variableDefinition, overrides map[string]string, diagnostics *[]schema.Diagnostic,
) (cty.Value, bool) {
	attributes := definition.block.Body.Attributes
	for _, name := range sortedAttributeNames(attributes) {
		switch name {
		case "type", "default", "description":
		default:
			*diagnostics = append(*diagnostics, errorDiagnostic(
				attributes[name].NameRange,
				fmt.Sprintf("unknown variable attribute %q", name),
			))
		}
	}
	constraint := cty.DynamicPseudoType
	if attribute, ok := attributes["type"]; ok {
		typ, typeDiagnostics := typeexpr.TypeConstraint(attribute.Expr)
		if typeDiagnostics.HasErrors() {
			*diagnostics = append(*diagnostics, convertHCLDiagnostics(definition.file, typeDiagnostics)...)
		} else {
			constraint = typ
		}
	}
	if attribute, ok := attributes["description"]; ok {
		value, descriptionDiagnostics := attribute.Expr.Value(&hcl.EvalContext{Functions: Functions()})
		if descriptionDiagnostics.HasErrors() {
			*diagnostics = append(*diagnostics, convertHCLDiagnostics(definition.file, descriptionDiagnostics)...)
		} else if value.Type() != cty.String {
			*diagnostics = append(*diagnostics, errorDiagnostic(attribute.Expr.Range(), "variable description must be a string"))
		}
	}
	if raw, ok := overrides[definition.name]; ok {
		value, err := overrideValue(raw, constraint)
		if err != nil {
			*diagnostics = append(*diagnostics, errorDiagnostic(
				definition.block.TypeRange,
				fmt.Sprintf("invalid value for variable %q: %v", definition.name, err),
			))
			return cty.NilVal, false
		}
		return value, true
	}
	if attribute, ok := attributes["default"]; ok {
		value, defaultDiagnostics := attribute.Expr.Value(&hcl.EvalContext{Functions: Functions()})
		if defaultDiagnostics.HasErrors() {
			*diagnostics = append(*diagnostics, convertHCLDiagnostics(definition.file, defaultDiagnostics)...)
			return cty.NilVal, false
		}
		if !constraint.Equals(cty.DynamicPseudoType) {
			converted, err := convert.Convert(value, constraint)
			if err != nil {
				*diagnostics = append(*diagnostics, errorDiagnostic(
					attribute.Expr.Range(),
					fmt.Sprintf("invalid default for variable %q: %v", definition.name, err),
				))
				return cty.NilVal, false
			}
			value = converted
		}
		return value, true
	}
	*diagnostics = append(*diagnostics, errorDiagnostic(
		definition.block.TypeRange,
		fmt.Sprintf("variable %q requires a value", definition.name),
	))
	return cty.NilVal, false
}

func overrideValue(raw string, constraint cty.Type) (cty.Value, error) {
	value := parseOverrideValue(raw)
	if !constraint.Equals(cty.DynamicPseudoType) {
		converted, err := convert.Convert(value, constraint)
		if err != nil {
			return cty.NilVal, err
		}
		return converted, nil
	}
	return value, nil
}

func parseOverrideValue(raw string) cty.Value {
	expr, parseDiagnostics := hclsyntax.ParseExpression([]byte(raw), "<var>", hcl.Pos{Line: 1, Column: 1})
	if parseDiagnostics.HasErrors() {
		return cty.StringVal(raw)
	}
	value, evalDiagnostics := expr.Value(&hcl.EvalContext{Functions: Functions()})
	if evalDiagnostics.HasErrors() {
		return cty.StringVal(raw)
	}
	return value
}

func evaluateLocals(
	files []ParsedFile, variables map[string]cty.Value, diagnostics *[]schema.Diagnostic,
) map[string]cty.Value {
	var definitions []localDefinition
	seen := make(map[string]struct{})
	for _, file := range files {
		for _, block := range file.Body.Blocks {
			if block.Type != "locals" {
				continue
			}
			if len(block.Labels) != 0 {
				*diagnostics = append(*diagnostics, errorDiagnostic(block.TypeRange, "locals block must not have labels"))
			}
			for _, name := range sortedAttributeNames(block.Body.Attributes) {
				attribute := block.Body.Attributes[name]
				if _, duplicate := seen[name]; duplicate {
					*diagnostics = append(*diagnostics, errorDiagnostic(attribute.NameRange, fmt.Sprintf("duplicate local %q", name)))
					continue
				}
				seen[name] = struct{}{}
				definitions = append(definitions, localDefinition{
					name: name, expr: attribute.Expr, rng: attribute.NameRange, file: file.Path,
				})
			}
		}
	}
	byName := make(map[string]localDefinition, len(definitions))
	dependencies := make(map[string][]string, len(definitions))
	for _, definition := range definitions {
		byName[definition.name] = definition
		var names []string
		for _, traversal := range definition.expr.Variables() {
			if traversal.RootName() != "local" || len(traversal) < 2 {
				continue
			}
			if attr, ok := traversal[1].(hcl.TraverseAttr); ok {
				names = append(names, attr.Name)
			}
		}
		sort.Strings(names)
		dependencies[definition.name] = names
	}
	values := make(map[string]cty.Value)
	state := make(map[string]int)
	var evaluate func(name string)
	evaluate = func(name string) {
		switch state[name] {
		case 2:
			return
		case 1:
			definition := byName[name]
			*diagnostics = append(*diagnostics, errorDiagnostic(
				definition.rng, fmt.Sprintf("cyclic local reference involving %q", name),
			))
			return
		}
		definition := byName[name]
		state[name] = 1
		for _, dependency := range dependencies[name] {
			if _, ok := byName[dependency]; !ok {
				*diagnostics = append(*diagnostics, errorDiagnostic(
					definition.rng, fmt.Sprintf("local %q references unknown local %q", name, dependency),
				))
				continue
			}
			evaluate(dependency)
		}
		value, evalDiagnostics := EvalExpression(definition.expr, NewEvalContext(variables, values))
		if len(evalDiagnostics) > 0 {
			*diagnostics = append(*diagnostics, evalDiagnostics...)
			state[name] = 2
			return
		}
		values[name] = value
		state[name] = 2
	}
	for _, definition := range definitions {
		evaluate(definition.name)
	}
	return values
}

func sortedAttributeNames(attributes hclsyntax.Attributes) []string {
	names := make([]string, 0, len(attributes))
	for name := range attributes {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
