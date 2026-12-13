package whitebox // want `test file uses only the exported API; use package whitebox_test`

// The pair of files refer only to each other, so they can move together.
func pairOne() int { return pairTwo() + ExportedFromTest() }
