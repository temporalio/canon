package errors

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// assignedObject returns the variable a value is assigned to by its parent
// statement, or nil.
func assignedObject(pass *analysis.Pass, parent ast.Node, value ast.Expr) types.Object {
	switch parent := parent.(type) {
	case *ast.AssignStmt:
		for index, rhs := range parent.Rhs {
			if rhs == value && len(parent.Lhs) == len(parent.Rhs) {
				if obj, ok := syntax.ObjectOf(pass, parent.Lhs[index]); ok {
					return obj
				}
			}
		}
	case *ast.ValueSpec:
		for index, rhs := range parent.Values {
			if rhs == value && len(parent.Names) == len(parent.Values) {
				return pass.TypesInfo.ObjectOf(parent.Names[index])
			}
		}
	}
	return nil
}
