package postgres

import "testing"

func TestDecodeInvalidTopFixture(t *testing.T) {
	result := decodeFixtures(t, "invalid_top.hcl")
	if len(result.Diagnostics) == 0 {
		t.Fatal("expected diagnostics")
	}
	wantMessages := []string{
		"schema.comment must be a string",
		"enum block requires attribute \"schema\"",
		"extension block requires attribute \"schema\"",
		"sequence.start must be an integer in range",
		"sequence block does not accept nested \"unknown\" blocks",
		"owned_by.table must reference a table as table.<name> or table.<schema>.<name>",
		"sequence block accepts at most one owned_by block",
	}
	for _, message := range wantMessages {
		if !hasMessage(result.Diagnostics, message) {
			t.Fatalf("missing diagnostic %q in %#v", message, result.Diagnostics)
		}
	}
	if !hasMessage(result.Diagnostics, "invalid object address") {
		t.Fatalf("missing invalid address diagnostic: %#v", result.Diagnostics)
	}
}

func TestDecodeInvalidTableFixture(t *testing.T) {
	result := decodeFixtures(t, "invalid_table.hcl")
	if len(result.Diagnostics) == 0 {
		t.Fatal("expected diagnostics")
	}
	wantMessages := []string{
		"table.schema must reference a schema as schema.<name>",
		"primary_key.columns must be a list of references",
		"Table.columns must not be empty",
		"ForeignKey.columns and ForeignKey.ref_columns must have equal lengths",
		"index.entries must be a list of objects",
		"index entry has unknown key \"bogus\"",
		"Index.entries[0].order must be asc or desc",
	}
	for _, message := range wantMessages {
		if !hasMessage(result.Diagnostics, message) {
			t.Fatalf("missing diagnostic %q in %#v", message, result.Diagnostics)
		}
	}
}

func TestDecodeInvalidColumnsFixture(t *testing.T) {
	result := decodeFixtures(t, "invalid_columns.hcl")
	if len(result.Diagnostics) != 20 {
		t.Fatalf("Diagnostics = %d, want 20", len(result.Diagnostics))
	}
	wantMessages := []string{
		"column.null must be a boolean",
		"column.default must be a string",
		"column block accepts at most one identity block",
		"identity.start must be an integer in range",
		"Column.serial must be small, normal or big",
		"Column cannot set both identity and serial",
		`Table.columns duplicates "id"`,
	}
	for _, message := range wantMessages {
		if !hasMessage(result.Diagnostics, message) {
			t.Fatalf("missing diagnostic %q in %#v", message, result.Diagnostics)
		}
	}
}

func TestValidateObjectsUnknownSchema(t *testing.T) {
	result := decodeFixtures(t, "unknown_schema.hcl")
	if len(result.Diagnostics) != 0 {
		t.Fatalf("DecodeFiles() diagnostics = %#v", result.Diagnostics)
	}
	diagnostics := ValidateObjects(result.Directory.Objects)
	if len(diagnostics) != 4 {
		t.Fatalf("ValidateObjects() = %#v, want 4 diagnostics", diagnostics)
	}
	for _, kind := range []string{"enum", "extension", "sequence", "table"} {
		if !hasMessage(diagnostics, kind+" ") || !hasMessage(diagnostics, `references unknown schema "missing"`) {
			t.Fatalf("missing unknown-schema diagnostic for %s: %#v", kind, diagnostics)
		}
	}
}
