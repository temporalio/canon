package optionsfile

type Writer struct{}

type WriterOptions struct{} // want "move WriterOptions to writer_options.go"

type Plain struct{}

func NewWriter(o WriterOptions) {}

// CallOptions configures one call, not a component.
type CallOptions struct{}

// Options names no component; options-struct-name asks for a name first.
type Options struct{ Prefix string }

func NewReporter(o Options) {}
