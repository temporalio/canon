package panicky

import (
	"errors"
	"fmt"
	"os"
)

func load(path string) ([]byte, error) { return os.ReadFile(path) }

// f turns a failure it could return into a panic.
func f() {
	_, err := load("x")
	if err != nil {
		panic("x") // want `library code returns an error instead of panicking`
	}
}

// reported passes the error itself to panic.
func reported(err error) { panic(err) } // want `library code returns an error instead of panicking`

// formatted panics with a message built from an error.
func formatted() {
	_, err := load("x")
	panic(fmt.Sprintf("load: %v", err)) // want `library code returns an error instead of panicking`
}

type pathError struct{ path string }

func (e *pathError) Error() string { return e.path }

type result struct{ err *pathError }

// field panics with a field whose type implements error.
func field(r result) { panic(r.err.Error()) } // want `library code returns an error instead of panicking`

// joined checks the error together with another condition.
func joined(ready bool) {
	_, err := load("x")
	if err != nil && ready {
		panic("not ready") // want `library code returns an error instead of panicking`
	}
}

// elseBranch panics in the else of an if that checks the error is nil.
func elseBranch() {
	if _, err := load("x"); err == nil {
		return
	} else {
		panic("load failed") // want `library code returns an error instead of panicking`
	}
}

func MustX() {
	_, err := load("x")
	if err != nil {
		panic(err)
	}
}

func g() { _ = recover() }

var h = func() { panic(errors.New("in a literal")) }

var user string

// init may panic when the library truly cannot set itself up.
func init() {
	if _, err := load(user); err != nil {
		panic(err)
	}
}

type setup struct{}

func (setup) init(err error) { panic(err) } // want `library code returns an error instead of panicking`

type status int

// impossible panics on a state an exhaustive switch never reaches, which
// Effective Go calls a way to indicate that something impossible happened.
func impossible(s status) string {
	switch s {
	case 0:
		return "zero"
	default:
		panic(fmt.Sprintf("unhandled status %d", s))
	}
}

type iterator struct{ items []int }

func (it *iterator) HasNext() bool { return len(it.items) > 0 }

// Next panics on API misuse, Next called without HasNext.
func (it *iterator) Next() (int, error) {
	if !it.HasNext() {
		panic("Next called without HasNext")
	}
	item := it.items[0]
	it.items = it.items[1:]
	return item, nil
}

// errUnknown is a value the package defines, not a failure it received.
var errUnknown = errors.New("unknown kind")

// constructed panics with an error built on the spot for an impossible kind.
func constructed(kind int) {
	switch kind {
	case 0:
	default:
		panic(errUnknown)
	}
	panic(errors.New("unreachable"))
}

// unrelated compares something that is not an error with nil, and an error
// with nil the other way round.
func unrelated(p *int, err error) {
	if p != nil {
		panic("p is set")
	}
	if p == nil {
		return
	} else {
		panic("p is set")
	}
	if err == nil {
		panic("no error")
	}
	if err != nil || p == nil {
		return
	}
	if nil != err {
		return
	}
	if (nil == err) || true {
		return
	}
	if err == nil && p != nil {
		return
	} else {
		panic("either")
	}
}

// nilFirst checks the error with nil on the left.
func nilFirst() {
	if _, err := load("x"); nil != err {
		panic("load failed") // want `library code returns an error instead of panicking`
	}
}

// equalNoElse checks err == nil without an else.
func equalNoElse() {
	if _, err := load("x"); err == nil {
		panic("loaded")
	}
}

func cleanup() {}

// rethrow cleans up after a panic and resumes it.
func rethrow() {
	defer func() {
		if rec := recover(); rec != nil {
			cleanup()
			panic(rec)
		}
	}()
}

// rethrowError resumes a recovered error after cleaning up.
func rethrowError() {
	defer func() {
		rec := recover()
		if err, ok := rec.(error); ok {
			cleanup()
			panic(err)
		}
	}()
}

// notRecovered panics with errors that do not come from recover.
func notRecovered(other any, failure error) {
	defer func() {
		rec := recover()
		_ = rec
		err, ok := other.(error)
		_ = ok
		panic(err)     // want `library code returns an error instead of panicking`
		panic(failure) // want `library code returns an error instead of panicking`
	}()
}
