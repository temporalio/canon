package whitebox

import "testing"

// TestNeeds uses only the exported API, but needs internalValue, unexported
// in a file that must stay.
func TestNeeds(t *testing.T) {
	t.Parallel()
	if internalValue() != 1 {
		t.Fatal("internal")
	}
}
