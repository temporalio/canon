package optionsname

import (
	"io"

	"go.uber.org/fx"
)

type Cache struct{}

type CacheOptions struct{}

type Options struct{} // want "name the options struct {Component}Options"

type CacheOpts struct{} // want "name the options struct"

type GhostOptions struct{} // want "GhostOptions names no component: the package declares no type Ghost"

func NewGhostly(o GhostOptions, r *CacheOptions) {}

type Caches interface{}

type CountOptions int

// RateLimitedSchedulerOptions names the component its constructor builds.
type RateLimitedSchedulerOptions struct{}

func NewRateLimitedScheduler(o RateLimitedSchedulerOptions) {}

type pooledOptions struct{}

func newPooled(o *pooledOptions) {}

// UpdateOptions are one call's options; no constructor takes them.
type UpdateOptions struct{}

func (r *Cache) Update(o UpdateOptions) {}

// HandlerOptions is a dependency bundle the injector fills.
type HandlerOptions struct {
	fx.In
}

func NewTaskHandler(o HandlerOptions) {}

type OutOptions struct { // want "OutOptions names no component"
	fx.Out
}

func NewOutput(o OutOptions) {}

type MethodTakenOptions struct{}

func (r *Cache) NewMethodTaken(o MethodTakenOptions) {}

func Newcomer(o *MethodTakenOptions) {}

func NewAnonymous(struct{}, int) {}

// namespaceReplicationOptions configures the namespace replication commands
// its constructor builds.
type namespaceReplicationOptions struct{ ignore []string }

func newNamespaceReplicationCommands(o namespaceReplicationOptions) []string { return nil }

// spoolOptions names a constructor only by a prefix that ends mid-word.
type spoolOptions struct{} // want "spoolOptions names no component"

func newSpoolers(o *spoolOptions) {}

// NewSpoolHelper starts with the component's name but takes other options.
func NewSpoolHelper(o *CacheOptions) {}

// tunerOptions is taken through a pointer by a constructor naming it.
type tunerOptions struct{}

func NewTunerPool(o *tunerOptions) {}

func (r *Cache) NewSpoolWorker(o *spoolOptions) {}

// cacheOptions' constructor continues the name in lower case.
type cacheOptions struct{} // want "cacheOptions names no component"

func newCachexWorker(o cacheOptions) {}

// WriterOptions configure the io.Writer their constructor returns.
type WriterOptions struct{}

func NewFileWriter(o WriterOptions) io.Writer { return nil }

// writerOptions configure an io.Writer too, and are unexported.
type writerOptions struct{}

func newBufferWriter(o *writerOptions) io.Writer { return nil }

// SinkOptions' constructor returns a writer, not a sink.
type SinkOptions struct{} // want "SinkOptions names no component"

func NewFileSink(o SinkOptions) io.Writer { return nil }

// ReaderOptions are taken by a function returning an io.Reader that is not
// a constructor, and by a constructor returning nothing.
type ReaderOptions struct{} // want "ReaderOptions names no component"

func openReader(o ReaderOptions) io.Reader { return nil }

func NewStream(o ReaderOptions) {}

// TableOptions' constructor returns an unnamed type.
type TableOptions struct{} // want "TableOptions names no component"

func NewTabled(o TableOptions) []int { return nil }
