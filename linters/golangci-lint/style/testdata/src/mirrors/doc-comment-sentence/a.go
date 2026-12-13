// Package docsentence holds doc comments to check.
package docsentence

// Something else.
func Kept() {} // want `doc comment should begin with "Kept"`

// Something else.
func Suppressed() {} //nolint:revive // the name is in the next sentence
