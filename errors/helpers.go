package errors

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

const pathErrors = "errors"

const pathSeparator = "/"

// panicName is the name of the builtin panic, and of the log level whose
// calls panic.
const panicName = "panic"

// none is the empty string, returned when there is no answer.
const none = ""

// isFunction reports whether a call invokes the package-level function
// pkgPath.name.
func isFunction(pass *analysis.Pass, call *ast.CallExpr, pkgPath, name string) bool {
	fn := syntax.CalleeFunc(pass, call)
	return fn != nil && fn.Pkg() != nil && fn.Signature().Recv() == nil && fn.Pkg().Path() == pkgPath && fn.Name() == name
}

const builtinPanicName = "panic"

// fatalName and fatalfName are the testing methods that end a test.
const fatalName = "Fatal"

const fatalfName = "Fatalf"

// Import paths the rules look for.
const testingPath = "testing"

const fmtPath = "fmt"

const errorsPath = "errors"

// panicBuiltin is the name of the built-in function panic.
const panicBuiltin = "panic"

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
