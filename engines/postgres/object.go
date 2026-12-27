package postgres

import (
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
)

// Object is a decoded PostgreSQL model object with its stable address and
// source range.
type Object struct {
	Addr  schema.Address
	Value any
	Range hcl.Range
}

// Address returns the object's stable schema address.
func (o Object) Address() schema.Address {
	return o.Addr
}

func newObject(address schema.Address, value any, sourceRange hcl.Range) Object {
	return Object{Addr: address, Value: value, Range: sourceRange}
}
