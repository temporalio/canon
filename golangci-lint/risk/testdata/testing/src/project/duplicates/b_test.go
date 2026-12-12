package duplicates

import "testing"

func makeThingAgain(t *testing.T) int { // want "makeThingAgain duplicates makeThing in a_test.go; make it a method on the type it helps test"
	// A comment does not make it different.
	t.Helper()
	return 1
}

func makeThingDifferently(t *testing.T) int {
	t.Helper()
	return 2
}

func oneLinerAgain() int { return 1 }

func Testify2(t *testing.T) { // want "Testify2 duplicates Testify in a_test.go"
	t.Helper()
	t.Log("x")
}

func TestB(t *testing.T) {
	t.Log("same")
	t.Log("body")
}

func Test(t *testing.T) {
	t.Log("same")
	t.Log("body")
}

func (thing) helperAgain(t *testing.T) int {
	t.Helper()
	return 1
}
