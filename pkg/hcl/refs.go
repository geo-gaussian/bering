package hcl

import (
	"errors"
	"fmt"
	"sort"

	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
)

var (
	// ErrUnknownReference reports a reference with no matching object.
	ErrUnknownReference = errors.New("unknown schema reference")
	// ErrReferenceKind reports a reference whose kind does not match the expected kind.
	ErrReferenceKind = errors.New("reference kind mismatch")
	// ErrDuplicateReference reports two objects sharing one address.
	ErrDuplicateReference = errors.New("duplicate schema reference")
	// ErrInvalidReference reports a malformed reference or traversal.
	ErrInvalidReference = errors.New("invalid schema reference")
)

// Resolver indexes decoded objects by address and resolves cross-file
// references against them.
type Resolver struct {
	objects map[string]schema.Object
}

// NewResolver creates an empty object resolver.
func NewResolver() *Resolver {
	return &Resolver{objects: make(map[string]schema.Object)}
}

// Add registers an object by its address, rejecting invalid and duplicate
// addresses.
func (r *Resolver) Add(object schema.Object) error {
	if object == nil || object.Address().String() == "" {
		return fmt.Errorf("%w: object has no address", ErrInvalidReference)
	}
	address := object.Address().String()
	if _, duplicate := r.objects[address]; duplicate {
		return fmt.Errorf("%w: %s", ErrDuplicateReference, address)
	}
	r.objects[address] = object
	return nil
}

// ResolveAddress resolves an address and optionally checks its kind.
func (r *Resolver) ResolveAddress(address schema.Address, expectedKind string) (schema.Object, error) {
	if address.Kind() == "" {
		return nil, fmt.Errorf("%w: %q has no kind", ErrInvalidReference, address.String())
	}
	object, ok := r.objects[address.String()]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownReference, address.String())
	}
	if expectedKind != "" && address.Kind() != expectedKind {
		return nil, fmt.Errorf(
			"%w: %s has kind %q, want %q",
			ErrReferenceKind, address.String(), address.Kind(), expectedKind,
		)
	}
	return object, nil
}

// Resolve parses a dotted reference string and resolves it with an optional
// expected kind.
func (r *Resolver) Resolve(raw, expectedKind string) (schema.Object, error) {
	address, err := schema.ParseAddress(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidReference, err)
	}
	return r.ResolveAddress(address, expectedKind)
}

// ResolveTraversal converts an HCL traversal into an address and resolves it.
func (r *Resolver) ResolveTraversal(traversal hcl.Traversal, expectedKind string) (schema.Object, error) {
	address, err := AddressFromTraversal(traversal)
	if err != nil {
		return nil, err
	}
	return r.ResolveAddress(address, expectedKind)
}

// Objects returns registered objects sorted by address string.
func (r *Resolver) Objects() []schema.Object {
	addresses := make([]string, 0, len(r.objects))
	for address := range r.objects {
		addresses = append(addresses, address)
	}
	sort.Strings(addresses)
	objects := make([]schema.Object, 0, len(addresses))
	for _, address := range addresses {
		objects = append(objects, r.objects[address])
	}
	return objects
}

// AddressFromTraversal converts a dotted HCL traversal such as schema.public
// into a schema address.
func AddressFromTraversal(traversal hcl.Traversal) (schema.Address, error) {
	if len(traversal) == 0 {
		return schema.Address{}, fmt.Errorf("%w: empty traversal", ErrInvalidReference)
	}
	root, ok := traversal[0].(hcl.TraverseRoot)
	if !ok {
		return schema.Address{}, fmt.Errorf("%w: traversal must start with an identifier", ErrInvalidReference)
	}
	names := make([]string, 0, len(traversal)-1)
	for _, step := range traversal[1:] {
		attribute, ok := step.(hcl.TraverseAttr)
		if !ok {
			return schema.Address{}, fmt.Errorf("%w: reference must use dotted attribute names", ErrInvalidReference)
		}
		names = append(names, attribute.Name)
	}
	address, err := schema.NewAddress(root.Name, names...)
	if err != nil {
		return schema.Address{}, fmt.Errorf("%w: %v", ErrInvalidReference, err)
	}
	return address, nil
}
