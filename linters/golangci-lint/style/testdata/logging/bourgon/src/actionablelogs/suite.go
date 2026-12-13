package actionablelogs

import (
	"log"
	"testing"
)

// startChild is a test helper: its log is the test's output.
func startChild(t *testing.T) {
	t.Helper()
	log.Println("Starting child execution")
}
