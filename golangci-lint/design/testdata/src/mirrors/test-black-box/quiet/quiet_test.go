package quiet //nolint:testpackage // internals are tested here next

import "testing"

func TestExported(t *testing.T) {
	t.Parallel()
	if Exported() != 1 {
		t.Fatal("exported")
	}
}
