package schema

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// ErrInvalidAddress reports a malformed schema object address.
var ErrInvalidAddress = errors.New("invalid schema address")

// Address is a stable, deterministic reference to a schema object. It consists
// of an optional lowercase kind prefix followed by one or more name segments.
type Address struct {
	kind  string
	names []string
}

// NewAddress builds an address from an optional kind and one or more names.
func NewAddress(kind string, names ...string) (Address, error) {
	if kind != "" && !validKind(kind) {
		return Address{}, fmt.Errorf("%w: invalid kind %q", ErrInvalidAddress, kind)
	}
	if len(names) == 0 {
		return Address{}, fmt.Errorf("%w: at least one name is required", ErrInvalidAddress)
	}
	for _, name := range names {
		if !validName(name) {
			return Address{}, fmt.Errorf("%w: invalid name %q", ErrInvalidAddress, name)
		}
	}
	return Address{kind: kind, names: append([]string(nil), names...)}, nil
}

// ParseAddress parses a dotted address such as schema.public or table.users.
// A single segment is treated as a name without a kind prefix; two or more
// segments use the first segment as the kind.
func ParseAddress(raw string) (Address, error) {
	if raw == "" {
		return Address{}, fmt.Errorf("%w: empty address", ErrInvalidAddress)
	}
	parts := strings.Split(raw, ".")
	if len(parts) == 1 {
		return NewAddress("", parts[0])
	}
	return NewAddress(parts[0], parts[1:]...)
}

// Kind returns the address kind, or an empty string when no kind is present.
func (a Address) Kind() string {
	return a.kind
}

// Names returns a copy of the address name segments.
func (a Address) Names() []string {
	return append([]string(nil), a.names...)
}

// String renders the address deterministically with dot separators.
func (a Address) String() string {
	joined := strings.Join(a.names, ".")
	if a.kind == "" {
		return joined
	}
	return a.kind + "." + joined
}

// IsKind reports whether the address has the given kind prefix.
func (a Address) IsKind(kind string) bool {
	return a.kind == kind
}

// Equal reports whether two addresses have identical kinds and name segments.
func (a Address) Equal(other Address) bool {
	if a.kind != other.kind || len(a.names) != len(other.names) {
		return false
	}
	for i := range a.names {
		if a.names[i] != other.names[i] {
			return false
		}
	}
	return true
}

func validKind(kind string) bool {
	for i, r := range kind {
		if i == 0 {
			if r < 'a' || r > 'z' {
				return false
			}
			continue
		}
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' && r != '-' {
			return false
		}
	}
	return true
}

func validName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if r == '.' || unicode.IsSpace(r) || unicode.IsControl(r) {
			return false
		}
	}
	return true
}
