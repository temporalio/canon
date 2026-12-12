package testing

import (
	"fmt"
	"time"

	"golang.org/x/tools/go/analysis"
)

// The sources the rules come from: Temporal's own conventions, written
// down in documents that are not public.
// conventionSource cites them.
const conventionSource = "Temporal convention"

// check inspects one package.
type check func(pass *analysis.Pass)

// duration is a time.Duration written in settings as a string such as "3m".
type duration time.Duration

// MarshalText formats the duration as a string such as "3m0s".
func (d duration) MarshalText() ([]byte, error) {
	return []byte(time.Duration(d).String()), nil
}

// UnmarshalText decodes a duration string such as "3m".
func (d *duration) UnmarshalText(data []byte) error {
	text := string(data)
	parsed, err := time.ParseDuration(text)
	if err != nil {
		return fmt.Errorf("parsing duration %q: %w", text, err)
	}
	*d = duration(parsed)
	return nil
}
