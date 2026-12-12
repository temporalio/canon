// Package faultinjection is a fault-injection facility: its interfaces are
// how it works, not an ad-hoc seam a failpoint would replace.
package faultinjection

type faultGenerator interface {
	generate(method string) error
}

var _ faultGenerator
