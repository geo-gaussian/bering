package hcl

import (
	"sort"
	"strings"

	"github.com/geo-gaussian/bering/pkg/relational"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/zclconf/go-cty/cty"
)

// WriteSchemas renders relational schemas as canonical Bering HCL v1 from the
// semantic model. Output is deterministic: schemas are sorted by name, objects
// are grouped by dialect kind and sorted by schema then name, while column,
// enum value, constraint column and index entry order are preserved.
func WriteSchemas(schemas []relational.Schema) []byte {
	ordered := canonicalSchemas(schemas)
	file := hclwrite.NewEmptyFile()
	body := file.Body()
	emitted := false
	appendTop := func(block *hclwrite.Block) {
		if emitted {
			body.AppendNewline()
		}
		body.AppendBlock(block)
		emitted = true
	}
	for _, value := range ordered {
		appendTop(writeSchemaBlock(value))
	}
	for _, value := range ordered {
		for _, enumType := range value.EnumTypes {
			appendTop(writeEnumBlock(enumType))
		}
	}
	for _, value := range ordered {
		for _, extension := range value.Extensions {
			appendTop(writeExtensionBlock(extension))
		}
	}
	for _, value := range ordered {
		for _, sequence := range value.Sequences {
			appendTop(writeSequenceBlock(sequence))
		}
	}
	for _, value := range ordered {
		for _, table := range value.Tables {
			appendTop(writeTableBlock(table))
		}
	}
	return file.Bytes()
}

func canonicalSchemas(schemas []relational.Schema) []relational.Schema {
	ordered := append([]relational.Schema(nil), schemas...)
	for index := range ordered {
		value := &ordered[index]
		value.Tables = append([]relational.Table(nil), value.Tables...)
		for tableIndex := range value.Tables {
			table := &value.Tables[tableIndex]
			table.ForeignKeys = append([]relational.ForeignKey(nil), table.ForeignKeys...)
			sort.SliceStable(table.ForeignKeys, func(left, right int) bool {
				return table.ForeignKeys[left].Name < table.ForeignKeys[right].Name
			})
			table.UniqueConstraints = append([]relational.UniqueConstraint(nil), table.UniqueConstraints...)
			sort.SliceStable(table.UniqueConstraints, func(left, right int) bool {
				return table.UniqueConstraints[left].Name < table.UniqueConstraints[right].Name
			})
			table.Checks = append([]relational.CheckConstraint(nil), table.Checks...)
			sort.SliceStable(table.Checks, func(left, right int) bool {
				return table.Checks[left].Name < table.Checks[right].Name
			})
			table.Indexes = append([]relational.Index(nil), table.Indexes...)
			sort.SliceStable(table.Indexes, func(left, right int) bool {
				return table.Indexes[left].Name < table.Indexes[right].Name
			})
		}
		sort.SliceStable(value.Tables, func(left, right int) bool {
			return value.Tables[left].Name < value.Tables[right].Name
		})
		value.Sequences = append([]relational.Sequence(nil), value.Sequences...)
		sort.SliceStable(value.Sequences, func(left, right int) bool {
			return value.Sequences[left].Name < value.Sequences[right].Name
		})
		value.Extensions = append([]relational.Extension(nil), value.Extensions...)
		sort.SliceStable(value.Extensions, func(left, right int) bool {
			return value.Extensions[left].Name < value.Extensions[right].Name
		})
		value.EnumTypes = append([]relational.EnumType(nil), value.EnumTypes...)
		sort.SliceStable(value.EnumTypes, func(left, right int) bool {
			return value.EnumTypes[left].Name < value.EnumTypes[right].Name
		})
	}
	sort.SliceStable(ordered, func(left, right int) bool {
		return ordered[left].Name < ordered[right].Name
	})
	return ordered
}

func writeSchemaBlock(value relational.Schema) *hclwrite.Block {
	block := hclwrite.NewBlock("schema", []string{value.Name})
	setStringAttribute(block.Body(), "comment", value.Comment)
	return block
}

func writeEnumBlock(value relational.EnumType) *hclwrite.Block {
	block := hclwrite.NewBlock("enum", []string{value.Name})
	body := block.Body()
	body.SetAttributeRaw("schema", referenceTokens("schema", value.Schema))
	values := make([]cty.Value, len(value.Values))
	for index, item := range value.Values {
		values[index] = cty.StringVal(item)
	}
	body.SetAttributeValue("values", cty.TupleVal(values))
	setStringAttribute(body, "comment", value.Comment)
	return block
}

func writeExtensionBlock(value relational.Extension) *hclwrite.Block {
	block := hclwrite.NewBlock("extension", []string{value.Name})
	body := block.Body()
	body.SetAttributeRaw("schema", referenceTokens("schema", value.Schema))
	setStringAttribute(body, "version", value.Version)
	setStringAttribute(body, "comment", value.Comment)
	return block
}

func writeSequenceBlock(value relational.Sequence) *hclwrite.Block {
	block := hclwrite.NewBlock("sequence", []string{value.Name})
	body := block.Body()
	body.SetAttributeRaw("schema", referenceTokens("schema", value.Schema))
	setStringAttribute(body, "data_type", value.DataType)
	setOptionalIntAttribute(body, "start", value.Start)
	setOptionalIntAttribute(body, "increment", value.Increment)
	setOptionalIntAttribute(body, "min_value", value.MinValue)
	setOptionalIntAttribute(body, "max_value", value.MaxValue)
	setOptionalIntAttribute(body, "cache", value.Cache)
	if value.Cycle {
		body.SetAttributeValue("cycle", cty.True)
	}
	setStringAttribute(body, "comment", value.Comment)
	if value.OwnedBy != nil {
		body.AppendNewline()
		owner := hclwrite.NewBlock("owned_by", nil)
		ownerBody := owner.Body()
		if value.OwnedBy.Schema == value.Schema {
			ownerBody.SetAttributeRaw("table", referenceTokens("table", value.OwnedBy.Table))
		} else {
			ownerBody.SetAttributeRaw(
				"table", referenceTokens("table", value.OwnedBy.Schema, value.OwnedBy.Table),
			)
		}
		ownerBody.SetAttributeRaw("column", referenceTokens("column", value.OwnedBy.Column))
		body.AppendBlock(owner)
	}
	return block
}

func writeTableBlock(value relational.Table) *hclwrite.Block {
	block := hclwrite.NewBlock("table", []string{value.Name})
	body := block.Body()
	body.SetAttributeRaw("schema", referenceTokens("schema", value.Schema))
	setStringAttribute(body, "comment", value.Comment)
	for _, column := range value.Columns {
		body.AppendNewline()
		body.AppendBlock(writeColumnBlock(column))
	}
	if value.PrimaryKey != nil {
		body.AppendNewline()
		body.AppendBlock(writePrimaryKeyBlock(*value.PrimaryKey))
	}
	for _, unique := range value.UniqueConstraints {
		body.AppendNewline()
		body.AppendBlock(writeUniqueBlock(unique))
	}
	for _, foreignKey := range value.ForeignKeys {
		body.AppendNewline()
		body.AppendBlock(writeForeignKeyBlock(foreignKey, value.Schema))
	}
	for _, check := range value.Checks {
		body.AppendNewline()
		body.AppendBlock(writeCheckBlock(check))
	}
	for _, index := range value.Indexes {
		body.AppendNewline()
		body.AppendBlock(writeIndexBlock(index))
	}
	return block
}

func writeColumnBlock(value relational.Column) *hclwrite.Block {
	block := hclwrite.NewBlock("column", []string{value.Name})
	body := block.Body()
	body.SetAttributeRaw("type", typeTokens(value.Type))
	if !value.Nullable {
		body.SetAttributeValue("null", cty.False)
	}
	setStringAttribute(body, "default", value.Default)
	if value.Serial != "" {
		body.SetAttributeValue("serial", cty.StringVal(string(value.Serial)))
	}
	setStringAttribute(body, "comment", value.Comment)
	if value.Identity != nil {
		body.AppendNewline()
		identity := hclwrite.NewBlock("identity", nil)
		identityBody := identity.Body()
		identityBody.SetAttributeValue("kind", cty.StringVal(string(value.Identity.Kind)))
		setOptionalIntAttribute(identityBody, "start", value.Identity.Start)
		setOptionalIntAttribute(identityBody, "increment", value.Identity.Increment)
		body.AppendBlock(identity)
	}
	return block
}

func writePrimaryKeyBlock(value relational.PrimaryKey) *hclwrite.Block {
	var labels []string
	if value.Name != "" {
		labels = []string{value.Name}
	}
	block := hclwrite.NewBlock("primary_key", labels)
	block.Body().SetAttributeRaw("columns", columnReferenceTokens(value.Columns))
	return block
}

func writeUniqueBlock(value relational.UniqueConstraint) *hclwrite.Block {
	block := hclwrite.NewBlock("unique", []string{value.Name})
	block.Body().SetAttributeRaw("columns", columnReferenceTokens(value.Columns))
	return block
}

func writeForeignKeyBlock(value relational.ForeignKey, tableSchema string) *hclwrite.Block {
	block := hclwrite.NewBlock("foreign_key", []string{value.Name})
	body := block.Body()
	body.SetAttributeRaw("columns", columnReferenceTokens(value.Columns))
	if value.Schema == tableSchema {
		body.SetAttributeRaw("ref_table", referenceTokens("table", value.Table))
	} else {
		body.SetAttributeRaw("ref_table", referenceTokens("table", value.Schema, value.Table))
	}
	body.SetAttributeRaw("ref_columns", columnReferenceTokens(value.RefColumns))
	if value.OnDelete != "" {
		body.SetAttributeValue("on_delete", cty.StringVal(string(value.OnDelete)))
	}
	if value.OnUpdate != "" {
		body.SetAttributeValue("on_update", cty.StringVal(string(value.OnUpdate)))
	}
	setStringAttribute(body, "match", value.Match)
	return block
}

func writeCheckBlock(value relational.CheckConstraint) *hclwrite.Block {
	block := hclwrite.NewBlock("check", []string{value.Name})
	block.Body().SetAttributeValue("expression", cty.StringVal(value.Expression))
	return block
}

func writeIndexBlock(value relational.Index) *hclwrite.Block {
	block := hclwrite.NewBlock("index", []string{value.Name})
	body := block.Body()
	if value.Unique {
		body.SetAttributeValue("unique", cty.True)
	}
	setStringAttribute(body, "method", value.Method)
	body.SetAttributeRaw("entries", indexEntriesTokens(value.Entries))
	if len(value.Include) > 0 {
		body.SetAttributeRaw("include", columnReferenceTokens(value.Include))
	}
	setStringAttribute(body, "predicate", value.Predicate)
	setStringAttribute(body, "comment", value.Comment)
	return block
}

func indexEntriesTokens(entries []relational.IndexEntry) hclwrite.Tokens {
	var builder strings.Builder
	builder.WriteString("[\n")
	for index, entry := range entries {
		if index > 0 {
			builder.WriteString(",\n")
		}
		builder.WriteString("{\n")
		if entry.Column != "" {
			appendAttributeLine(&builder, "column", referenceTokens("column", entry.Column))
		} else {
			appendAttributeLine(
				&builder, "expression",
				hclwrite.TokensForValue(cty.StringVal(entry.Expression)),
			)
		}
		if entry.OpClass != "" {
			appendAttributeLine(
				&builder, "opclass",
				hclwrite.TokensForValue(cty.StringVal(entry.OpClass)),
			)
		}
		if entry.Order != "" {
			appendAttributeLine(
				&builder, "order",
				hclwrite.TokensForValue(cty.StringVal(string(entry.Order))),
			)
		}
		if entry.Nulls != "" {
			appendAttributeLine(
				&builder, "nulls",
				hclwrite.TokensForValue(cty.StringVal(string(entry.Nulls))),
			)
		}
		builder.WriteString("}")
	}
	builder.WriteString("\n]")
	// The expression is built from escaped literals and traversals only.
	expression, _ := hclwrite.ParseExpression(
		[]byte(builder.String()), "index-entries.hcl", hcl.Pos{Line: 1, Column: 1},
	)
	return expression.BuildTokens(nil)
}

func appendAttributeLine(builder *strings.Builder, name string, value hclwrite.Tokens) {
	builder.WriteString(name)
	builder.WriteString(" = ")
	builder.Write(value.Bytes())
	builder.WriteString("\n")
}

func columnReferenceTokens(columns []string) hclwrite.Tokens {
	elements := make([]hclwrite.Tokens, 0, len(columns))
	for _, column := range columns {
		elements = append(elements, referenceTokens("column", column))
	}
	return hclwrite.TokensForTuple(elements)
}

func referenceTokens(parts ...string) hclwrite.Tokens {
	traversal := make(hcl.Traversal, 0, len(parts))
	traversal = append(traversal, hcl.TraverseRoot{Name: parts[0]})
	for _, part := range parts[1:] {
		traversal = append(traversal, hcl.TraverseAttr{Name: part})
	}
	return hclwrite.TokensForTraversal(traversal)
}

func typeTokens(value relational.TypeRef) hclwrite.Tokens {
	raw := value.String()
	if !strings.ContainsRune(raw, '"') {
		expression, diagnostics := hclwrite.ParseExpression(
			[]byte(raw), "type.hcl", hcl.Pos{Line: 1, Column: 1},
		)
		if !diagnostics.HasErrors() {
			return expression.BuildTokens(nil)
		}
	}
	return hclwrite.TokensForValue(cty.StringVal(raw))
}

func setStringAttribute(body *hclwrite.Body, name, value string) {
	if value != "" {
		body.SetAttributeValue(name, cty.StringVal(value))
	}
}

func setOptionalIntAttribute(body *hclwrite.Body, name string, value *int64) {
	if value != nil {
		body.SetAttributeValue(name, cty.NumberIntVal(*value))
	}
}
