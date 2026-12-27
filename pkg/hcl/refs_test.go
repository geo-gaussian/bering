package hcl

import (
	"errors"
	"testing"

	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

type refObject struct {
	address schema.Address
	label   string
}

func (o refObject) Address() schema.Address { return o.address }

func mustRefAddress(t *testing.T, kind string, names ...string) schema.Address {
	t.Helper()
	address, err := schema.NewAddress(kind, names...)
	if err != nil {
		t.Fatalf("NewAddress() error = %v", err)
	}
	return address
}

func testTraversal(t *testing.T, expression string) hcl.Traversal {
	t.Helper()
	expr, diagnostics := hclsyntax.ParseExpression([]byte(expression), "ref.hcl", hcl.Pos{Line: 1, Column: 1})
	if diagnostics.HasErrors() {
		t.Fatalf("ParseExpression() error = %v", diagnostics)
	}
	traversals := expr.Variables()
	if len(traversals) == 0 {
		t.Fatalf("expression %q has no traversals", expression)
	}
	return traversals[0]
}

func TestResolverAddResolveAndObjects(t *testing.T) {
	resolver := NewResolver()
	public := refObject{address: mustRefAddress(t, "schema", "public"), label: "public"}
	users := refObject{address: mustRefAddress(t, "table", "users"), label: "users"}
	if err := resolver.Add(users); err != nil {
		t.Fatalf("Add(users) error = %v", err)
	}
	if err := resolver.Add(public); err != nil {
		t.Fatalf("Add(public) error = %v", err)
	}
	if err := resolver.Add(public); !errors.Is(err, ErrDuplicateReference) {
		t.Fatalf("Add(duplicate) error = %v, want ErrDuplicateReference", err)
	}
	if err := resolver.Add(nil); !errors.Is(err, ErrInvalidReference) {
		t.Fatalf("Add(nil) error = %v, want ErrInvalidReference", err)
	}
	if err := resolver.Add(refObject{}); !errors.Is(err, ErrInvalidReference) {
		t.Fatalf("Add(empty) error = %v, want ErrInvalidReference", err)
	}
	got, err := resolver.ResolveAddress(public.address, "schema")
	if err != nil || got.(refObject).label != "public" {
		t.Fatalf("ResolveAddress() = %#v, %v", got, err)
	}
	if _, err := resolver.ResolveAddress(users.address, ""); err != nil {
		t.Fatalf("ResolveAddress(any kind) error = %v", err)
	}
	if _, err := resolver.ResolveAddress(users.address, "schema"); !errors.Is(err, ErrReferenceKind) {
		t.Fatalf("ResolveAddress(kind mismatch) error = %v, want ErrReferenceKind", err)
	}
	if _, err := resolver.ResolveAddress(mustRefAddress(t, "table", "missing"), ""); !errors.Is(err, ErrUnknownReference) {
		t.Fatalf("ResolveAddress(missing) error = %v, want ErrUnknownReference", err)
	}
	if _, err := resolver.ResolveAddress(mustRefAddress(t, "", "users"), ""); !errors.Is(err, ErrInvalidReference) {
		t.Fatalf("ResolveAddress(kindless) error = %v, want ErrInvalidReference", err)
	}
	if got, err := resolver.Resolve("table.users", "table"); err != nil || got.(refObject).label != "users" {
		t.Fatalf("Resolve() = %#v, %v", got, err)
	}
	if _, err := resolver.Resolve("schema..public", ""); !errors.Is(err, ErrInvalidReference) {
		t.Fatalf("Resolve(invalid) error = %v, want ErrInvalidReference", err)
	}
	objects := resolver.Objects()
	if len(objects) != 2 || objects[0].Address().String() != "schema.public" ||
		objects[1].Address().String() != "table.users" {
		t.Fatalf("Objects() = %#v", objects)
	}
}

func TestAddressFromTraversalAndResolveTraversal(t *testing.T) {
	resolver := NewResolver()
	if err := resolver.Add(refObject{address: mustRefAddress(t, "schema", "public"), label: "public"}); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	traversal := testTraversal(t, "schema.public")
	address, err := AddressFromTraversal(traversal)
	if err != nil || address.String() != "schema.public" {
		t.Fatalf("AddressFromTraversal() = %q, %v", address.String(), err)
	}
	object, err := resolver.ResolveTraversal(traversal, "schema")
	if err != nil || object.Address().String() != "schema.public" {
		t.Fatalf("ResolveTraversal() = %#v, %v", object, err)
	}
	if _, err := resolver.ResolveTraversal(
		testTraversal(t, "schema.missing"), "schema",
	); !errors.Is(err, ErrUnknownReference) {
		t.Fatalf("ResolveTraversal(missing) error = %v, want ErrUnknownReference", err)
	}
	if _, err := resolver.ResolveTraversal(nil, "schema"); !errors.Is(err, ErrInvalidReference) {
		t.Fatalf("ResolveTraversal(invalid) error = %v, want ErrInvalidReference", err)
	}
	if _, err := AddressFromTraversal(nil); !errors.Is(err, ErrInvalidReference) {
		t.Fatalf("AddressFromTraversal(empty) error = %v, want ErrInvalidReference", err)
	}
	if _, err := AddressFromTraversal(hcl.Traversal{hcl.TraverseAttr{Name: "x"}}); !errors.Is(err, ErrInvalidReference) {
		t.Fatalf("AddressFromTraversal(non-root) error = %v, want ErrInvalidReference", err)
	}
	if _, err := AddressFromTraversal(testTraversal(t, `schema["public"]`)); !errors.Is(err, ErrInvalidReference) {
		t.Fatalf("AddressFromTraversal(index) error = %v, want ErrInvalidReference", err)
	}
	if _, err := AddressFromTraversal(testTraversal(t, "schema")); !errors.Is(err, ErrInvalidReference) {
		t.Fatalf("AddressFromTraversal(root only) error = %v, want ErrInvalidReference", err)
	}
}
