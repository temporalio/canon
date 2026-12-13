package clockinjected

import (
	"testing"
	"time"

	"github.com/coder/quartz"
)

// drive is test code without its tag: it imports testing.
func drive(t *testing.T, clock quartz.Clock, deadline time.Time) {
	if time.Now().After(deadline) {
		t.Fatal("deadline passed")
	}
}
