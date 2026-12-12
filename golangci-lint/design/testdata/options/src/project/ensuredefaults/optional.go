package ensuredefaults

// Options whose default is written out in two functions: the default
// belongs in ensureDefaults.

// LoggerSink is what the logger options hold.
type LoggerSink interface{ Write() }

func newSink() LoggerSink { return nil }

// DuplicatedOptions' logger is defaulted, through local copies, the same
// way in two constructors.
type DuplicatedOptions struct { // want "DuplicatedOptions needs a private ensureDefaults method: NewDuplicatedSQL and NewDuplicatedES both default Logger"
	Logger LoggerSink
	Host   *string
}

func NewDuplicatedSQL(o *DuplicatedOptions) LoggerSink {
	logger := o.Logger
	if logger == nil {
		logger = newSink()
	}
	if o.Host == nil {
		host := "sql"
		o.Host = &host
	}
	return logger
}

func NewDuplicatedES(o *DuplicatedOptions) LoggerSink {
	logger := o.Logger
	if logger == nil {
		logger = newSink()
	}
	if o.Host == nil {
		host := "es"
		o.Host = &host
	}
	return logger
}

func NewDuplicatedCassandra(o *DuplicatedOptions) LoggerSink {
	return newSink()
}

// DirectOptions' clock is defaulted in place in two functions, once in
// an else branch.
type DirectOptions struct { // want "DirectOptions needs a private ensureDefaults method: NewDirect and resetDirect both default Clock"
	Name  string
	Clock *Reader
}

func NewDirect(o DirectOptions) {
	if o.Clock == nil {
		o.Clock = &Reader{}
	}
}

func resetDirect(o *DirectOptions) {
	if o.Clock != nil {
		return
	} else {
		o.Clock = &Reader{}
	}
}

// Options whose defaults are not duplicated, which an ensureDefaults would
// only move.

// InlineOptions is defaulted at the start of its only constructor.
type InlineOptions struct{ Clock *Reader }

func NewInline(o InlineOptions) {
	if o.Clock == nil {
		o.Clock = &Reader{}
	}
	if o.Clock == nil {
		o.Clock = &Reader{}
	}
}

// DifferentOptions' host depends on the constructor.
type DifferentOptions struct{ Host *string }

func NewDifferentSQL(o DifferentOptions) {
	if o.Host == nil {
		o.Host = new(string)
	}
}

func NewDifferentES(o DifferentOptions) {
	if o.Host == nil {
		o.Host = &defaultHost
	}
}

var defaultHost = "es"

// HookOptions' hook is checked where it is called, in two places: nil is
// its setting, not a default.
type HookOptions struct{ Hook func() }

func NewHook(o HookOptions) {
	if o.Hook != nil {
		o.Hook()
	}
}

func runHook(o HookOptions, other func()) {
	if o.Hook == nil {
		other = nil
	}
	if ok := other != nil; ok {
		other()
	}
	_ = other
}

// SettledOptions has its ensureDefaults: the defaults are in one place.
type SettledOptions struct{ Clock *Reader }

func (o *SettledOptions) ensureDefaults() {}

func NewSettled(o SettledOptions) {
	if o.Clock == nil {
		o.Clock = &Reader{}
	}
}

func resetSettled(o SettledOptions) {
	if o.Clock == nil {
		o.Clock = &Reader{}
	}
}

// RetryOptions is the target of functional options.
type RetryOptions struct{ Clock *Reader }

type RetryOption func(*RetryOptions)

func NewRetry(o *RetryOptions) {
	if o.Clock == nil {
		o.Clock = &Reader{}
	}
}

func resetRetry(o *RetryOptions) {
	if o.Clock == nil {
		o.Clock = &Reader{}
	}
}

// CarriedOptions' clock is copied into a component's field, with a map
// literal and a multi-value assignment beside it.
type CarriedOptions struct{ Clock *Reader }

type carrier struct{ clock *Reader }

func NewCarried(o CarriedOptions) *carrier {
	c := &carrier{clock: o.Clock}
	labels := map[string]*Reader{"clock": o.Clock}
	first, second := split()
	_, _, _ = labels, first, second
	if c.clock == nil {
		c.clock = &Reader{}
	}
	return c
}

func split() (int, int) { return 0, 0 }

// limited compares with something other than nil.
func limited(limit int) int {
	if limit > 0 {
		limit = 0
	}
	return limit
}
