package schema

import (
	"errors"
	"fmt"
	"sort"
)

var (
	// ErrDuplicateObject reports an object added with an already-used address.
	ErrDuplicateObject = errors.New("duplicate schema object")
	// ErrInvalidObject reports a nil or address-less object.
	ErrInvalidObject = errors.New("invalid schema object")
)

// Object is any named schema object with a stable address.
type Object interface {
	Address() Address
}

// SchemaDirectory is the evaluated unit for a schema directory: loaded files,
// variables, locals and the object graph. It is never persisted.
type SchemaDirectory struct {
	Files     []string
	Variables map[string]any
	Locals    map[string]any
	Objects   []Object
}

// AddObject appends an object, rejecting nil, address-less and duplicate
// objects.
func (d *SchemaDirectory) AddObject(object Object) error {
	if err := addObject(&d.Objects, object); err != nil {
		return err
	}
	return nil
}

// Find returns the object with the exact address, if present.
func (d SchemaDirectory) Find(address Address) (Object, bool) {
	return findObject(d.Objects, address)
}

// SortedObjects returns a copy of the objects ordered by address string.
func (d SchemaDirectory) SortedObjects() []Object {
	objects := append([]Object(nil), d.Objects...)
	sort.SliceStable(objects, func(i, j int) bool {
		return objects[i].Address().String() < objects[j].Address().String()
	})
	return objects
}

// Database is the inspection root containing schema containers.
type Database struct {
	Schemas []Object
}

// AddSchema appends a schema object with the same validation as AddObject.
func (d *Database) AddSchema(object Object) error {
	if err := addObject(&d.Schemas, object); err != nil {
		return err
	}
	return nil
}

// FindSchema returns the schema object with the exact address, if present.
func (d Database) FindSchema(address Address) (Object, bool) {
	return findObject(d.Schemas, address)
}

func addObject(objects *[]Object, object Object) error {
	if object == nil {
		return fmt.Errorf("%w: nil object", ErrInvalidObject)
	}
	address := object.Address()
	if address.String() == "" {
		return fmt.Errorf("%w: object has no address", ErrInvalidObject)
	}
	for _, existing := range *objects {
		if existing != nil && existing.Address().Equal(address) {
			return fmt.Errorf("%w: %s", ErrDuplicateObject, address.String())
		}
	}
	*objects = append(*objects, object)
	return nil
}

func findObject(objects []Object, address Address) (Object, bool) {
	for _, object := range objects {
		if object != nil && object.Address().Equal(address) {
			return object, true
		}
	}
	return nil, false
}
