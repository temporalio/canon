package bug

// newBuiltin is the name of the built-in function new.
const newBuiltin = "new"

// isFatal reports whether a testing method stops the test.
func isFatal(method string) bool {
	switch method {
	case "Fatal", "Fatalf", "FailNow", "Skip", "Skipf", "SkipNow":
		return true
	}
	return false
}
