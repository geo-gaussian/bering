package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/geo-gaussian/bering/pkg/schema"
)

type unsupportedFixture struct {
	Relations []struct {
		Schema string `json:"schema"`
		Name   string `json:"name"`
		Kind   string `json:"kind"`
	} `json:"relations"`
	Triggers []struct {
		Schema string `json:"schema"`
		Table  string `json:"table"`
		Name   string `json:"name"`
	} `json:"triggers"`
	EventTriggers []struct {
		Name string `json:"name"`
	} `json:"event_triggers"`
	Policies []struct {
		Schema string `json:"schema"`
		Table  string `json:"table"`
		Name   string `json:"name"`
	} `json:"policies"`
	Routines []struct {
		Schema    string `json:"schema"`
		Name      string `json:"name"`
		Kind      string `json:"kind"`
		Arguments string `json:"arguments"`
	} `json:"routines"`
	Types []struct {
		Schema string `json:"schema"`
		Name   string `json:"name"`
		Kind   string `json:"kind"`
	} `json:"types"`
}

func loadUnsupportedFixture(t *testing.T) unsupportedFixture {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "catalog", "unsupported.json"))
	if err != nil {
		t.Fatalf("read unsupported fixture: %v", err)
	}
	var fixture unsupportedFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatalf("decode unsupported fixture: %v", err)
	}
	return fixture
}

func unsupportedFixtureSession(fixture unsupportedFixture) *fakeCatalogSession {
	relations := make([][]any, len(fixture.Relations))
	for index, row := range fixture.Relations {
		relations[index] = []any{row.Schema, row.Name, row.Kind}
	}
	triggers := make([][]any, len(fixture.Triggers))
	for index, row := range fixture.Triggers {
		triggers[index] = []any{row.Schema, row.Table, row.Name}
	}
	eventTriggers := make([][]any, len(fixture.EventTriggers))
	for index, row := range fixture.EventTriggers {
		eventTriggers[index] = []any{row.Name}
	}
	policies := make([][]any, len(fixture.Policies))
	for index, row := range fixture.Policies {
		policies[index] = []any{row.Schema, row.Table, row.Name}
	}
	routines := make([][]any, len(fixture.Routines))
	for index, row := range fixture.Routines {
		routines[index] = []any{row.Schema, row.Name, row.Kind, row.Arguments}
	}
	types := make([][]any, len(fixture.Types))
	for index, row := range fixture.Types {
		types[index] = []any{row.Schema, row.Name, row.Kind}
	}
	return &fakeCatalogSession{responses: map[string]fakeCatalogResult{
		catalogUnsupportedRelationsQuery:     {rows: &fakeRows{rows: relations}},
		catalogUnsupportedTriggersQuery:      {rows: &fakeRows{rows: triggers}},
		catalogUnsupportedEventTriggersQuery: {rows: &fakeRows{rows: eventTriggers}},
		catalogUnsupportedPoliciesQuery:      {rows: &fakeRows{rows: policies}},
		catalogUnsupportedRoutinesQuery:      {rows: &fakeRows{rows: routines}},
		catalogUnsupportedTypesQuery:         {rows: &fakeRows{rows: types}},
	}}
}

func expectedUnsupportedObjects() []UnsupportedObject {
	return []UnsupportedObject{
		{Kind: "aggregate", Name: "public.agg(integer)"},
		{Kind: "composite type", Name: "public.address"},
		{Kind: "domain", Name: "public.email_domain"},
		{Kind: "event trigger", Name: "ddl_audit"},
		{Kind: "foreign table", Name: "public.remote_accounts"},
		{Kind: "function", Name: "public.do_something(integer, text)"},
		{Kind: "materialised view", Name: "public.sales_summary"},
		{Kind: "multirange type", Name: "public.period_multirange"},
		{Kind: "partition", Name: "public.events_2024"},
		{Kind: "partitioned table", Name: "public.events"},
		{Kind: "policy", Name: "public.locked_table.tenant_policy"},
		{Kind: "procedure", Name: "public.refresh_totals()"},
		{Kind: "range type", Name: "public.period_range"},
		{Kind: "relation", Name: "public.weird_relation"},
		{Kind: "row-level security table", Name: "public.locked_table"},
		{Kind: "trigger", Name: "public.users.users_audit"},
		{Kind: "view", Name: "public.active_users"},
	}
}

func TestInspectUnsupportedFixture(t *testing.T) {
	fixture := loadUnsupportedFixture(t)
	session := unsupportedFixtureSession(fixture)
	err := inspectUnsupported(context.Background(), session)
	if !errors.Is(err, ErrUnsupportedObjects) {
		t.Fatalf("inspectUnsupported() error = %v, want ErrUnsupportedObjects", err)
	}
	var unsupported *UnsupportedObjectsError
	if !errors.As(err, &unsupported) {
		t.Fatalf("inspectUnsupported() error = %T, want *UnsupportedObjectsError", err)
	}
	expected := expectedUnsupportedObjects()
	if !reflect.DeepEqual(unsupported.Objects, expected) {
		t.Fatalf("unsupported objects = %#v\nwant %#v", unsupported.Objects, expected)
	}
	items := make([]string, len(expected))
	for index, object := range expected {
		items[index] = object.String()
	}
	wantMessage := ErrUnsupportedObjects.Error() + ": " + strings.Join(items, "; ")
	if err.Error() != wantMessage {
		t.Fatalf("error = %q, want %q", err.Error(), wantMessage)
	}
}

func TestInspectUnsupportedNone(t *testing.T) {
	if err := inspectUnsupported(context.Background(), &fakeCatalogSession{}); err != nil {
		t.Fatalf("inspectUnsupported() error = %v", err)
	}
}

func TestInspectUnsupportedQueryErrors(t *testing.T) {
	subjects := []struct {
		name  string
		query string
	}{
		{name: "unsupported relations", query: catalogUnsupportedRelationsQuery},
		{name: "unsupported triggers", query: catalogUnsupportedTriggersQuery},
		{name: "unsupported event triggers", query: catalogUnsupportedEventTriggersQuery},
		{name: "unsupported policies", query: catalogUnsupportedPoliciesQuery},
		{name: "unsupported routines", query: catalogUnsupportedRoutinesQuery},
		{name: "unsupported types", query: catalogUnsupportedTypesQuery},
	}
	modes := []struct {
		name   string
		result func() fakeCatalogResult
	}{
		{name: "query", result: func() fakeCatalogResult {
			return fakeCatalogResult{err: errors.New("query failed")}
		}},
		{name: "scan", result: func() fakeCatalogResult {
			return fakeCatalogResult{rows: &fakeRows{
				rows: [][]any{{"x"}}, scanErr: errors.New("scan failed"),
			}}
		}},
		{name: "rows", result: func() fakeCatalogResult {
			return fakeCatalogResult{rows: &fakeRows{err: errors.New("rows failed")}}
		}},
	}
	for _, subject := range subjects {
		for _, mode := range modes {
			t.Run(subject.name+"/"+mode.name, func(t *testing.T) {
				session := &fakeCatalogSession{responses: map[string]fakeCatalogResult{
					subject.query: mode.result(),
				}}
				err := inspectUnsupported(context.Background(), session)
				if err == nil || !strings.Contains(err.Error(), "inspect "+subject.name) {
					t.Fatalf("inspectUnsupported() error = %v", err)
				}
			})
		}
	}
}

func TestInspectCatalogRejectsUnsupportedObjects(t *testing.T) {
	fixture := loadUnsupportedFixture(t)
	session := unsupportedFixtureSession(fixture)
	var database schema.Database
	err := inspectCatalog(context.Background(), session, &database)
	if !errors.Is(err, ErrUnsupportedObjects) {
		t.Fatalf("inspectCatalog() error = %v, want ErrUnsupportedObjects", err)
	}
	if len(database.Schemas) != 0 {
		t.Fatalf("inspectCatalog() populated schemas despite unsupported objects: %#v", database.Schemas)
	}
}
