package engine

import (
	"context"

	"github.com/geo-gaussian/bering/pkg/schema"
)

// BlockDecoder registers one engine-owned HCL block kind. The HCL loader
// consults implementations through this contract.
type BlockDecoder interface {
	BlockKind() string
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
