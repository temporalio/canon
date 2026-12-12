// Package baregosupport supports tests: its pollers are test code.
package baregosupport

import "testing"

func poll(t *testing.T, types []int) {
	for range types {
		go t.Log()
	}
}
