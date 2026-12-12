//go:build test_dep || !test_dep

package clockinjected

import (
	"time"

	"github.com/coder/quartz"
)

func now() time.Time {
	var c quartz.Clock
	_ = c.Now()
	return time.Now()
}
