package whitebox // want `test file uses only the exported API; use package whitebox_test`

func pairTwo() int { return Exported() }

var _ = pairOne
