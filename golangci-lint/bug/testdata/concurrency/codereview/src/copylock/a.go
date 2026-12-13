package copylock

import (
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

type guarded struct {
	mu sync.Mutex
	n  int
}

type nested struct{ g guarded }

type arr [2]sync.WaitGroup

type plainInner struct{ n int }

type twice struct{ a, b plainInner }

type withPointer struct{ mu *sync.Mutex }

func byValue(g guarded) {} // want "parameter copies a value of type guarded, which contains sync.Mutex"

func byPointer(g *guarded) {}

// result builds a new value, which no one has locked: nothing is copied.
func result() guarded { return guarded{} }

// fromCall returns what another constructor built.
func fromCall() guarded { return result() }

// existing returns values that already exist, which copies them.
func existing(p *guarded, all []guarded) (guarded, int) {
	if len(all) > 0 {
		return all[0], 1 // want "return copies a value of type guarded"
	}
	return *p, 0 // want "return copies a value of type guarded"
}

// named returns its own named result without copying another value.
func named() (g guarded) {
	g.n = 1
	return
}

// factory declares a result type with no body to return from.
type factory func() guarded

func (g guarded) Method() {} // want "receiver copies a value of type guarded"

func (g *guarded) PointerMethod() {}

func atomics(v atomic.Int64) {} // want "parameter copies.*sync/atomic.Int64"

func builder(b strings.Builder) {} // want "parameter copies.*strings.Builder"

func arrays(a arr) {} // want "parameter copies.*sync.WaitGroup"

func harmless(t twice, w withPointer, l sync.Locker, e error, r strings.Reader, d time.Duration) {}

func sink(values ...any) {}

func takes(g *guarded) {}

func newGuarded() *guarded { return &guarded{} }

func assigns(p *guarded, m map[string]guarded, items []nested) {
	a := *p          // want "assignment copies a value of type guarded"
	b := m["k"]      // want "assignment copies a value of type guarded"
	var c = items[0] // want "declaration copies a value of type nested"
	d := guarded{}
	e := newGuarded()
	n := p.n
	sink(&a, &b, &c, &d, e, n)
	for _, item := range items { // want "range value copies a value of type nested"
		_ = item.g.n
	}
	for index := range items {
		_ = index
	}
	sink(*p) // want "call copies a value of type guarded"
	_ = len(items)
	_ = guarded(*p)
	_ = unsafe.Sizeof(*p)
	_ = unsafe.Alignof(*p)
	_ = unsafe.Offsetof(p.n)
	_ = (unsafe.Sizeof)(*p)
	sinks := []func(...any){sink}
	sinks[0](*p)                  // want "call copies a value of type guarded"
	literal := func(g guarded) {} // want "parameter copies a value of type guarded"
	_ = literal
	takes(p)
	p.PointerMethod()
}
