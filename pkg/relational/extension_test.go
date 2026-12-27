package relational

import (
	"errors"
	"testing"
)

func TestExtensionValidate(t *testing.T) {
	valid := Extension{Schema: "public", Name: "postgis", Version: "3.5.0", Comment: "spatial"}
	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	withoutVersion := Extension{Schema: "public", Name: "postgis"}
	if err := withoutVersion.Validate(); err != nil {
		t.Fatalf("Validate() without version error = %v", err)
	}
	cases := []struct {
		name      string
		extension Extension
	}{
		{name: "empty schema", extension: Extension{Schema: "", Name: "postgis"}},
		{name: "empty name", extension: Extension{Schema: "public", Name: ""}},
		{name: "invalid version", extension: Extension{Schema: "public", Name: "postgis", Version: "3.5 beta"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := testCase.extension.Validate(); !errors.Is(err, ErrInvalidModel) {
				t.Fatalf("Validate() error = %v, want ErrInvalidModel", err)
			}
		})
	}
}
