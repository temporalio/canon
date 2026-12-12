package whitebox

// sharedCounter uses only the exported API, but internal_test.go, which must
// stay, calls it.
func sharedCounter() *Counter { return &Counter{} }
