package returnconcrete

import (
	"fmt"
	"time"
)

type Doer interface{ Do() }

type thing struct{}

func (*thing) Do() {}

type other struct{}

func (other) Do() {}

func New() Doer { return &thing{} } // want `New returns interface Doer but always returns \*thing; return the concrete type`

func Mixed(b bool) Doer {
	if b {
		return &thing{}
	}
	return other{}
}

func Nil() Doer { return nil }

func Multi() (Doer, error) { return &thing{}, nil } // want "Multi returns interface"

func Err() error { return nil }

func Any() any { return thing{} }

func Naked() (d Doer) {
	d = &thing{}
	return
}

func Foreign() fmt.Stringer { return time.Second }

func FromIface(d Doer) Doer { return d }

func unexported() Doer { return &thing{} }

func NoReturn() Doer { panic("x") }

func (t *thing) Self() Doer { return t }

type Pub struct{}

func (Pub) Make() Doer { return &thing{} } // want "Make returns interface"

func Inner() Doer { // want "Inner returns interface"
	f := func() Doer { return other{} }
	_ = f
	return &thing{}
}

var unrelated int

// Option is sealed by its unexported method: a closed set of variants that
// callers pass together, as in the functional options pattern.
type Option interface{ apply(*int) }

type applyFunc func(*int)

func (f applyFunc) apply(n *int) { f(n) }

func WithValue(v int) Option { return applyFunc(func(n *int) { *n = v }) }

// Source is satisfied by Clock, whose After must return Doer to match it.
type Source interface {
	After() Doer
	Now() int
}

type Clock struct{}

func (*Clock) After() Doer { return &thing{} }

func (*Clock) Now() int { return 0 }

// Later has no counterpart in Source, so it may return the concrete type.
func (*Clock) Later() Doer { return &thing{} } // want "Later returns interface"

// Partial has an After method but not Now, so it implements no interface.
type Partial struct{}

func (Partial) After() Doer { return &thing{} } // want "After returns interface"

// retrying exists only to implement Doer, which it decorates, so its
// constructor returns Doer, as crc32.NewIEEE returns hash.Hash32.
type retrying struct{ next Doer }

func (r *retrying) Do() { r.next.Do() }

func (r *retrying) attempts() int { return 0 }

func NewRetrying(next Doer) Doer { return &retrying{next: next} }

// counting has an exported method beyond Doer, which callers of a concrete
// result could use.
type counting struct{}

func (counting) Do() {}

func (counting) Count() int { return 0 }

func NewCounting() Doer { return counting{} } // want "NewCounting returns interface Doer but always returns counting; return the concrete type"

// Exported is exported, so callers could name it.
type Exported struct{}

func (Exported) Do() {}

func NewExported() Doer { return Exported{} } // want "NewExported returns interface Doer but always returns Exported; return the concrete type"

// Router is implemented by decorators that know how to route; callers
// assert it.
type Router interface{ Route() int }

// routing decorates Doer and also implements Router: its only exported
// methods are interface methods.
type routing struct{ next Doer }

func (r *routing) Do() { r.next.Do() }

func (r *routing) Route() int { return 0 }

func NewRouting(next Doer) Doer { return &routing{next: next} }

// Counter has Count, but counting does not implement it, since it lacks
// Reset.
type Counter interface {
	Count() int
	Reset()
}

// Factory makes Doers; NewDefault is the default one.
type Factory func(name string) Doer

func NewDefault(name string) Doer { return &thing{} }

// NewNamed has another signature, so no function type fixes it.
func NewNamed(name string, n int) Doer { return &thing{} } // want "NewNamed returns interface"

// Build is a method: function types fix only functions' signatures.
func (Pub) Build(name string) Doer { return &thing{} } // want "Build returns interface"
