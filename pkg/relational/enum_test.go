package relational

import (
	"errors"
	"testing"
)

func TestEnumTypeValidate(t *testing.T) {
	valid := EnumType{
		Schema: "public", Name: "status",
		Values: []string{"pending", "in progress", "done"}, Comment: "work status",
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	cases := []struct {
		name     string
		enumType EnumType
	}{
		{name: "empty schema", enumType: EnumType{Schema: "", Name: "status", Values: []string{"done"}}},
		{name: "empty name", enumType: EnumType{Schema: "public", Name: "", Values: []string{"done"}}},
		{name: "no values", enumType: EnumType{Schema: "public", Name: "status"}},
		{name: "empty value", enumType: EnumType{Schema: "public", Name: "status", Values: []string{""}}},
		{name: "padded value", enumType: EnumType{Schema: "public", Name: "status", Values: []string{" done"}}},
		{name: "duplicate value", enumType: EnumType{Schema: "public", Name: "status", Values: []string{"done", "done"}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := testCase.enumType.Validate(); !errors.Is(err, ErrInvalidModel) {
				t.Fatalf("Validate() error = %v, want ErrInvalidModel", err)
			}
		})
	}
}
