package relational

import (
	"errors"
	"testing"
)

func validIndex() Index {
	return Index{
		Name:   "users_email_idx",
		Unique: true,
		Method: "gist",
		Entries: []IndexEntry{
			{Column: "geom", OpClass: "gist_geometry_ops_nd", Order: IndexOrderDesc, Nulls: NullsLast},
			{Expression: "lower(name)", Order: IndexOrderAsc, Nulls: NullsFirst},
		},
		Include:   []string{"id"},
		Predicate: "deleted_at is null",
		Comment:   "user lookup index",
	}
}

func TestIndexValidateValid(t *testing.T) {
	index := validIndex()
	if err := index.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if index.EffectiveMethod() != "gist" {
		t.Fatalf("EffectiveMethod() = %q, want gist", index.EffectiveMethod())
	}
	index.Method = ""
	if index.EffectiveMethod() != "btree" {
		t.Fatalf("EffectiveMethod() default = %q, want btree", index.EffectiveMethod())
	}
	if err := index.Validate(); err != nil {
		t.Fatalf("Validate() with default method error = %v", err)
	}
}

func TestIndexValidateInvalid(t *testing.T) {
	mutate := func(change func(*Index)) Index {
		index := validIndex()
		change(&index)
		return index
	}
	cases := []struct {
		name  string
		index Index
	}{
		{name: "empty name", index: mutate(func(i *Index) { i.Name = "" })},
		{name: "invalid method", index: mutate(func(i *Index) { i.Method = " bad method" })},
		{name: "no entries", index: mutate(func(i *Index) { i.Entries = nil })},
		{name: "entry both", index: mutate(func(i *Index) { i.Entries[0].Expression = "lower(geom)" })},
		{name: "entry neither", index: mutate(func(i *Index) { i.Entries[1].Expression = "" })},
		{name: "invalid column", index: mutate(func(i *Index) { i.Entries[0].Column = " geom" })},
		{name: "blank expression", index: mutate(func(i *Index) { i.Entries[1].Expression = "   " })},
		{name: "invalid opclass", index: mutate(func(i *Index) { i.Entries[0].OpClass = "gist ops" })},
		{name: "invalid order", index: mutate(func(i *Index) { i.Entries[0].Order = "sideways" })},
		{name: "invalid nulls", index: mutate(func(i *Index) { i.Entries[0].Nulls = "middle" })},
		{name: "invalid include", index: mutate(func(i *Index) { i.Include = []string{"id", ""} })},
		{name: "blank predicate", index: mutate(func(i *Index) { i.Predicate = "   " })},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := testCase.index.Validate(); !errors.Is(err, ErrInvalidModel) {
				t.Fatalf("Validate() error = %v, want ErrInvalidModel", err)
			}
		})
	}
}
