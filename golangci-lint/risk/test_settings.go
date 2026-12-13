package risk

import (
	"fmt"
	"time"
)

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
