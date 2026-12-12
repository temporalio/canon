package typednil

import "error-typed-nil/errs"

type MyErr struct{}

func (*MyErr) Error() string { return "" }

type ValueErr struct{}

func (ValueErr) Error() string { return "" }

func a() error {
	var e *MyErr
	return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error; return the error interface`
}

func b() error { return &MyErr{} }

func c() error { return nil }

func d() (int, error) {
	return 0, newErr() // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
}

func e() error {
	var err error
	return err
}

func f() error {
	return (*MyErr)(nil) // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
}

func g() error { return ValueErr{} }

func h(ch chan *MyErr) error {
	return <-ch // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
}

func i() (*MyErr, error) { return nil, nil }

func j() (int, error) { return two() }

func two() (int, error) { return 0, nil }

func newErr() *MyErr { return nil }

func k() error {
	lit := func() error {
		var e *MyErr
		return e // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	return lit()
}

func l() { return }

func newAlloc() *MyErr { return &MyErr{} }

func newMixed(ok bool) *MyErr {
	if ok {
		return nil
	}
	return &MyErr{}
}

func newNamed() (e *MyErr) { return }

func alloc[T any]() *MyErr { return (&MyErr{}) }

var errBusy = &MyErr{}

type holder struct{ ErrField *MyErr }

func m(ok bool, h holder, param *MyErr, fn func() *MyErr) error {
	errLocal := newMixed(ok)
	switch {
	case ok:
		return newAlloc()
	case h.ErrField == nil:
		return h.ErrField // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	case param == nil:
		return param // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	case errLocal == nil:
		return errLocal // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	case fn != nil:
		return fn() // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	return errBusy
}

func n(i int) error {
	switch i {
	case 0:
		return newMixed(true) // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	case 1:
		return newNamed() // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	case 2:
		return alloc[int]()
	case 3:
		return errs.NewError()
	case 4:
		return errs.Make()
	case 5:
		return errs.ErrSentinel
	case 6:
		return errs.Err
	case 7:
		return errs.Errand // want `a nil \*error-typed-nil/errs.Error returned as an error is not a nil error`
	case 8:
		return errs.Plain // want `a nil \*error-typed-nil/errs.Error returned as an error is not a nil error`
	}
	switch i {
	case 10:
		return errs.Errorf("x")
	case 11:
		return errs.Maybe(false) // want `a nil \*error-typed-nil/errs.Error returned as an error is not a nil error`
	case 12:
		return errs.Called() // want `a nil \*error-typed-nil/errs.Error returned as an error is not a nil error`
	case 13:
		return errs.Fails() // want `a nil \*error-typed-nil/errs.Error returned as an error is not a nil error`
	case 14:
		return errs.Generated() // want `a nil \*error-typed-nil/errs.Error returned as an error is not a nil error`
	case 15:
		first, _ := errs.Two()
		return first // want `a nil \*error-typed-nil/errs.Error returned as an error is not a nil error`
	case 16:
		return errs.Errorf("y")
	}
	if i == 9 {
		return []*MyErr{nil}[0] // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	return errs.Hidden() // want `a nil \*error-typed-nil/errs.Error returned as an error is not a nil error`
}
