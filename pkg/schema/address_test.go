package schema

import (
	"errors"
	"reflect"
	"testing"
)

func TestNewAddressAndAccessors(t *testing.T) {
	address, err := NewAddress("table", "public", "users")
	if err != nil {
		t.Fatalf("NewAddress() error = %v", err)
	}
	if address.Kind() != "table" {
		t.Fatalf("Kind() = %q, want table", address.Kind())
	}
	if got, want := address.Names(), []string{"public", "users"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Names() = %v, want %v", got, want)
	}
	if address.String() != "table.public.users" {
		t.Fatalf("String() = %q", address.String())
	}
	if !address.IsKind("table") || address.IsKind("schema") {
		t.Fatal("IsKind returned unexpected result")
	}
	if !address.Equal(address) {
		t.Fatal("Equal() = false for identical addresses")
	}
	names := address.Names()
	names[0] = "changed"
	if address.String() != "table.public.users" {
		t.Fatal("Names() exposed internal slice")
	}
	noKind, err := NewAddress("", "users")
	if err != nil {
		t.Fatalf("NewAddress without kind error = %v", err)
	}
	if noKind.String() != "users" || noKind.Kind() != "" {
		t.Fatalf("address without kind = %q, kind %q", noKind.String(), noKind.Kind())
	}
	if noKind.Equal(address) {
		t.Fatal("address without kind equals address with kind")
	}
	otherNames, _ := NewAddress("table", "public", "accounts")
	if address.Equal(otherNames) {
		t.Fatal("addresses with different names are equal")
	}
	otherKind, _ := NewAddress("schema", "public", "users")
	if address.Equal(otherKind) {
		t.Fatal("addresses with different kinds are equal")
	}
	short, _ := NewAddress("table", "users")
	if address.Equal(short) {
		t.Fatal("addresses with different segment counts are equal")
	}
}

func TestNewAddressValidation(t *testing.T) {
	cases := []struct {
		name  string
		kind  string
		names []string
	}{
		{name: "uppercase kind", kind: "Table", names: []string{"users"}},
		{name: "digit-leading kind", kind: "1table", names: []string{"users"}},
		{name: "invalid kind character", kind: "table$", names: []string{"users"}},
		{name: "no names", kind: "table"},
		{name: "empty name", kind: "table", names: []string{""}},
		{name: "dot name", kind: "table", names: []string{"bad.name"}},
		{name: "space name", kind: "table", names: []string{"bad name"}},
		{name: "control name", kind: "table", names: []string{"bad\tname"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := NewAddress(testCase.kind, testCase.names...); !errors.Is(err, ErrInvalidAddress) {
				t.Fatalf("NewAddress() error = %v, want ErrInvalidAddress", err)
			}
		})
	}
}

func TestParseAddress(t *testing.T) {
	single, err := ParseAddress("users")
	if err != nil {
		t.Fatalf("ParseAddress single error = %v", err)
	}
	if single.Kind() != "" || single.String() != "users" {
		t.Fatalf("ParseAddress single = %q, kind %q", single.String(), single.Kind())
	}
	dotted, err := ParseAddress("schema.public")
	if err != nil {
		t.Fatalf("ParseAddress dotted error = %v", err)
	}
	if dotted.Kind() != "schema" || !reflect.DeepEqual(dotted.Names(), []string{"public"}) {
		t.Fatalf("ParseAddress dotted = %q, kind %q", dotted.String(), dotted.Kind())
	}
	if _, err := ParseAddress(""); !errors.Is(err, ErrInvalidAddress) {
		t.Fatalf("ParseAddress empty error = %v, want ErrInvalidAddress", err)
	}
	if _, err := ParseAddress("schema..public"); !errors.Is(err, ErrInvalidAddress) {
		t.Fatalf("ParseAddress invalid error = %v, want ErrInvalidAddress", err)
	}
}
