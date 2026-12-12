package wraplast

import (
	"errors"
	"fmt"
	"io"
)

// kind is an error type whose values are categories.
type kind string

func (k kind) Error() string { return string(k) }

func newInternal(message string) error { return kind(message) }

func newEmpty() error { return kind("") }

func status(code int, message string) error { return fmt.Errorf("%d: %s", code, message) }

var errMissingService = fmt.Errorf("missing service")

type holder struct{ err error }

// exhausted is an error type whose values, built from constants, are
// categories.
type exhausted struct {
	cause   int
	message string
}

func (e *exhausted) Error() string { return e.message }

func sentinels(err error, h holder, name string) {
	_ = fmt.Errorf("%w: find fortune database: %v", errMissingService, err)
	_ = fmt.Errorf("%w: %s", io.ErrUnexpectedEOF, name)
	_ = fmt.Errorf("%w: %s", (errMissingService), name)
	_ = fmt.Errorf("%w: %v", err, name)          // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("%w: %v", h.err, name)        // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("%w: %v", holder{}.err, name) // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("%w %s", errMissingService, name)
	_ = fmt.Errorf("%w. provided version: %s", errMissingService, name)
	_ = fmt.Errorf("%w: ") // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("%w: %w", errMissingService, err)
	_ = fmt.Errorf("%w: lookup: %w", errMissingService, err)
	_ = fmt.Errorf("%w: %w", newInternal("node lookup failed"), err)
	_ = fmt.Errorf("%w: %v", status(13, "internal"), name)
	_ = fmt.Errorf("%w: %w", kind("stale"), err)
	_ = fmt.Errorf("%w: %w", err, errMissingService)                        // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("%w: %w", newInternal(name), err)                        // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("%w: %w", newEmpty(), err)                               // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("%w: %w", errors.New("x"), err)                          // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("%w: %w (%w)", errMissingService, err, err)              // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("%w: %s (%w)", errMissingService, name, err)             // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("%w: %w: %w", errMissingService, errMissingService, err) // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("%w: %w", &exhausted{cause: 1, message: "circuit breaker rejection"}, err)
	_ = fmt.Errorf("%w: %w", (&exhausted{1, "rejected"}), err)
	_ = fmt.Errorf("%w: %w", &exhausted{}, err)
	_ = fmt.Errorf("%w: %w", &exhausted{cause: 1, message: name}, err) // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("%w: %w", &exhausted{1, name}, err)                 // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("%w: %v", exhausted{cause: 1}, err)
	_ = fmt.Errorf("%w: %s", fmt.Errorf("x"), name) // want `put %w at the end of the format, after ": "`
}

func received(errs chan error, err error) {
	_ = fmt.Errorf("%w: %w", <-errs, err) // want `put %w at the end of the format, after ": "`
}

const errInvalidName = kind("invalid name")

func constantSentinel(name string) {
	_ = fmt.Errorf("%w: invalid value %q", errInvalidName, name)
	const local = kind("local")
	_ = fmt.Errorf("%w: invalid value %q", local, name) // want "put %w at the end"
}
