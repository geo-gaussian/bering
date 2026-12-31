package postgres

import (
	"fmt"

	"github.com/geo-gaussian/bering/pkg/relational"
)

// parsePostgresType parses a PostgreSQL format_type result into the generic
// Bering type model, preserving qualification, modifiers and array dimensions.
func parsePostgresType(formatted string) (relational.TypeRef, error) {
	typeRef, err := relational.ParseType(formatted)
	if err != nil {
		return relational.TypeRef{}, fmt.Errorf("invalid PostgreSQL type %q: %w", formatted, err)
	}
	return typeRef, nil
}

// canonicalPostgresType parses a format_type result and renders its canonical
// Bering type expression.
func canonicalPostgresType(formatted string) (string, error) {
	typeRef, err := parsePostgresType(formatted)
	if err != nil {
		return "", err
	}
	return typeRef.String(), nil
}
