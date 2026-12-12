package whitebox

import "testing"

func TestInternal(t *testing.T) {
	t.Parallel()
	if helper() != 1 {
		t.Fatal("helper")
	}
}

// internalValue is unexported and declared in a file that must stay.
func internalValue() int { return helper() + sharedCounter().count + chainEnd() }

// ExportedFromTest is exported: an external test package can use it.
func ExportedFromTest() int { return helper() }
