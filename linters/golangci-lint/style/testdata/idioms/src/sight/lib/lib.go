package lib

import (
	"errors"
	"fmt"
)

func indented(ok bool) (int, error) {
	if ok { // want "the happy path is inside this if; invert the condition and return the error early"
		n := 1
		return n, nil
	}
	return 0, errors.New("not ok")
}

func early(ok bool) (int, error) {
	if !ok {
		return 0, errors.New("not ok")
	}
	return 1, nil
}

func literal() {
	f := func(ok bool) error {
		if ok { // want "the happy path is inside this if"
			record()
			return nil
		}
		return errors.New("not ok")
	}
	_ = f
}

func elseShort(err error) int {
	if err == nil { // want "handle the short else case first and return early so the longer path stays at the left margin"
		a := 1
		a++
	} else {
		return 0
	}
	return 1
}

func elseLong(err error) int {
	if err == nil {
		a := 1
		a++
	} else {
		b := 2
		b++
		return b
	}
	return 1
}

func bothReturn(err error) int {
	if err == nil { // want "handle the short else case first"
		a := 1
		return a
	} else {
		return 0
	}
}

func elseNoReturn(err error) int {
	n := 0
	if err == nil {
		n++
		n++
	} else {
		n--
	}
	return n
}

func elseIf(a, b bool) int {
	if a {
		return 1
	} else if b {
		return 2
	}
	return 0
}

func emptyElse(a bool) int {
	if a {
		a = false
	} else {
	}
	return 0
}

func noError(ok bool) int {
	if ok {
		return 1
	}
	return 0
}

func nilFallthrough(ok bool) error {
	if ok {
		record()
		return nil
	}
	return nil
}

func bare(ok bool) (err error) {
	if ok {
		record()
		return nil
	}
	return
}

func bareInner(ok bool) (err error) {
	if ok {
		record()
		return
	}
	return errors.New("x")
}

func withElse(ok bool) error {
	if ok {
		record()
		return nil
	} else {
		ok = false
	}
	return errors.New("x")
}

func notIf(ok bool) error {
	for range 1 {
	}
	return errors.New("x")
}

func emptyBody(ok bool) error {
	if ok {
	}
	return errors.New("x")
}

func noReturnInside(ok bool) error {
	if ok {
		ok = false
	}
	return errors.New("x")
}

func notReturnLast(ok bool) error {
	if ok {
		record()
		return nil
	}
	panic("x")
}

// record stands for the logic an if body does before it returns.
func record() {}

func single() error {
	return nil
}

func returnsNonError(ok bool) (int, string) {
	if ok {
		record()
		return 1, ""
	}
	return 0, "x"
}

func assembly() error

type failure struct{ err error }

func (f *failure) Error() string { return "failure" }

func NewFailure() error { return &failure{} }

func compute() (int, error) { return 0, nil }

func process() error { return nil }

func delegate(ok bool) (int, error) {
	if ok {
		record()
		return 1, nil
	}
	return compute()
}

func delegateError(ok bool) error {
	if ok {
		record()
		return nil
	}
	return process()
}

func delegatePosition(ok bool) (int, error) {
	if ok {
		record()
		return 1, nil
	}
	return 0, process()
}

func variable(ok bool, err error) error {
	if ok { // want "the happy path is inside this if"
		record()
		return nil
	}
	return (err)
}

func field(ok bool, f failure) error {
	if ok { // want "the happy path is inside this if"
		record()
		return nil
	}
	return f.err
}

func composite(ok bool) error {
	if ok { // want "the happy path is inside this if"
		record()
		return nil
	}
	return &failure{}
}

func formatted(ok bool) error {
	if ok { // want "the happy path is inside this if"
		record()
		return nil
	}
	return fmt.Errorf("x")
}

func constructed(ok bool) error {
	if ok { // want "the happy path is inside this if"
		record()
		return nil
	}
	return NewFailure()
}

func asserted(ok bool, v any) error {
	if ok {
		record()
		return nil
	}
	return v.(error)
}

func dynamic(ok bool, f func() error) error {
	if ok {
		record()
		return nil
	}
	return f()
}

func wrapped(ok bool, err error) (string, error) {
	if ok { // want "the happy path is inside this if"
		record()
		return "", nil
	}
	return "", errors.New(err.Error())
}

var errLimit = errors.New("limit")

// swallowed handles one kind of failure early and propagates the rest: the
// if is error handling, not an indented happy path.
func swallowed(err error) (int, error) {
	if errors.Is(err, errLimit) {
		record()
		return 0, nil
	}
	return 0, err
}

// sentinel compares the error with a sentinel, not with nil.
func sentinel(err error) error {
	if err == errLimit || (errLimit == err) {
		record()
		return nil
	}
	return err
}

// succeeded tests the error for success: the happy path is inside the if.
func succeeded(err error) (int, error) {
	if err == nil { // want "the happy path is inside this if"
		record()
		return 1, nil
	}
	return 0, err
}

// succeededReversed compares the other way round.
func succeededReversed(err error) (int, error) {
	if nil == err || errors.Is(err, errLimit) { // want "the happy path is inside this if"
		record()
		return 1, nil
	}
	return 0, err
}

// unrelated tests something other than the returned error.
func unrelated(ok bool, err error) (int, error) {
	if ok && errLimit != nil { // want "the happy path is inside this if"
		record()
		return 1, nil
	}
	return 0, err
}

// otherError classifies a different error than the one returned.
func otherError(cause, err error) error {
	if errors.Is(cause, errLimit) { // want "the happy path is inside this if"
		record()
		return nil
	}
	return err
}

// cancelled handles the failures that come with a cancelled context early.
func cancelled(err, ctxErr error) (int, error) {
	if err != nil && ctxErr != nil {
		record()
		return 0, nil
	}
	return 1, err
}

// loneReturn's if body is a single return: inverting it swaps two one-line
// returns and brings no logic to the margin.
func loneReturn(ok bool) error {
	if ok {
		return nil
	}
	return errors.New("not ok")
}

// lookup tries parallel maps, each returning on a hit: inverting the last
// would break the chain's shape.
func lookup(a, b map[string]int, key string) (int, error) {
	if n, ok := a[key]; ok {
		return n, nil
	}
	if n, ok := b[key]; ok {
		return n, nil
	}
	return 0, errLimit
}

// drift accepts a compound condition; inverting it needs its negation.
func drift(delta, limit int, ratio, maxRatio float64) error {
	if delta >= -limit && delta <= limit || ratio >= 1/maxRatio && ratio <= maxRatio {
		return nil
	}
	return errLimit
}

// chain is an if / else-if / else over alternatives: its last arm's else
// returns, but a guard clause would not make the chain clearer.
func chain(byID, byName string) (string, error) {
	var found string
	if byID != "" {
		found = byID
	} else if byName != "" {
		found = byName
		found += "!"
	} else {
		return "", errLimit
	}
	return found, nil
}

// chainHead's first if has a longer body and a returning else that is a
// block: it is the head of no chain, so it is flagged.
func chainHead(byID string) (string, error) {
	var found string
	if byID != "" { // want "handle the short else case first"
		found = byID
		found += "!"
	} else {
		return "", errLimit
	}
	return found, nil
}
