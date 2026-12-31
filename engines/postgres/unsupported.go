package postgres

import (
	"context"
	_ "embed"
	"errors"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
)

// ErrUnsupportedObjects reports inspection blocked by unsupported managed
// PostgreSQL objects.
var ErrUnsupportedObjects = errors.New("unsupported PostgreSQL objects")

// UnsupportedObject names one object that prevents safe inspection.
type UnsupportedObject struct {
	Kind string
	Name string
}

// String renders one unsupported object description.
func (object UnsupportedObject) String() string {
	return object.Kind + " " + object.Name
}

// UnsupportedObjectsError lists every unsupported managed object found during
// inspection.
type UnsupportedObjectsError struct {
	Objects []UnsupportedObject
}

// Error renders the complete unsupported object list.
func (err *UnsupportedObjectsError) Error() string {
	items := make([]string, len(err.Objects))
	for index, object := range err.Objects {
		items[index] = object.String()
	}
	return ErrUnsupportedObjects.Error() + ": " + strings.Join(items, "; ")
}

// Unwrap reports ErrUnsupportedObjects for errors.Is checks.
func (err *UnsupportedObjectsError) Unwrap() error {
	return ErrUnsupportedObjects
}

//go:embed queries/unsupported_relations.sql
var catalogUnsupportedRelationsQuery string

//go:embed queries/unsupported_triggers.sql
var catalogUnsupportedTriggersQuery string

//go:embed queries/unsupported_event_triggers.sql
var catalogUnsupportedEventTriggersQuery string

//go:embed queries/unsupported_policies.sql
var catalogUnsupportedPoliciesQuery string

//go:embed queries/unsupported_routines.sql
var catalogUnsupportedRoutinesQuery string

//go:embed queries/unsupported_types.sql
var catalogUnsupportedTypesQuery string

type unsupportedRelationRow struct {
	Schema string
	Name   string
	Kind   string
}

type unsupportedTriggerRow struct {
	Schema string
	Table  string
	Name   string
}

type unsupportedNameRow struct {
	Name string
}

type unsupportedPolicyRow struct {
	Schema string
	Table  string
	Name   string
}

type unsupportedRoutineRow struct {
	Schema    string
	Name      string
	Kind      string
	Arguments string
}

type unsupportedTypeRow struct {
	Schema string
	Name   string
	Kind   string
}

func inspectUnsupported(ctx context.Context, session catalogSession) error {
	var objects []UnsupportedObject
	relations, err := queryCatalogRows(
		ctx, session, "unsupported relations", catalogUnsupportedRelationsQuery,
		scanUnsupportedRelation,
	)
	if err != nil {
		return err
	}
	for _, row := range relations {
		objects = append(objects, UnsupportedObject{
			Kind: row.Kind, Name: row.Schema + "." + row.Name,
		})
	}
	triggers, err := queryCatalogRows(
		ctx, session, "unsupported triggers", catalogUnsupportedTriggersQuery,
		scanUnsupportedTrigger,
	)
	if err != nil {
		return err
	}
	for _, row := range triggers {
		objects = append(objects, UnsupportedObject{
			Kind: "trigger", Name: row.Schema + "." + row.Table + "." + row.Name,
		})
	}
	eventTriggers, err := queryCatalogRows(
		ctx, session, "unsupported event triggers", catalogUnsupportedEventTriggersQuery,
		scanUnsupportedName,
	)
	if err != nil {
		return err
	}
	for _, row := range eventTriggers {
		objects = append(objects, UnsupportedObject{Kind: "event trigger", Name: row.Name})
	}
	policies, err := queryCatalogRows(
		ctx, session, "unsupported policies", catalogUnsupportedPoliciesQuery,
		scanUnsupportedPolicy,
	)
	if err != nil {
		return err
	}
	for _, row := range policies {
		objects = append(objects, UnsupportedObject{
			Kind: "policy", Name: row.Schema + "." + row.Table + "." + row.Name,
		})
	}
	routines, err := queryCatalogRows(
		ctx, session, "unsupported routines", catalogUnsupportedRoutinesQuery,
		scanUnsupportedRoutine,
	)
	if err != nil {
		return err
	}
	for _, row := range routines {
		objects = append(objects, UnsupportedObject{
			Kind: row.Kind, Name: row.Schema + "." + row.Name + "(" + row.Arguments + ")",
		})
	}
	types, err := queryCatalogRows(
		ctx, session, "unsupported types", catalogUnsupportedTypesQuery,
		scanUnsupportedType,
	)
	if err != nil {
		return err
	}
	for _, row := range types {
		objects = append(objects, UnsupportedObject{
			Kind: row.Kind, Name: row.Schema + "." + row.Name,
		})
	}
	if len(objects) == 0 {
		return nil
	}
	sort.Slice(objects, func(left, right int) bool {
		return objects[left].String() < objects[right].String()
	})
	return &UnsupportedObjectsError{Objects: objects}
}

func scanUnsupportedRelation(rows pgx.Rows) (unsupportedRelationRow, error) {
	var row unsupportedRelationRow
	if err := rows.Scan(&row.Schema, &row.Name, &row.Kind); err != nil {
		return row, err
	}
	return row, nil
}

func scanUnsupportedTrigger(rows pgx.Rows) (unsupportedTriggerRow, error) {
	var row unsupportedTriggerRow
	if err := rows.Scan(&row.Schema, &row.Table, &row.Name); err != nil {
		return row, err
	}
	return row, nil
}

func scanUnsupportedName(rows pgx.Rows) (unsupportedNameRow, error) {
	var row unsupportedNameRow
	if err := rows.Scan(&row.Name); err != nil {
		return row, err
	}
	return row, nil
}

func scanUnsupportedPolicy(rows pgx.Rows) (unsupportedPolicyRow, error) {
	var row unsupportedPolicyRow
	if err := rows.Scan(&row.Schema, &row.Table, &row.Name); err != nil {
		return row, err
	}
	return row, nil
}

func scanUnsupportedRoutine(rows pgx.Rows) (unsupportedRoutineRow, error) {
	var row unsupportedRoutineRow
	if err := rows.Scan(&row.Schema, &row.Name, &row.Kind, &row.Arguments); err != nil {
		return row, err
	}
	return row, nil
}

func scanUnsupportedType(rows pgx.Rows) (unsupportedTypeRow, error) {
	var row unsupportedTypeRow
	if err := rows.Scan(&row.Schema, &row.Name, &row.Kind); err != nil {
		return row, err
	}
	return row, nil
}
