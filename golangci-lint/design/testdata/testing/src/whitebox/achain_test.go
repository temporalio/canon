package whitebox

// chainUser uses only the exported API, but needs chainMiddle, unexported
// in zchain_test.go, which internal_test.go ties to the package.
func chainUser() int { return chainMiddle() }
