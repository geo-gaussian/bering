package relational

import (
	"errors"
	"testing"
)

func int64Ptr(value int64) *int64 { return &value }

func validSequence() Sequence {
	return Sequence{
		Schema:    "public",
		Name:      "users_id_seq",
		DataType:  "bigint",
		Start:     int64Ptr(1),
		Increment: int64Ptr(1),
		MinValue:  int64Ptr(1),
		MaxValue:  int64Ptr(1000),
		Cache:     int64Ptr(10),
		Cycle:     true,
		OwnedBy:   &SequenceOwner{Schema: "public", Table: "users", Column: "id"},
		Comment:   "user id sequence",
	}
}

func TestSequenceValidateValidAndDefaults(t *testing.T) {
	sequence := validSequence()
	if err := sequence.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if sequence.EffectiveDataType() != "bigint" {
		t.Fatalf("EffectiveDataType() = %q, want bigint", sequence.EffectiveDataType())
	}
	defaults := Sequence{Schema: "public", Name: "counter"}
	if defaults.EffectiveDataType() != "bigint" {
		t.Fatalf("EffectiveDataType() default = %q, want bigint", defaults.EffectiveDataType())
	}
	if err := defaults.Validate(); err != nil {
		t.Fatalf("Validate() defaults error = %v", err)
	}
	explicit := Sequence{Schema: "public", Name: "counter", DataType: "integer", Increment: int64Ptr(-1)}
	if explicit.EffectiveDataType() != "integer" {
		t.Fatalf("EffectiveDataType() explicit = %q, want integer", explicit.EffectiveDataType())
	}
	if err := explicit.Validate(); err != nil {
		t.Fatalf("Validate() negative increment error = %v", err)
	}
}

func TestSequenceValidateInvalid(t *testing.T) {
	mutate := func(change func(*Sequence)) Sequence {
		sequence := validSequence()
		change(&sequence)
		return sequence
	}
	cases := []struct {
		name     string
		sequence Sequence
	}{
		{name: "empty schema", sequence: mutate(func(s *Sequence) { s.Schema = "" })},
		{name: "empty name", sequence: mutate(func(s *Sequence) { s.Name = "" })},
		{name: "invalid data type", sequence: mutate(func(s *Sequence) { s.DataType = "big int" })},
		{name: "zero increment", sequence: mutate(func(s *Sequence) { s.Increment = int64Ptr(0) })},
		{name: "zero cache", sequence: mutate(func(s *Sequence) { s.Cache = int64Ptr(0) })},
		{name: "negative cache", sequence: mutate(func(s *Sequence) { s.Cache = int64Ptr(-1) })},
		{name: "equal min max", sequence: mutate(func(s *Sequence) { s.MaxValue = int64Ptr(1) })},
		{name: "reversed min max", sequence: mutate(func(s *Sequence) { s.MinValue = int64Ptr(2000) })},
		{name: "start below min", sequence: mutate(func(s *Sequence) { s.Start = int64Ptr(0) })},
		{name: "start above max", sequence: mutate(func(s *Sequence) { s.Start = int64Ptr(2000) })},
		{name: "owner schema", sequence: mutate(func(s *Sequence) { s.OwnedBy.Schema = "" })},
		{name: "owner table", sequence: mutate(func(s *Sequence) { s.OwnedBy.Table = "" })},
		{name: "owner column", sequence: mutate(func(s *Sequence) { s.OwnedBy.Column = "" })},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := testCase.sequence.Validate(); !errors.Is(err, ErrInvalidModel) {
				t.Fatalf("Validate() error = %v, want ErrInvalidModel", err)
			}
		})
	}
}
