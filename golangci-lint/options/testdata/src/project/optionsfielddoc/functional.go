package optionsfielddoc

// engineOptions is the target of functional options: callers set its
// fields only through the documented With functions. A comment on the line
// of an undocumented field would document it, so the flagged fields span
// lines to hold their want comments.
type engineOptions struct {
	name        string
	size, depth int
	nested      struct{ x int }
	internal    struct { // want "document what this engineOptions field is for"
	}
	cache, kept struct { // want "document what this engineOptions field is for"
	}
	Shared[ // want "document what this engineOptions field is for"
	int]
}

// Shared is embedded in engineOptions.
type Shared[T any] struct{}

// EngineOption configures an engine.
type EngineOption func(*engineOptions)

// WithName names the engine.
func WithName(name string) EngineOption {
	return func(o *engineOptions) { o.name = name }
}

// WithSize sets the engine's size, depth, nested limit and cache.
func WithSize(size int) EngineOption {
	return func(o *engineOptions) {
		o.size, o.depth = size, size
		o.nested.x = size
		o.cache = struct{}{}
	}
}

func withInternal(value int) EngineOption {
	return func(o *engineOptions) { o.internal = struct{}{} }
}

// WithOther writes another target, not its parameter.
func WithOther(other *engineOptions) EngineOption {
	return func(_ *engineOptions) { other.kept = struct{}{} }
}

// WithPair takes two targets.
func WithPair() func(a, b *engineOptions) {
	return func(a, b *engineOptions) { a.kept = struct{}{} }
}

// WithNameless cannot set anything.
func WithNameless() EngineOption {
	return func(*engineOptions) {}
}

// WithCount sets a number, not a target.
func WithCount() func(*int) {
	return func(n *int) { *n = 1 }
}

// WithCopy sets a copy of a target.
func WithCopy() func(engineOptions) {
	return func(o engineOptions) { o.kept = struct{}{} }
}

func newEngine(o *engineOptions, opts ...EngineOption) {}

// plainOptions is passed to its constructor whole, not built by functional
// options: its fields are documented where they are declared.
type plainOptions struct {
	name struct { // want "document what this plainOptions field is for"
	}
}

// WithPlainName sets a plain name.
func WithPlainName() func(*plainOptions) bool {
	return func(o *plainOptions) bool { o.name = struct{}{}; return true }
}

func newPlain(o *plainOptions) {}
