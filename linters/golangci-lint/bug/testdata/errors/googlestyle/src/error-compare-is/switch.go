package errcompare

import "io"

func kind(err error) string {
	switch err {
	case nil:
		return "none"
	case io.EOF: // want `use errors.Is, which sees through wrapping, instead of a switch on the error`
		return "eof"
	case io.ErrUnexpectedEOF, io.ErrShortWrite: // want `use errors.Is, which sees through wrapping, instead of a switch on the error` `use errors.Is, which sees through wrapping, instead of a switch on the error`
		return "short"
	}
	switch {
	case err == nil:
		return "none"
	}
	switch name := "x"; name {
	case "x":
		return name
	}
	return ""
}
