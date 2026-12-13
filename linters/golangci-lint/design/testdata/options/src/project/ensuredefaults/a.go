package ensuredefaults

import "go.uber.org/fx"

type Cache struct{}

type CacheOptions struct{}

func (o *CacheOptions) ensureDefaults() {}

type Writer struct{}

type WriterOptions struct{ Clock *Reader }

type Reader struct{}

type ReaderOptions struct{}

func (o ReaderOptions) ensureDefaults() {}

// TransitionOptions is the target of functional options: their defaults
// are set where the struct is built.
type TransitionOptions struct{ Speculative bool }

type TransitionOption func(*TransitionOptions)

type serverOptions struct{ name string }

type ServerOption interface {
	apply(*serverOptions)
}

// BatcherOptions is passed to a constructor; it needs ensureDefaults.
type BatcherOptions struct{ Hook func() }

type batchHook func(BatcherOptions)

type batchPair func(*BatcherOptions, int)

type batchResult func() *BatcherOptions

type batchSink interface {
	Flush(BatcherOptions)
	Close()
}

type wrongPointerOptions struct{ names []string }

type wrongPointer func(*Reader)

type Count int

var defaultCount Count

func count() Count { return defaultCount }

// DependencyOptions is a dependency bundle the injector fills.
type DependencyOptions struct {
	fx.In
}

func NewWriter(o *WriterOptions) *Writer { return &Writer{} }

func NewBatcher(o BatcherOptions) {}

// DefaultWrongPointerOptions marks its options as a component's.
func DefaultWrongPointerOptions() *wrongPointerOptions { return &wrongPointerOptions{} }

// CommandOptions is one call's parameters: no constructor takes it.
type CommandOptions struct{ EventID int64 }

func (r *Cache) Handle(o CommandOptions) {}

// fingerprintOptions configures a helper function, not a component.
type fingerprintOptions struct{ ignore bool }

func fingerprints(o fingerprintOptions) []string { return nil }

// DefaultCount returns no options.
func DefaultCount() Count { return 0 }

func DefaultNothing() {}

func (r *Cache) DefaultCacheOptions() *CacheOptions { return nil }

func DefaultPointer() *int { return nil }

func NewCache(o *CacheOptions) {}

func NewReader(o ReaderOptions) {}

func NewTransition(o *TransitionOptions) {}

func newServer(o *serverOptions) {}

// The other kinds of field that can be nil.
type (
	LoggerOptions struct{ Sink interface{ Write() } }
	TagsOptions   struct{ Tags map[string]string }
	EventsOptions struct{ Events chan int }
)

// SharedOptions has a field that can be nil, promoted into the options
// embedding it.
type SharedOptions struct{ Clock *Reader }

type EmbeddingOptions struct {
	SharedOptions
	Name string
}

// ReporterOptions holds only values: every zero value is a setting, so
// ensureDefaults would have nothing to set.
type ReporterOptions struct {
	Separator string
	Limit     int
	Plain     PlainOptions
	Inner     SharedOptions
	PlainOptions
}

// PlainOptions holds only values.
type PlainOptions struct{ Verbose bool }

func NewLogger(o LoggerOptions) {}

func NewTags(o TagsOptions) {}

func NewEvents(o EventsOptions) {}

func NewShared(o SharedOptions) {}

func NewEmbedding(o EmbeddingOptions) {}

func NewReporter(o ReporterOptions) {}

func NewPlain(o PlainOptions) {}
