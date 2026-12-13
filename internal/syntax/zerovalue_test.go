package syntax_test

import "github.com/temporalio/canon/internal/syntax"

// zeroValues is a package with a type for each way ZeroValueUseful tells a
// useful zero value from one that needs initialisation.
const zeroValues = `package p

import (
	"sync/atomic"
	"unsafe"
)

var size = unsafe.Sizeof(0)

type Getter interface{ Get() int }

type Plain struct {
	n    int
	err  error
	rows []string
}

func (p *Plain) Add(line string) {
	p.rows = append(p.rows, line)
	p.n = -p.n
	_ = len(p.rows)
	_ = p.n == 1
	_ = p.n + 1
	var other *Plain
	_ = other == p
}

type Map struct{ m map[string]int }

func (m *Map) Put() { m.m["k"] = 1 }

type Counted struct{ m map[string]int }

func (c *Counted) Inc() { c.m["k"]++ }

type Lazy struct{ m map[string]int }

func (l *Lazy) Put() {
	if nil == l.m {
		l.m = map[string]int{}
	}
	l.m["k"] = 1
}

type Send struct{ c chan int }

func (s *Send) Do() { s.c <- 1 }

type Receive struct{ c chan int }

func (r *Receive) Do() { <-r.c }

type Range struct{ c chan int }

func (r *Range) Do() {
	for range r.c {
	}
}

type Close struct{ c chan int }

func (c *Close) Do() { close(c.c) }

type Call struct{ f func() }

func (c *Call) Do() { c.f() }

type Star struct{ p *int }

func (s *Star) Do() int { return *s.p }

type Through struct{ p *Plain }

func (t *Through) Do() int { return t.p.n }

type Method struct{ g Getter }

func (m *Method) Do() int { return m.g.Get() }

type Guarded struct{ g Getter }

func (g *Guarded) Do() int {
	if g.g != nil {
		return g.g.Get()
	}
	return 0
}

type inner struct{ n int }

func (*inner) get() int { return 0 }

type Embedded struct{ *inner }

func (e *Embedded) Do() int { return e.get() }

type EmbeddedField struct{ *inner }

func (e *EmbeddedField) Do() int { return e.n }

type ByValue struct{ *inner }

func (b ByValue) Do() int { return b.get() }

type EmbeddedValue struct{ inner }

func (e *EmbeddedValue) Do() int { return e.get() }

type Promoted struct{ Getter }

func (p *Promoted) Do() int { return p.Get() }

type Holder struct{ m Map }

type Twice struct{ a, b Plain }

type Array struct{ maps [2]Map }

type Anonymous struct{ s struct{ m Map } }

type Generic[T Getter] struct{ v T }

func (g *Generic[T]) Do() int { return g.v.Get() }

type Cache[K comparable] struct{ m map[K]int }

func (c *Cache[K]) Put(key K) { c.m[key] = 1 }

var cache Cache[int]

// Declared does work. The zero value is ready to use.
type Declared struct{ m map[string]int }

func (d *Declared) Put() { d.m["k"] = 1 }

type (
	// Grouped groups. Its zero value is useful.
	Grouped struct{ m map[string]int }
)

func (g *Grouped) Put() { g.m["k"] = 1 }

// Denied's zero value is not useful.
type Denied struct{ m map[string]int }

func (d *Denied) Put() { d.m["k"] = 1 }

var method = (*Plain).Add

type Delegator struct{ v atomic.Value }

func (d *Delegator) Get() Getter { return d.v.Load().(Getter) }

type Checked struct{ v atomic.Value }

func (c *Checked) Get() Getter {
	g, _ := c.v.Load().(Getter)
	var h, _ = c.v.Load().(Getter)
	if g == nil {
		return h
	}
	switch c.v.Load().(type) {
	}
	var local atomic.Value
	_ = local.Load().(Getter)
	return g
}

type loader struct{}

func (loader) Load() any { return nil }

func load() any { return nil }

type Loader struct{ l loader }

func (l *Loader) Get() Getter {
	_ = l.l.Load().(Getter)
	_ = load().(Getter)
	_ = (func() any)(nil)().(Getter)
	_ = l.l.Load
	var x any
	_ = x.(Getter)
	return nil
}
`

func (s *syntaxSuite) TestZeroValueUseful() {
	pkg := check(s.T(), zeroValues)
	tests := map[string]bool{
		"Plain": true, "Map": false, "Counted": false, "Lazy": true, "Send": false, "Receive": false,
		"Range": false, "Close": false, "Call": false, "Star": false, "Through": false, "Method": false,
		"Guarded": true, "Embedded": false, "EmbeddedField": false, "EmbeddedValue": true, "ByValue": false, "Promoted": false,
		"Holder": false, "Twice": true, "Array": false, "Anonymous": false, "Generic": true, "Cache": false,
		"Declared": true, "Delegator": false, "Checked": true, "Loader": true, "Grouped": true, "Denied": false,
	}
	for name, want := range tests {
		s.Run(name, func(s *syntaxSuite) {
			named := syntax.NamedOf(pkg.lookup(name))
			s.Equal(want, syntax.ZeroValueUseful(pkg.info, pkg.files, named))
		})
	}
}

func (s *syntaxSuite) TestZeroValueUsefulInstance() {
	pkg := check(s.T(), zeroValues)
	instance := syntax.NamedOf(pkg.pkg.Scope().Lookup("cache").Type())
	s.False(syntax.ZeroValueUseful(pkg.info, pkg.files, instance))
}

func (s *syntaxSuite) TestZeroValueUsefulWithoutFiles() {
	pkg := check(s.T(), zeroValues)
	s.True(syntax.ZeroValueUseful(pkg.info, nil, syntax.NamedOf(pkg.lookup("Map"))))
}
