// Package errs declares errors for another package to return.
package errs

type Error struct{}

func (*Error) Error() string { return "" }

var (
	ErrSentinel = &Error{}
	Err         = &Error{}
	errHidden   = &Error{}
	Errand      = &Error{}
	Plain       = &Error{}
)

func NewError() *Error { return &Error{} }

func Make() *Error { return &Error{} }

func Hidden() *Error { return errHidden }

// Errorf always allocates, as nexus.HandlerErrorf does.
func Errorf(format string, args ...any) *Error {
	if format == "" {
		return new(Error)
	}
	defer func() { _ = func() *Error { return nil }() }()
	return &Error{}
}

func Maybe(ok bool) *Error {
	if ok {
		return &Error{}
	}
	return nil
}

func Two() (*Error, *Error) { return &Error{}, &Error{} }

func Called() *Error { return Make() }

func Fails() *Error { panic("unreachable") }

//line generated.go:1
func Generated() *Error { return &Error{} }
