package whitebox_test

import (
	"testing"

	"whitebox"
)

func TestExternal(t *testing.T) {
	t.Parallel()
	_ = whitebox.Exported()
}
