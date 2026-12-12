package bug

import (
	"go/ast"
	"go/version"

	"golang.org/x/tools/go/analysis"
)

// go124 is the Go version that added testing.T.Context and testing.B.Loop.
const go124 = "go1.24"

// atLeastGo124 reports whether file is compiled at Go 1.24 or later.
func atLeastGo124(pass *analysis.Pass, file *ast.File) bool {
	return version.Compare(pass.TypesInfo.FileVersions[file], go124) >= 0
}
