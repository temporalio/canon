package idioms

import (
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/syntax"
)

const nilName = "nil"

// ifThenReturn is the length of the shape it names: an if statement
// followed by a return statement.
const ifThenReturn = 2

// hidingBody is the fewest statements an if body has when it hides
// happy-path logic: something besides its return.
const hidingBody = 2

func checkLineOfSight(pass *analysis.Pass) {
	for _, file := range syntax.Handwritten(pass.Files) {
		// chained holds the ifs that are the else of another if: arms of an
		// if / else-if chain over alternatives.
		chained := map[*ast.IfStmt]bool{}
		ast.Inspect(file, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.FuncDecl:
				checkIndentedSuccess(pass, node.Type, node.Body)
			case *ast.FuncLit:
				checkIndentedSuccess(pass, node.Type, node.Body)
			case *ast.IfStmt:
				if next, ok := node.Else.(*ast.IfStmt); ok {
					chained[next] = true
				}
				if !chained[node] {
					checkLongIf(pass, node)
				}
			}
			return true
		})
	}
}

// checkIndentedSuccess flags
//
//	if ok {
//		...
//		return x, nil
//	}
//	return y, err
//
// when the if body has statements besides its return. An if whose body is
// a lone return hides no logic: inverting it only swaps two one-line
// returns.
func checkIndentedSuccess(pass *analysis.Pass, signature *ast.FuncType, body *ast.BlockStmt) {
	results := syntax.FieldTypes(pass, signature.Results)
	if body == nil || len(body.List) < ifThenReturn || len(results) == 0 ||
		!types.Identical(results[len(results)-1], syntax.ErrorType()) {
		return
	}
	count := len(body.List)
	last, ok := body.List[count-1].(*ast.ReturnStmt)
	if !ok || !returnsErrorValue(pass, last, len(results)) {
		return
	}
	ifStmt, ok := body.List[count-ifThenReturn].(*ast.IfStmt)
	if !ok || ifStmt.Else != nil || len(ifStmt.Body.List) < hidingBody {
		return
	}
	inner, ok := ifStmt.Body.List[len(ifStmt.Body.List)-1].(*ast.ReturnStmt)
	if ok && returnsNilError(inner) && !classifiesError(pass, ifStmt.Cond, last.Results[len(last.Results)-1]) {
		pass.Reportf(ifStmt.Pos(), "the happy path is inside this if; invert the condition and return the error early")
	}
}

// returnsErrorValue reports whether the return statement visibly fails:
// it lists every result, and its error is a variable other than nil, a
// field or package member, a composite literal, or a call that constructs
// an error. A return that delegates to a call, such as return f(x) or
// return nil, f(x), is the function's main path, not a failure.
func returnsErrorValue(pass *analysis.Pass, ret *ast.ReturnStmt, results int) bool {
	if len(ret.Results) != results {
		return false
	}
	switch value := ast.Unparen(ret.Results[results-1]).(type) {
	case *ast.Ident:
		return value.Name != nilName
	case *ast.SelectorExpr, *ast.CompositeLit, *ast.UnaryExpr:
		return true
	case *ast.CallExpr:
		return constructsError(pass, value)
	}
	return false
}

// constructsError reports whether the call is fmt.Errorf, a function of a
// package named errors, or a function or method whose name starts with New.
func constructsError(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok {
		return false
	}
	return path.Base(fn.Pkg().Path()) == "errors" || fn.Pkg().Path() == formatPackagePath && fn.Name() == "Errorf" ||
		strings.HasPrefix(fn.Name(), "New")
}

// classifiesError reports whether cond picks out particular failures in the
// error variable the final return propagates, as errors.Is(err, ErrX) and
// err != nil && ctx.Err() != nil do, without testing it for success with
// err == nil. Such an if handles one kind of failure and returns early, which
// is what line of sight asks for; the return after it is the rest of the
// error handling, not a path the if hides.
func classifiesError(pass *analysis.Pass, cond, returned ast.Expr) bool {
	ident, ok := ast.Unparen(returned).(*ast.Ident)
	if !ok {
		return false
	}
	variable := pass.TypesInfo.Uses[ident]
	uses, nilChecks := 0, 0
	ast.Inspect(cond, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.Ident:
			if pass.TypesInfo.Uses[node] == variable {
				uses++
			}
		case *ast.BinaryExpr:
			if node.Op == token.EQL && comparesWithNil(pass, node, variable) {
				nilChecks++
			}
		}
		return true
	})
	return uses > 0 && nilChecks == 0
}

// comparesWithNil reports whether a binary expression compares variable
// with nil.
func comparesWithNil(pass *analysis.Pass, expr *ast.BinaryExpr, variable types.Object) bool {
	is := func(operand ast.Expr, want func(types.Object) bool) bool {
		ident, ok := ast.Unparen(operand).(*ast.Ident)
		return ok && want(pass.TypesInfo.Uses[ident])
	}
	isVariable := func(obj types.Object) bool { return obj == variable }
	isNil := func(obj types.Object) bool { _, ok := obj.(*types.Nil); return ok }
	return is(expr.X, isVariable) && is(expr.Y, isNil) || is(expr.X, isNil) && is(expr.Y, isVariable)
}

// returnsNilError reports whether the return statement's last result is
// the identifier nil. A bare return counts as not returning nil.
func returnsNilError(ret *ast.ReturnStmt) bool {
	if len(ret.Results) == 0 {
		return false
	}
	ident, ok := ret.Results[len(ret.Results)-1].(*ast.Ident)
	return ok && ident.Name == nilName
}

// checkLongIf flags an if whose else block returns and is shorter than its
// body, whether or not the body returns too: Ryer's "avoid else returns;
// consider flipping the if statement". The caller skips an if that is
// another if's else.
func checkLongIf(pass *analysis.Pass, ifStmt *ast.IfStmt) {
	elseBlock, ok := ifStmt.Else.(*ast.BlockStmt)
	if !ok || len(elseBlock.List) == 0 || len(ifStmt.Body.List) <= len(elseBlock.List) {
		return
	}
	if _, returns := elseBlock.List[len(elseBlock.List)-1].(*ast.ReturnStmt); !returns {
		return
	}
	pass.Reportf(ifStmt.Pos(), "handle the short else case first and return early so the longer path stays at the left margin")
}
