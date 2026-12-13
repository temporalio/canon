package optionsfile

import "go.uber.org/fx"

// TaskExecutorOptions is a dependency bundle, not options.
type TaskExecutorOptions struct {
	fx.In
	Name string
}

type HandlerOptions struct { // want "move HandlerOptions to handler_options.go"
	Embedded
}

type Embedded struct{}

type FieldOptions struct { // want "move FieldOptions to field_options.go"
	In fx.In
}

func NewHandler(o HandlerOptions, f *FieldOptions) {}
