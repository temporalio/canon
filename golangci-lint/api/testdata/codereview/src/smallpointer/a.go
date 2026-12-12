package smallpointer

import (
	"errors"
	"fmt"
	"io"

	"example.com/testdata/other"
)

// The package imports errors directly and through fmt.
var _, _ = errors.New, fmt.Sprint

type point struct{ x, y int }

type big struct{ a, b, c int }

type withPointer struct{ p *int }

func (pt point) m() {}

func readInt(p *int) int { return *p } // want "parameter p points to the small value int and is only read"

func writeInt(p *int) { *p = 1 }

func incInt(p *int) { *p++ }

func optional(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func passOn(p *int) { writeInt(p) }

// readPoint reads a small struct, which might grow.
func readPoint(p *point) int { return p.x }

func readString(s *string) string { return *s } // want "parameter s points to the small value string"

func readReader(r *io.Reader) io.Reader { return *r } // want "parameter r points to the small value io.Reader"

func readDouble(d *float64) float64 { return *d } // want "parameter d points to the small value float64"

func readTyped[T any](p *T) T { return *p }

func readAny(a *any) any { return *a } // want "parameter a points to the small value any"

func readArray(a *[1]int) int { return a[0] }

func writePoint(p *point) { p.x = 1 }

func readBig(p *big) int { return p.a }

func readWithPointer(p *withPointer) int { return *p.p }

func method(p *point) { p.m() }

// unused never refers to p, so it does not refer to it only as *p.
func unused(p *string) {}

func address(p *point) *int { return &p.x }

func rangeKey(p *int, m map[int]int) {
	for *p = range m {
	}
}

func rangeValue(p *int, m map[int]int) {
	for _, *p = range m {
	}
}

func anonymous(s *struct{ a int }) int { return s.a }

func slicePointer(s *[]int) int { return len(*s) }

func unnamedParam(*int) {}

func nonPointer(x int) int { return x }

func index(p *[2]int) int { return p[0] }

func callWrite(f func() *int) { *f() = 1 }

func flag(b *bool) bool { return *b } // want "parameter b points to the small value bool"

var literal = func(p *int) int { return *p }

func mixedWrites(p *int, f func() *int, values []int) int { // want "parameter p points to the small value int"
	*f() = 1
	values[0] = 2
	return *p
}

// store implements other.Store, which fixes the signature of Get.
type store struct{}

func (store) Get(request *other.Request) int { return request.ID }

// Limit implements other.Limiter, which fixes its signature.
func (store) Limit(limit *int) int { return *limit }

// Lookup has no interface to implement in any package it can see.
func (store) Lookup(limit *int) int { return *limit } // want "parameter limit points to the small value int"

// getter is declared here, and fixes the signature of Read.
type getter interface {
	Read(p *int) int
}

type reader struct{}

func (reader) Read(p *int) int { return *p }

// otherShape has a method named Read that the getter interface does not
// accept.
type otherShape struct{}

func (otherShape) Read(s *string) int { return len(*s) } // want "parameter s points to the small value string"

// less is passed as a value, so its signature is fixed by the function type
// it is passed as.
func less(a, b *int) bool { return *a < *b }

func sortWith(compare func(a, b *int) bool) {}

func useLess() { sortWith(less) }

type comparer struct{}

func (comparer) less(a *int) bool { return *a < 0 }

func (comparer) called(a *int) bool { return *a < 0 } // want "parameter a points to the small value int"

func useMethodValue(c comparer) {
	_ = c.less
	_ = c.called(nil)
	_ = (c.called)(nil)
	_ = generic[int](nil)
	_ = pair[int, int](nil)
	func() {}()
}

func generic[T any](p *int) int { return *p } // want "parameter p points to the small value int"

func pair[A, B any](p *int) int { return *p } // want "parameter p points to the small value int"

func fieldWrite(p *int, q *point) int { // want "parameter p points to the small value int"
	q.x = 1
	return *p
}

func negate(p *int) int { return -*p } // want "parameter p points to the small value int"

func escape(p *int) **int { return &p }

func incField(p *int, q *point) int { // want "parameter p points to the small value int"
	q.x++
	return *p
}

// recordResult is deferred with the address of a named result, so that it
// sees the error the function returns.
func recordResult(name string, err *error) {
	if *err != nil {
		println(name)
	}
}

// recordBoth takes the address of only its second argument when deferred.
func recordBoth(code *int, err *error) int { // want "parameter code points to the small value int"
	if *err != nil {
		return *code
	}
	return 0
}

// recordCopy is deferred with a pointer it already holds.
func recordCopy(err *error) bool { return *err != nil } // want "parameter err points to the small value error"

func work(code int, held *error) (err error) {
	defer recordResult("work", &err)
	defer recordBoth(new(int), &err)
	defer recordCopy(held)
	pending := make(chan *error, 1)
	pending <- held
	defer recordCopy(<-pending)
	hook := func(*int) {}
	defer hook(&code)
	defer func() { println(-code) }()
	defer func() { _ = recordCopy(&err) }()
	return errors.New("failed")
}
