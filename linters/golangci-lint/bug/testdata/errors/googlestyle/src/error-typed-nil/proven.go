package typednil

import "errors"

// allocatedLocal returns a variable that only ever holds new values.
func allocatedLocal(cause error) error {
	handlerErr := &MyErr{}
	if cause != nil {
		handlerErr = newAlloc()
	}
	var other = &MyErr{}
	_ = other
	return handlerErr
}

func declaredAllocated() error {
	var e = &MyErr{}
	return e
}

func declaredBare() error {
	var e, f *MyErr = nil, &MyErr{}
	_ = f
	return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
}

func reassignedNil() error {
	e := &MyErr{}
	e = nil
	return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
}

func fromPair(pair func() (*MyErr, bool)) error {
	e, _ := pair()
	return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
}

func addressTaken(fill func(**MyErr)) error {
	e := &MyErr{}
	fill(&e)
	return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
}

func multiSpec(pair func() (*MyErr, int)) error {
	var e, n = pair()
	_ = n
	return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
}

func setInClosure() error {
	e := &MyErr{}
	func() { e = nil }()
	return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
}

// checked returns variables only where a check proved them non-nil.
func checked(e *MyErr, err error, ok bool) error {
	switch {
	case ok:
		if e != nil {
			return e
		}
	case !ok:
		if ok && nil != e {
			return e
		}
	case err == nil:
		if e == nil {
			return nil
		} else {
			return e
		}
	case err != nil:
		if appErr, found := errors.AsType[*MyErr](err); found {
			return appErr
		}
	}
	var target *MyErr
	if errors.As(err, &target) {
		return target
	}
	if e != nil || ok {
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	if e == nil {
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	return e
}

func earlyReturn(e *MyErr) error {
	if e == nil {
		return nil
	}
	return e
}

func earlyNoReturn(e *MyErr, other *MyErr) error {
	if other == nil {
		return nil
	}
	if e == nil {
	}
	if e == nil {
		println()
	}
	if e != nil {
		return nil
	}
	return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
}

func otherChecks(e *MyErr, err error, ok bool, found func() bool) error {
	if e2, found := errors.AsType[*MyErr](err); found {
		_ = e2
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	if _, found := errors.AsType[*MyErr](err); found {
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	if e2, found := errors.AsType[*MyErr](err); ok {
		_, _ = e2, found
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	if ok := found(); ok {
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	if errors.Is(err, err) {
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	var target *MyErr
	if errors.As(err, &e) {
		return target // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	if errors.As(err, target) {
		return target // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	if e == nil {
		return nil
	} else if e != nil {
		return e
	}
	return e
}

var lastErr *MyErr

func packageVariable(ok bool) error {
	if !ok {
		return lastErr // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	return nil
}

func negated(e *MyErr, ok bool) error {
	if !ok {
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	return nil
}
