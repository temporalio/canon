package duplicates

import "testing"

func makeThing(t *testing.T) int {
	t.Helper()
	return 1
}

func makeOther(t *testing.T) int {
	t.Helper()
	return 1
}

func oneLiner() int { return 1 }

func Testify(t *testing.T) {
	t.Helper()
	t.Log("x")
}

func TestA(t *testing.T) {
	t.Log("same")
	t.Log("body")
}

type thing struct{}

func (thing) helper(t *testing.T) int {
	t.Helper()
	return 1
}
