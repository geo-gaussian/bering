package engine

// Capabilities declares truthful engine traits and limitations used by future
// planning and CLI capability checks.
type Capabilities struct {
	Transactional        bool
	Asynchronous         bool
	EventuallyConsistent bool
	RetrySafe            bool
	InspectComplete      bool
	DestructiveChanges   bool
}
