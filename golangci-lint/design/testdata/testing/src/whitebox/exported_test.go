package whitebox // want `test file uses only the exported API; use package whitebox_test`

import "testing"

func localHelper() int { return Exported() }

func TestExported(t *testing.T) {
	t.Parallel()
	if localHelper() != 1 {
		t.Fatal("exported")
	}
}
