package errorsyntax

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// isFunction reports whether a call invokes the package-level function
// pkgPath.name.
func IsFunction(pass *analysis.Pass, call *ast.CallExpr, pkgPath, name string) bool {
	fn := syntax.CalleeFunc(pass, call)
	return fn != nil && fn.Pkg() != nil && fn.Signature().Recv() == nil && fn.Pkg().Path() == pkgPath && fn.Name() == name
}

// Import paths the rules look for.
const testingPath = "testing"

const ErrorsPath = "errors"

// panicBuiltin is the name of the built-in function panic.
const PanicBuiltin = "panic"
