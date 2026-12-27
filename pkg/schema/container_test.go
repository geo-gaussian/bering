package schema

import (
	"errors"
	"testing"
)

type testObject struct {
	address Address
	label   string
}

func (o testObject) Address() Address { return o.address }

func mustAddress(t *testing.T, kind string, names ...string) Address {
	t.Helper()
	address, err := NewAddress(kind, names...)
	if err != nil {
		t.Fatalf("NewAddress() error = %v", err)
	}
	return address
}

func TestSchemaDirectoryAddFindAndSort(t *testing.T) {
	directory := SchemaDirectory{}
	users := testObject{address: mustAddress(t, "table", "users"), label: "users"}
	accounts := testObject{address: mustAddress(t, "table", "accounts"), label: "accounts"}
	if err := directory.AddObject(users); err != nil {
		t.Fatalf("AddObject(users) error = %v", err)
	}
	if err := directory.AddObject(accounts); err != nil {
		t.Fatalf("AddObject(accounts) error = %v", err)
	}
	if err := directory.AddObject(users); !errors.Is(err, ErrDuplicateObject) {
		t.Fatalf("AddObject(duplicate) error = %v, want ErrDuplicateObject", err)
	}
	if err := directory.AddObject(nil); !errors.Is(err, ErrInvalidObject) {
		t.Fatalf("AddObject(nil) error = %v, want ErrInvalidObject", err)
	}
	if err := directory.AddObject(testObject{}); !errors.Is(err, ErrInvalidObject) {
		t.Fatalf("AddObject(empty address) error = %v, want ErrInvalidObject", err)
	}
	found, ok := directory.Find(users.address)
	if !ok || found.(testObject).label != users.label {
		t.Fatalf("Find(users) = %#v, %v", found, ok)
	}
	if _, ok := directory.Find(mustAddress(t, "table", "missing")); ok {
		t.Fatal("Find(missing) unexpectedly found an object")
	}
	sorted := directory.SortedObjects()
	if len(sorted) != 2 || sorted[0].Address().String() != "table.accounts" ||
		sorted[1].Address().String() != "table.users" {
		t.Fatalf("SortedObjects() = %#v", sorted)
	}
	directory.Objects = append([]Object{nil}, directory.Objects...)
	if _, ok := directory.Find(accounts.address); !ok {
		t.Fatal("Find() with nil entry failed")
	}
	if err := directory.AddObject(testObject{address: mustAddress(t, "table", "orders")}); err != nil {
		t.Fatalf("AddObject() with nil entry error = %v", err)
	}
}

func TestDatabaseAddFind(t *testing.T) {
	database := &Database{}
	public := testObject{address: mustAddress(t, "schema", "public"), label: "public"}
	if err := database.AddSchema(public); err != nil {
		t.Fatalf("AddSchema() error = %v", err)
	}
	if err := database.AddSchema(public); !errors.Is(err, ErrDuplicateObject) {
		t.Fatalf("AddSchema(duplicate) error = %v, want ErrDuplicateObject", err)
	}
	if err := database.AddSchema(nil); !errors.Is(err, ErrInvalidObject) {
		t.Fatalf("AddSchema(nil) error = %v, want ErrInvalidObject", err)
	}
	found, ok := database.FindSchema(public.address)
	if !ok || found.(testObject).label != public.label {
		t.Fatalf("FindSchema() = %#v, %v", found, ok)
	}
	if _, ok := database.FindSchema(mustAddress(t, "schema", "other")); ok {
		t.Fatal("FindSchema(other) unexpectedly found a schema")
	}
	database.Schemas = append([]Object{nil}, database.Schemas...)
	if _, ok := database.FindSchema(public.address); !ok {
		t.Fatal("FindSchema() with nil entry failed")
	}
}
