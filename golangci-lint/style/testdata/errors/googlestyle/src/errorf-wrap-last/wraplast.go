package wraplast

import (
	"errors"
	"fmt"
)

func f(err, other error, format string) {
	_ = fmt.Errorf("x: %w", err)
	_ = fmt.Errorf("%w", err)
	_ = fmt.Errorf("%w: x", err)               // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("a: %w, b: %w", err, other) // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("x %w", err)                // want `put %w at the end of the format, after ": "`
	_ = fmt.Errorf("plain")
	_ = fmt.Errorf(format, err)
	_ = errors.New("x %w")
}

func verbs(err error, detail string, width, precision int) {
	_ = fmt.Errorf("use %%w here: %w", err)
	_ = fmt.Errorf("literal %%w")
	_ = fmt.Errorf("%[1]w (lookup failed)", err) // want "put %w at the end"
	_ = fmt.Errorf("lookup failed: %[1]w", err)
	_ = fmt.Errorf("lookup %s: %w", detail, err)
	_ = fmt.Errorf("%[4]*.[2]*[3]s: %[1]w", err, precision, detail, width)
	_ = fmt.Errorf("%[3]*.[4]*[1]s %w: %[2]w", detail, err, width, precision) // want "put %w at the end"
	_ = fmt.Errorf("%[2]w: %[1]s", detail, errMissingService)
	_ = fmt.Errorf("%[2]w: %v", errMissingService, err, detail) // want "put %w at the end"
	_ = fmt.Errorf("%w: %*.*s: %w", errMissingService, width, precision, detail, err)
	_ = fmt.Errorf("lookup: %+[1]w", err)
}
