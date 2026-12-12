// Package noisy is a foundation package that logs.
package noisy

import (
	"foundation/logger" // want `foundation package imports logging package foundation/logger; foundation packages must not log`
	"log"               // want `foundation package imports logging package log; foundation packages must not log`
)

var _ = log.Prefix

var _ logger.Logger
