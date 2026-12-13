package assertbehaviour

import (
	"errors"
	"io/fs"
	"os"
)

type temporary interface{ Temporary() bool }

type myErr struct{}

func (*myErr) Error() string { return "" }

func f(err error, value any) {
	_, _ = err.(*myErr) // want "error asserted to a concrete type; assert for behaviour with an interface"
	_, _ = err.(temporary)
	_, _ = value.(string)
	switch err.(type) {
	case *myErr: // want "error asserted to a concrete type"
	case temporary, nil:
	}
	switch e := err.(type) {
	case *fs.PathError: // another module's type the code only tells apart
		_ = e.Path
	default:
	}
	switch value.(type) {
	case string:
	}
	var target *myErr
	_ = errors.As(err, &target) // want "error asserted to a concrete type"
	var behaviour temporary
	_ = errors.As(err, &behaviour)
	_ = errors.As(err, value)
	_ = errors.Is(err, os.ErrNotExist)
}

// Another module's type is flagged only where the code uses its behaviour,
// which an interface could assert.
func foreign(err error) {
	if pathErr, ok := err.(*fs.PathError); ok && pathErr.Timeout() { // want "error asserted to a concrete type"
		return
	}
	if pathErr, ok := err.(*fs.PathError); ok {
		_ = pathErr.Error() + pathErr.Unwrap().Error()
	}
	_ = err.(*fs.PathError).Timeout() // want "error asserted to a concrete type"
	_ = err.(*fs.PathError).Op
	var pathErr = err.(*fs.PathError) // want "error asserted to a concrete type"
	_ = pathErr.Timeout()
	var a, b = err.(*fs.PathError), 1
	_, _ = a.Timeout(), b
	var c, d *fs.PathError
	c, d = err.(*fs.PathError), nil
	_, _ = c.Timeout(), d
	(func(*fs.PathError))(nil)(err.(*fs.PathError))
	switch e := err.(type) {
	case *fs.PathError: // want "error asserted to a concrete type"
		_ = e.Timeout()
	case *myErr, *os.LinkError: // want "error asserted to a concrete type"
	}
	var target *fs.PathError
	if errors.As(err, &target) && target.Timeout() { // want "error asserted to a concrete type"
		return
	}
	var plain *fs.PathError
	_ = errors.As(err, &plain)
	_ = errors.As(err, new(*fs.PathError))
	holder := struct{ target *fs.PathError }{}
	_ = errors.As(err, &holder.target) // want "error asserted to a concrete type"
	_ = holder.target.Timeout()
	type local struct{ error }
	var direct local
	_ = errors.As(err, &direct) // want "error asserted to a concrete type"
}

func tupleAs(args func() (error, any)) bool {
	return errors.As(args())
}
