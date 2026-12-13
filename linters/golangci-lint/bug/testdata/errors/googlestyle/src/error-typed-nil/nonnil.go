package typednil

// busy is set once to a new value and never changed: it is never nil.
var busy = &MyErr{}

// made is set once by a constructor this package declares.
var made = newAlloc()

// swapped starts out allocated, but code assigns it later.
var swapped = &MyErr{}

// pinned starts out allocated, but code takes its address.
var pinned = &MyErr{}

// bare is declared without a value, so it is nil.
var bare *MyErr

var first, second = &MyErr{}, newMixed(true)

type alias = MyErr

// limited returns stable package-level variables.
func limited(i int) error {
	switch i {
	case 0:
		return busy
	case 1:
		return made
	case 2:
		return swapped // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	case 3:
		return pinned // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	case 4:
		return bare // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	case 5:
		return first
	}
	return second // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
}

func reset() {
	swapped = nil
	_ = &pinned
}

// allocatedByNew returns values new allocates.
func allocatedByNew(i int) error {
	e := new(MyErr)
	if i == 0 {
		return e
	}
	if i == 1 {
		return newByNew()
	}
	return new(alias)
}

func newByNew() *MyErr { return new(MyErr) }

// captured returns, from a function literal, a variable the enclosing
// function declares and allocates.
func captured() func() error {
	clientErr := new(MyErr)
	built := newAlloc()
	return func() error {
		if clientErr != built {
			return clientErr
		}
		return built
	}
}

// capturedNil returns, from a function literal, variables that may be nil.
func capturedNil(ok bool) func() error {
	maybe := newMixed(ok)
	var later *MyErr
	later = &MyErr{}
	return func() error {
		if ok {
			return later // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
		}
		return maybe // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
}

// literalHandler is a package-level function literal that returns a
// variable it allocates.
var literalHandler = func() error {
	e := &MyErr{}
	return func() error { return e }()
}

// switched returns the case variable of a type switch on an error: it
// holds the dynamic value of an error that was not nil.
func switched(err error) error {
	switch err := err.(type) {
	case *MyErr:
		return err
	case nil:
		return nil
	}
	return err
}

// switchedReassigned changes the case variable before returning it.
func switchedReassigned(err error) error {
	switch e := err.(type) {
	case *MyErr:
		e = nil
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	return err
}

// switchedAddressed takes the case variable's address.
func switchedAddressed(err error) error {
	switch e := err.(type) {
	case *MyErr:
		reload(&e)
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	return err
}

func reload(**MyErr) {}

// asserted returns the result of a type assertion it checked succeeded.
func asserted(err error) error {
	if e, ok := err.(*MyErr); ok {
		return e
	}
	return err
}

// assertedUnchecked returns the result of a type assertion it did not check.
func assertedUnchecked(err error) error {
	e, _ := err.(*MyErr)
	if other, ok := err.(*MyErr); other != nil {
		_ = ok
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	if found := true; found {
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	return err
}

// lookedUp returns a map's value, which may be a nil it stored.
func lookedUp(byName map[string]*MyErr, name string) error {
	if e, ok := byName[name]; ok {
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	return nil
}
