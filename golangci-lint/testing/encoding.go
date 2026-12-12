package testing

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// protoReflect is the method every protocol buffer message has.
const protoReflect = "ProtoReflect"

// isTestifyComparison reports whether fn is one of testify's equality
// assertions.
func isTestifyComparison(fn *types.Func) bool {
	return slices.Contains([]string{"Equal", "NotEqual", "EqualValues", "NotEqualValues", "Exactly", "ObjectsAreEqual"}, syntax.TestifyAssertion(fn))
}

func checkTestifyProtoEqual(pass *analysis.Pass) {
	syntax.Visit(pass, func(node ast.Node, _ []ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return
		}
		fn := syntax.CalleeFunc(pass, call)
		if !isTestifyComparison(fn) {
			return
		}
		if slices.ContainsFunc(syntax.ComparedArgs(fn, call), func(arg ast.Expr) bool {
			typ := pass.TypesInfo.TypeOf(arg)
			return syntax.IsMessage(typ) || syntax.IsMessageValue(typ)
		}) {
			pass.Reportf(call.Pos(), "testify compares messages with reflection; use cmp.Diff with protocmp.Transform()")
		}
	})
}
