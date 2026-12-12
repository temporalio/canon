package errcompare

import (
	"errors"
	"io"
)

var ErrX = errors.New("x")

type MyErr struct{}

func (*MyErr) Error() string { return "" }

func (e *MyErr) Is(target error) bool { return target == ErrX }

func (e *MyErr) Unwrap() error {
	var err error
	return err
}

func f(err error, v any, a, b *MyErr, x, y int) {
	_ = err == io.EOF // want `use errors.Is, which sees through wrapping`
	_ = io.EOF != err // want `use errors.Is, which sees through wrapping`
	_ = err != nil
	_ = nil == err
	_ = a == b
	_ = x == y
	_ = x < y
	if e, ok := err.(*MyErr); ok { // want `use errors.As, which sees through wrapping`
		_ = e
	}
	switch err.(type) { // want `use errors.As, which sees through wrapping, instead of a type switch`
	case *MyErr:
	}
	switch e := err.(type) { // want `use errors.As, which sees through wrapping, instead of a type switch`
	case *MyErr:
		_ = e
	}
	switch v.(type) {
	case int:
	}
	switch w := v.(type) {
	case int:
		_ = w
	}
	_, _ = v.(int)
}

func Is(a, b error) bool { return a == b } // want `use errors.Is, which sees through wrapping`
