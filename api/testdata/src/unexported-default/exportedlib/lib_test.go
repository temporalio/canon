package exportedlib

import "testing"

// ExportedHelper is exported for the external test package, as
// export_test.go files do.
func ExportedHelper() {}

func BenchmarkX(b *testing.B) {}

var Shared = 1
