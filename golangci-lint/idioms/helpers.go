package idioms

import (
	"go/ast"
	"go/types"

	"github.com/temporalio/lintx/internal/syntax"
)

// panicName is the name of the builtin panic, and of the log level whose
// calls panic.
const panicName = "panic"

const builtinPanicName = "panic"

// fatalName and fatalfName are the testing methods that end a test.
const fatalName = "Fatal"

const fatalfName = "Fatalf"

// errorName is the method of the error interface and a testing method
// that fails a test.
const errorName = "Error"

// terminating returns what kind of statement ends a block, or "" when the
// block does not end in return, break, continue, goto or panic.
func terminating(info *types.Info, block *ast.BlockStmt) string {
	if len(block.List) == 0 {
		return ""
	}
	switch last := block.List[len(block.List)-1].(type) {
	case *ast.ReturnStmt:
		return "return"
	case *ast.BranchStmt:
		return last.Tok.String()
	case *ast.ExprStmt:
		if syntax.IsPanicCall(info, last.X) {
			return builtinPanicName
		}
	}
	return ""
}

const fmtPath = "fmt"
