package returnconcrete

import (
	"bytes"
	"sync"
)

// guarded embeds its own lock: Lock and Unlock are not methods callers of a
// concrete result could use without racing Do.
type guarded struct {
	sync.Mutex
}

func (g *guarded) Do() {}

func NewGuarded() Doer { return &guarded{} }

type rwGuarded struct {
	sync.RWMutex
}

func (g *rwGuarded) Do() {}

func NewRWGuarded() Doer { return &rwGuarded{} }

// buffered embeds a buffer, whose methods callers could use.
type buffered struct {
	bytes.Buffer
}

func (b *buffered) Do() {}

func NewBuffered() Doer { return &buffered{} } // want `NewBuffered returns interface Doer but always returns \*buffered; return the concrete type`

// guardedCounting has a lock and a method of its own beyond Doer.
type guardedCounting struct {
	sync.Mutex
}

func (g *guardedCounting) Do() {}

func (g *guardedCounting) Count() int { return 0 }

func NewGuardedCounting() Doer { return &guardedCounting{} } // want `NewGuardedCounting returns interface Doer but always returns \*guardedCounting; return the concrete type`
