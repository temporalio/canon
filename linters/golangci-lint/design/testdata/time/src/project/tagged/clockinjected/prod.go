//go:build test_dep || !test_dep

package clockinjected

import "github.com/coder/quartz"

func Later(c quartz.Clock) { _ = now() }
