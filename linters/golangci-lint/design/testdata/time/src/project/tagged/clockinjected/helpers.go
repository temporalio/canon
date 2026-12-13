//go:build test_dep

package clockinjected

import (
	"time"

	"github.com/coder/quartz"
)

func Now(c quartz.Clock) time.Time { return time.Now() }
