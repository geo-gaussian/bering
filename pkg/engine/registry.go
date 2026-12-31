package engine

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"unicode"
)

var (
	// ErrInvalidEngine reports a malformed engine descriptor.
	ErrInvalidEngine = errors.New("invalid engine descriptor")
	// ErrDuplicateEngine reports an engine name that is already registered.
	ErrDuplicateEngine = errors.New("duplicate engine")
	// ErrDuplicateScheme reports a URL scheme already claimed by another engine.
	ErrDuplicateScheme = errors.New("duplicate engine scheme")
	// ErrDuplicateSuffix reports a file suffix already claimed by another engine.
	ErrDuplicateSuffix = errors.New("duplicate engine file suffix")
	// ErrEngineNotFound reports an unknown engine identifier.
	ErrEngineNotFound = errors.New("engine not found")
)

// EngineDescriptor describes one engine registered with a Registry.
type EngineDescriptor struct {
	Name          string
	Schemes       []string
	FileSuffixes  []string
	Dialect       string
	BlockDecoders []BlockDecoder
	Validator     SchemaValidator
	Renderer      DatabaseRenderer
	Capabilities  Capabilities
	Inspector     Inspector
	Differ        Differ
	Planner       Planner
	Applier       Applier
}

// Registry stores registered engines and resolves them by name, URL scheme or
// file suffix. It is safe for concurrent use.
type Registry struct {
	mu       sync.RWMutex
	engines  map[string]EngineDescriptor
	schemes  map[string]string
	suffixes map[string]string
}

// NewRegistry creates an empty engine registry.
func NewRegistry() *Registry {
	return &Registry{
		engines:  make(map[string]EngineDescriptor),
		schemes:  make(map[string]string),
		suffixes: make(map[string]string),
	}
}

// Register validates and stores an engine descriptor, rejecting duplicate
// names, schemes or file suffixes.
func (r *Registry) Register(descriptor EngineDescriptor) error {
	canonical, err := normalizeDescriptor(descriptor)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.engines == nil {
		r.engines = make(map[string]EngineDescriptor)
	}
	if r.schemes == nil {
		r.schemes = make(map[string]string)
	}
	if r.suffixes == nil {
		r.suffixes = make(map[string]string)
	}
	if _, exists := r.engines[canonical.Name]; exists {
		return fmt.Errorf("%w: %s", ErrDuplicateEngine, canonical.Name)
	}
	for _, scheme := range canonical.Schemes {
		if owner, exists := r.schemes[scheme]; exists {
			return fmt.Errorf("%w: %q already owned by %s", ErrDuplicateScheme, scheme, owner)
		}
	}
	for _, suffix := range canonical.FileSuffixes {
		if owner, exists := r.suffixes[suffix]; exists {
			return fmt.Errorf("%w: %q already owned by %s", ErrDuplicateSuffix, suffix, owner)
		}
	}
	r.engines[canonical.Name] = canonical
	for _, scheme := range canonical.Schemes {
		r.schemes[scheme] = canonical.Name
	}
	for _, suffix := range canonical.FileSuffixes {
		r.suffixes[suffix] = canonical.Name
	}
	return nil
}

// Lookup returns the engine with the given identifier.
func (r *Registry) Lookup(name string) (EngineDescriptor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	descriptor, ok := r.engines[name]
	if !ok {
		return EngineDescriptor{}, false
	}
	return cloneDescriptor(descriptor), true
}

// LookupScheme returns the engine claiming the given URL scheme.
func (r *Registry) LookupScheme(scheme string) (EngineDescriptor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	name, ok := r.schemes[strings.ToLower(scheme)]
	if !ok {
		return EngineDescriptor{}, false
	}
	return cloneDescriptor(r.engines[name]), true
}

// LookupSuffix returns the engine claiming the given schema file suffix.
func (r *Registry) LookupSuffix(suffix string) (EngineDescriptor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	name, ok := r.suffixes[strings.ToLower(suffix)]
	if !ok {
		return EngineDescriptor{}, false
	}
	return cloneDescriptor(r.engines[name]), true
}

// List returns all registered engines sorted by name.
func (r *Registry) List() []EngineDescriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.engines) == 0 {
		return nil
	}
	names := make([]string, 0, len(r.engines))
	for name := range r.engines {
		names = append(names, name)
	}
	sort.Strings(names)
	descriptors := make([]EngineDescriptor, 0, len(names))
	for _, name := range names {
		descriptors = append(descriptors, cloneDescriptor(r.engines[name]))
	}
	return descriptors
}

func cloneDescriptor(descriptor EngineDescriptor) EngineDescriptor {
	cloned := descriptor
	cloned.Schemes = append([]string(nil), descriptor.Schemes...)
	cloned.FileSuffixes = append([]string(nil), descriptor.FileSuffixes...)
	cloned.BlockDecoders = append([]BlockDecoder(nil), descriptor.BlockDecoders...)
	return cloned
}

func normalizeDescriptor(descriptor EngineDescriptor) (EngineDescriptor, error) {
	if !validEngineName(descriptor.Name) {
		return EngineDescriptor{}, fmt.Errorf("%w: invalid name %q", ErrInvalidEngine, descriptor.Name)
	}
	if !validDialect(descriptor.Dialect) {
		return EngineDescriptor{}, fmt.Errorf("%w: invalid dialect %q", ErrInvalidEngine, descriptor.Dialect)
	}
	if len(descriptor.Schemes) == 0 {
		return EngineDescriptor{}, fmt.Errorf("%w: at least one URL scheme is required", ErrInvalidEngine)
	}
	schemes := make(map[string]struct{}, len(descriptor.Schemes))
	for _, scheme := range descriptor.Schemes {
		if !validScheme(scheme) {
			return EngineDescriptor{}, fmt.Errorf("%w: invalid URL scheme %q", ErrInvalidEngine, scheme)
		}
		if _, duplicate := schemes[scheme]; duplicate {
			return EngineDescriptor{}, fmt.Errorf("%w: duplicate URL scheme %q", ErrInvalidEngine, scheme)
		}
		schemes[scheme] = struct{}{}
	}
	if len(descriptor.FileSuffixes) == 0 {
		return EngineDescriptor{}, fmt.Errorf("%w: at least one file suffix is required", ErrInvalidEngine)
	}
	suffixes := make(map[string]struct{}, len(descriptor.FileSuffixes))
	for _, suffix := range descriptor.FileSuffixes {
		if !validSuffix(suffix) {
			return EngineDescriptor{}, fmt.Errorf("%w: invalid file suffix %q", ErrInvalidEngine, suffix)
		}
		if _, duplicate := suffixes[suffix]; duplicate {
			return EngineDescriptor{}, fmt.Errorf("%w: duplicate file suffix %q", ErrInvalidEngine, suffix)
		}
		suffixes[suffix] = struct{}{}
	}
	blocks := make(map[string]struct{}, len(descriptor.BlockDecoders))
	for _, decoder := range descriptor.BlockDecoders {
		if decoder == nil {
			return EngineDescriptor{}, fmt.Errorf("%w: nil block decoder", ErrInvalidEngine)
		}
		kind := decoder.BlockKind()
		if !validBlockKind(kind) {
			return EngineDescriptor{}, fmt.Errorf("%w: invalid block kind %q", ErrInvalidEngine, kind)
		}
		if _, duplicate := blocks[kind]; duplicate {
			return EngineDescriptor{}, fmt.Errorf("%w: duplicate block kind %q", ErrInvalidEngine, kind)
		}
		blocks[kind] = struct{}{}
	}
	return cloneDescriptor(descriptor), nil
}

func validEngineName(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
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

func validDialect(dialect string) bool {
	if dialect == "" || dialect != strings.TrimSpace(dialect) {
		return false
	}
	for _, r := range dialect {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func validScheme(scheme string) bool {
	if scheme == "" || scheme != strings.ToLower(scheme) {
		return false
	}
	for i, r := range scheme {
		if i == 0 {
			if r < 'a' || r > 'z' {
				return false
			}
			continue
		}
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '+' && r != '.' && r != '-' {
			return false
		}
	}
	return true
}

func validSuffix(suffix string) bool {
	if len(suffix) < 2 || suffix[0] != '.' || suffix != strings.ToLower(suffix) {
		return false
	}
	for _, r := range suffix[1:] {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func validBlockKind(kind string) bool {
	if kind == "" {
		return false
	}
	for i, r := range kind {
		if i == 0 {
			if r < 'a' || r > 'z' {
				return false
			}
			continue
		}
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' {
			return false
		}
	}
	return true
}
