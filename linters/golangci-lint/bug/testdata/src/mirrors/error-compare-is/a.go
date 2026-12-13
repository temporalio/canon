package errcompare

import "io"

func f(err error) {
	_ = err == io.EOF // want `use errors.Is, which sees through wrapping`
	_ = err == io.EOF //nolint:errorlint // io.EOF is never wrapped here
}
