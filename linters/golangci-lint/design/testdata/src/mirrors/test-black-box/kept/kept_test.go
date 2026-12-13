package kept // want `test file uses only the exported API; use package kept_test`

import "testing"

func TestExported(t *testing.T) {
	t.Parallel()
	if Exported() != 1 {
		t.Fatal("exported")
	}
}
