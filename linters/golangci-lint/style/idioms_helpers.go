package style

import (
	"go/ast"
	"go/types"

	"github.com/temporalio/canon/internal/syntax"
)

const builtinPanicName = "panic"

// errorName is the method of the error interface and a testing method
// that fails a test.
const idiomsErrorName = "Error"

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

const idiomsFmtPath = "fmt"
