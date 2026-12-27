package hcl

import (
	"errors"
	"fmt"
	"regexp"
	"sort"

	"github.com/geo-gaussian/bering/pkg/engine"
	"github.com/geo-gaussian/bering/pkg/schema"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

var (
	// ErrInvalidBlock reports a malformed or unsupported block decoder.
	ErrInvalidBlock = errors.New("invalid block decoder")
	// ErrDuplicateBlock reports a block kind registered twice.
	ErrDuplicateBlock = errors.New("duplicate block decoder")
)

var reservedBlocks = map[string]struct{}{
	"variable": {},
	"locals":   {},
}

// BlockDecoder is an engine block decoder hook invoked by the HCL loader for
// each expanded block of its registered kind.
type BlockDecoder interface {
	engine.BlockDecoder
	DecodeBlock(context BlockContext, block *hclsyntax.Block) ([]schema.Object, []schema.Diagnostic)
}

// BlockContext carries source, evaluation and for_each state to a block
// decoder.
type BlockContext struct {
	File        string
	Source      []byte
	EvalContext *hcl.EvalContext
	HasEach     bool
	EachKey     cty.Value
	EachValue   cty.Value
	Registry    *BlockRegistry
}

// BlockRegistry stores engine block decoders by block kind.
type BlockRegistry struct {
	decoders map[string]BlockDecoder
}

// DecodeResult is the result of decoding a schema directory.
type DecodeResult struct {
	Directory   *schema.SchemaDirectory
	Resolver    *Resolver
	Diagnostics []schema.Diagnostic
}

// NewBlockRegistry creates an empty block registry.
func NewBlockRegistry() *BlockRegistry {
	return &BlockRegistry{decoders: make(map[string]BlockDecoder)}
}

// Register adds a block decoder, rejecting invalid, reserved and duplicate
// block kinds.
func (r *BlockRegistry) Register(decoder BlockDecoder) error {
	if decoder == nil {
		return fmt.Errorf("%w: nil decoder", ErrInvalidBlock)
	}
	kind := decoder.BlockKind()
	if !validBlockKind(kind) {
		return fmt.Errorf("%w: invalid block kind %q", ErrInvalidBlock, kind)
	}
	if _, reserved := reservedBlocks[kind]; reserved {
		return fmt.Errorf("%w: block kind %q is reserved", ErrInvalidBlock, kind)
	}
	if r.decoders == nil {
		r.decoders = make(map[string]BlockDecoder)
	}
	if _, duplicate := r.decoders[kind]; duplicate {
		return fmt.Errorf("%w: %s", ErrDuplicateBlock, kind)
	}
	r.decoders[kind] = decoder
	return nil
}

// RegisterEngine registers every block decoder declared by an engine
// descriptor.
func (r *BlockRegistry) RegisterEngine(descriptor engine.EngineDescriptor) error {
	for _, decoder := range descriptor.BlockDecoders {
		blockDecoder, ok := decoder.(BlockDecoder)
		if !ok {
			return fmt.Errorf(
				"%w: engine %q decoder %q does not implement block decoding",
				ErrInvalidBlock, descriptor.Name, decoder.BlockKind(),
			)
		}
		if err := r.Register(blockDecoder); err != nil {
			return err
		}
	}
	return nil
}

// RegisteredKinds returns registered block kinds in sorted order.
func (r *BlockRegistry) RegisteredKinds() []string {
	if len(r.decoders) == 0 {
		return nil
	}
	kinds := make([]string, 0, len(r.decoders))
	for kind := range r.decoders {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	return kinds
}

// DecodeBlock dispatches one block to its registered decoder.
func (r *BlockRegistry) DecodeBlock(
	context BlockContext, block *hclsyntax.Block,
) ([]schema.Object, []schema.Diagnostic) {
	decoder, ok := r.decoders[block.Type]
	if !ok {
		return nil, []schema.Diagnostic{errorDiagnostic(block.TypeRange, fmt.Sprintf("unknown block type %q", block.Type))}
	}
	context.Registry = r
	return decoder.DecodeBlock(context, block)
}

// DecodeBlocks expands for_each blocks and dispatches each result with the
// inherited evaluation and each context.
func (r *BlockRegistry) DecodeBlocks(
	context BlockContext, blocks hclsyntax.Blocks,
) ([]schema.Object, []schema.Diagnostic) {
	expanded, diagnostics := ExpandBlocks(blocks, context.EvalContext, context.File)
	var objects []schema.Object
	for _, block := range expanded {
		childContext := context
		childContext.EvalContext = block.EvalContext
		childContext.HasEach = block.HasEach
		childContext.EachKey = block.EachKey
		childContext.EachValue = block.EachValue
		decoded, blockDiagnostics := r.DecodeBlock(childContext, block.Block)
		objects = append(objects, decoded...)
		diagnostics = append(diagnostics, blockDiagnostics...)
	}
	schema.SortDiagnostics(diagnostics)
	return objects, diagnostics
}

// DecodeFiles expands and decodes all top-level blocks, building the
// directory object graph and cross-file reference resolver.
func (r *BlockRegistry) DecodeFiles(files []ParsedFile, evaluated *EvalResult) *DecodeResult {
	variables := map[string]cty.Value{}
	locals := map[string]cty.Value{}
	var diagnostics []schema.Diagnostic
	if evaluated != nil {
		variables = evaluated.Variables
		locals = evaluated.Locals
		diagnostics = append(diagnostics, evaluated.Diagnostics...)
	}
	expanded, expansionDiagnostics := ExpandFiles(files, variables, locals)
	diagnostics = append(diagnostics, expansionDiagnostics...)
	directory := &schema.SchemaDirectory{
		Variables: anyMap(variables),
		Locals:    anyMap(locals),
	}
	sources := make(map[string][]byte, len(files))
	for _, file := range files {
		directory.Files = append(directory.Files, file.Path)
		sources[file.Path] = file.Source
	}
	for _, block := range expanded {
		if _, reserved := reservedBlocks[block.Block.Type]; reserved {
			continue
		}
		context := BlockContext{
			File:        block.File,
			Source:      sources[block.File],
			EvalContext: block.EvalContext,
			HasEach:     block.HasEach,
			EachKey:     block.EachKey,
			EachValue:   block.EachValue,
		}
		objects, blockDiagnostics := r.DecodeBlock(context, block.Block)
		diagnostics = append(diagnostics, blockDiagnostics...)
		for _, object := range objects {
			if err := directory.AddObject(object); err != nil {
				diagnostics = append(diagnostics, errorDiagnostic(block.Block.TypeRange, err.Error()))
			}
		}
	}
	resolver := NewResolver()
	for _, object := range directory.Objects {
		_ = resolver.Add(object)
	}
	schema.SortDiagnostics(diagnostics)
	return &DecodeResult{Directory: directory, Resolver: resolver, Diagnostics: diagnostics}
}

func anyMap(values map[string]cty.Value) map[string]any {
	converted := make(map[string]any, len(values))
	for name, value := range values {
		converted[name] = value
	}
	return converted
}

var blockKindPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func validBlockKind(kind string) bool {
	return blockKindPattern.MatchString(kind)
}
