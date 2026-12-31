package engine

import (
	"context"
	"errors"
	"fmt"

	"github.com/geo-gaussian/bering/pkg/schema"
)

// BlockDecoder registers one engine-owned HCL block kind. The HCL loader
// consults implementations through this contract.
type BlockDecoder interface {
	BlockKind() string
}

// SchemaValidator validates decoded objects owned by an engine.
type SchemaValidator interface {
	ValidateDirectory(directory *schema.SchemaDirectory) []schema.Diagnostic
}

// DatabaseRenderer renders an inspected database into canonical schema bytes.
type DatabaseRenderer interface {
	RenderDatabase(database schema.Database) ([]byte, error)
}

// InspectRequest carries the target connection URL for inspection.
type InspectRequest struct {
	URL string
}

// Change is one reviewable schema difference produced by a Differ.
type Change interface {
	Summary() string
	Destructive() bool
}

// Operation is one ordered plan operation produced by a Planner.
type Operation interface {
	Summary() string
}

// ApplyResult reports counts from applying a plan.
type ApplyResult struct {
	Applied int
	Skipped int
}

// Inspector reads live engine state into an engine-neutral database model.
type Inspector interface {
	Inspect(ctx context.Context, request InspectRequest) (schema.Database, error)
}

// Differ compares current and desired database state into reviewable changes.
type Differ interface {
	Diff(ctx context.Context, current, desired schema.Database) ([]Change, error)
}

// Planner turns changes into ordered engine operations.
type Planner interface {
	Plan(ctx context.Context, changes []Change) ([]Operation, error)
}

// Applier executes ordered engine operations.
type Applier interface {
	Apply(ctx context.Context, operations []Operation) (ApplyResult, error)
}

// ErrUnsupportedOperation reports an operation the engine does not implement.
var ErrUnsupportedOperation = errors.New("unsupported engine operation")

func unsupportedOperation(descriptor EngineDescriptor, operation string) error {
	return fmt.Errorf("%w: engine %q does not support %s", ErrUnsupportedOperation, descriptor.Name, operation)
}

// Inspect dispatches inspection or returns an unsupported-operation error.
func (d EngineDescriptor) Inspect(ctx context.Context, request InspectRequest) (schema.Database, error) {
	if d.Inspector == nil {
		return schema.Database{}, unsupportedOperation(d, "inspection")
	}
	return d.Inspector.Inspect(ctx, request)
}

// Diff dispatches diffing or returns an unsupported-operation error.
func (d EngineDescriptor) Diff(ctx context.Context, current, desired schema.Database) ([]Change, error) {
	if d.Differ == nil {
		return nil, unsupportedOperation(d, "diff")
	}
	return d.Differ.Diff(ctx, current, desired)
}

// Plan dispatches planning or returns an unsupported-operation error.
func (d EngineDescriptor) Plan(ctx context.Context, changes []Change) ([]Operation, error) {
	if d.Planner == nil {
		return nil, unsupportedOperation(d, "plan")
	}
	return d.Planner.Plan(ctx, changes)
}

// Apply dispatches application or returns an unsupported-operation error.
func (d EngineDescriptor) Apply(ctx context.Context, operations []Operation) (ApplyResult, error) {
	if d.Applier == nil {
		return ApplyResult{}, unsupportedOperation(d, "apply")
	}
	return d.Applier.Apply(ctx, operations)
}

// RenderDatabase dispatches inspection rendering or returns an
// unsupported-operation error.
func (d EngineDescriptor) RenderDatabase(database schema.Database) ([]byte, error) {
	if d.Renderer == nil {
		return nil, unsupportedOperation(d, "database rendering")
	}
	return d.Renderer.RenderDatabase(database)
}

// ValidateDirectory dispatches schema validation when the engine provides a
// validator and otherwise returns no diagnostics.
func (d EngineDescriptor) ValidateDirectory(directory *schema.SchemaDirectory) []schema.Diagnostic {
	if d.Validator == nil {
		return nil
	}
	return d.Validator.ValidateDirectory(directory)
}
