package relational

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateName(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "valid", value: "table_name"},
		{name: "internal space", value: "in progress"},
		{name: "empty", value: "", wantErr: true},
		{name: "leading space", value: " name", wantErr: true},
		{name: "trailing space", value: "name ", wantErr: true},
		{name: "control", value: "na\nme", wantErr: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := validateName("Test.field", testCase.value)
			if testCase.wantErr {
				if !errors.Is(err, ErrInvalidModel) {
					t.Fatalf("validateName() error = %v, want ErrInvalidModel", err)
				}
				if !strings.Contains(err.Error(), "Test.field") {
					t.Fatalf("validateName() error = %q, missing field name", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("validateName() error = %v", err)
			}
		})
	}
}

func TestValidateOptionalToken(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "empty", value: ""},
		{name: "valid", value: "gist_geometry_ops_nd"},
		{name: "leading space", value: " gist", wantErr: true},
		{name: "trailing space", value: "gist ", wantErr: true},
		{name: "internal space", value: "gi st", wantErr: true},
		{name: "control", value: "gi\nst", wantErr: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := validateOptionalToken("Test.token", testCase.value)
			if testCase.wantErr {
				if !errors.Is(err, ErrInvalidModel) {
					t.Fatalf("validateOptionalToken() error = %v, want ErrInvalidModel", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("validateOptionalToken() error = %v", err)
			}
		})
	}
}

func TestValidateOptionalExpression(t *testing.T) {
	if err := validateOptionalExpression("Test.expression", ""); err != nil {
		t.Fatalf("empty expression error = %v", err)
	}
	if err := validateOptionalExpression("Test.expression", "price > 0"); err != nil {
		t.Fatalf("expression error = %v", err)
	}
	if err := validateOptionalExpression("Test.expression", " \t "); !errors.Is(err, ErrInvalidModel) {
		t.Fatalf("blank expression error = %v, want ErrInvalidModel", err)
	}
}
