package variadictested

import "testing"

func TestApply(t *testing.T) {
	items := make([]batch, 3)
	if apply(items) != 3 || run() != 1 {
		t.Fail()
	}
}
