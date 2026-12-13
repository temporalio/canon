package bug

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

func isFloat(typ types.Type) bool {
	basic, ok := typ.Underlying().(*types.Basic)
	return ok && basic.Info()&(types.IsFloat|types.IsComplex) != 0
}

func checkFloatEquality(pass *analysis.Pass) {
	syntax.Visit(pass, func(node ast.Node, stack []ast.Node) {
		binary, ok := syntax.IsEquality(node)
		if !ok || !isFloat(pass.TypesInfo.TypeOf(binary.X)) && !isFloat(pass.TypesInfo.TypeOf(binary.Y)) {
			return
		}
		if isConstant(pass, binary.X) && isConstant(pass, binary.Y) || types.ExprString(binary.X) == types.ExprString(binary.Y) {
			return
		}
		body := syntax.EnclosingBody(stack)
		if !computed(pass, body, binary.X) && !computed(pass, body, binary.Y) {
			return
		}
		if isZeroTest(pass, binary.X, binary.Y) || isZeroTest(pass, binary.Y, binary.X) {
			return
		}
		if body != nil && (ordered(body, binary.X, binary.Y) || isChangeTest(pass, body, binary)) {
			return
		}
		pass.Reportf(binary.Pos(), "floating-point values are rarely exactly equal; compare within a tolerance")
	})
}

// withoutConversions returns expr without parentheses and conversions.
func withoutConversions(pass *analysis.Pass, expr ast.Expr) ast.Expr {
	expr = ast.Unparen(expr)
	if call, ok := expr.(*ast.CallExpr); ok && len(call.Args) == 1 && pass.TypesInfo.Types[call.Fun].IsType() {
		return withoutConversions(pass, call.Args[0])
	}
	return expr
}

// isArithmetic reports whether expr, without parentheses and conversions,
// is a non-constant +, -, * or / expression of floating-point or complex
// type.
func isArithmetic(pass *analysis.Pass, expr ast.Expr) bool {
	binary, ok := withoutConversions(pass, expr).(*ast.BinaryExpr)
	return ok && !isConstant(pass, binary) && isFloat(pass.TypesInfo.TypeOf(binary)) &&
		(binary.Op == token.ADD || binary.Op == token.SUB || binary.Op == token.MUL || binary.Op == token.QUO)
}

// arithmeticAssignments are the assignment operators that compute.
func arithmeticAssignments() []token.Token {
	return []token.Token{token.ADD_ASSIGN, token.SUB_ASSIGN, token.MUL_ASSIGN, token.QUO_ASSIGN}
}

// computed reports whether expr is computed by floating-point arithmetic in
// body: it is an arithmetic expression, or a variable declared in body that
// body assigns one or updates with +=, -=, *= or /=. body is nil outside a
// function.
func computed(pass *analysis.Pass, body *ast.BlockStmt, expr ast.Expr) bool {
	if isArithmetic(pass, expr) {
		return true
	}
	obj, ok := syntax.ObjectOf(pass, withoutConversions(pass, expr))
	if !ok || body == nil || obj.Pos() < body.Pos() || obj.Pos() >= body.End() {
		return false
	}
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		if assign, ok := node.(*ast.AssignStmt); ok && slices.Contains(arithmeticAssignments(), assign.Tok) {
			found = found || syntax.RefersTo(pass, assign.Lhs[0], obj)
		}
		found = found || slices.ContainsFunc(syntax.ValuesAssignedTo(pass, node, obj), func(value ast.Expr) bool {
			return isArithmetic(pass, value)
		})
		return !found
	})
	return found
}

// isZeroTest reports whether zero is the constant 0 and value is not itself
// an arithmetic expression: a test for nothing accumulated, or a guard
// before dividing, where no rounding blurs the answer.
func isZeroTest(pass *analysis.Pass, zero, value ast.Expr) bool {
	constantValue := pass.TypesInfo.Types[zero].Value
	return constantValue != nil && constant.Sign(constantValue) == 0 && !isArithmetic(pass, value)
}

// isChangeTest reports whether binary asks whether a stored value changed:
// one operand is a snapshot of a stored value, and the other is the new
// value body stores in its place.
func isChangeTest(pass *analysis.Pass, body ast.Node, binary *ast.BinaryExpr) bool {
	return changes(pass, body, binary.X, binary.Y) || changes(pass, body, binary.Y, binary.X)
}

// changes reports whether snapshot is a variable that body sets only from a
// plain read of a stored value, and other is a value body stores in it:
// assigns to it or keys into a composite literal under its field name.
func changes(pass *analysis.Pass, body ast.Node, snapshot, other ast.Expr) bool {
	stored, ok := snapshotOf(pass, body, snapshot)
	if !ok {
		return false
	}
	field := stored[strings.LastIndex(stored, idiomsDot)+1:]
	value := types.ExprString(other)
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			for index, lhs := range node.Lhs {
				found = found || len(node.Rhs) == len(node.Lhs) && types.ExprString(lhs) == stored && types.ExprString(node.Rhs[index]) == value
			}
		case *ast.KeyValueExpr:
			found = found || types.ExprString(node.Key) == field && types.ExprString(node.Value) == value
		}
		return !found
	})
	return found
}

// snapshotOf returns the text of the stored value that expr, a variable,
// copies: body sets the variable once, from an identifier or a chain of
// field selections such as r.state.rate.
func snapshotOf(pass *analysis.Pass, body ast.Node, expr ast.Expr) (string, bool) {
	obj, ok := syntax.ObjectOf(pass, expr)
	if !ok {
		return "", false
	}
	var values []ast.Expr
	ast.Inspect(body, func(node ast.Node) bool {
		values = append(values, syntax.ValuesAssignedTo(pass, node, obj)...)
		return true
	})
	if len(values) != 1 || !isPlainRead(values[0]) {
		return "", false
	}
	return types.ExprString(values[0]), true
}

// isPlainRead reports whether expr is an identifier or a chain of
// selections on one.
func isPlainRead(expr ast.Expr) bool {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return true
	case *ast.SelectorExpr:
		return isPlainRead(expr.X)
	}
	return false
}

// isOrdering reports whether op is <, <=, > or >=.
func isOrdering(op token.Token) bool {
	return op == token.LSS || op == token.LEQ || op == token.GTR || op == token.GEQ
}

// ordered reports whether body compares x and y, in either order, with an
// ordering operator.
func ordered(body ast.Node, x, y ast.Expr) bool {
	left, right := types.ExprString(x), types.ExprString(y)
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		binary, ok := node.(*ast.BinaryExpr)
		if ok && isOrdering(binary.Op) {
			first, second := types.ExprString(binary.X), types.ExprString(binary.Y)
			found = first == left && second == right || first == right && second == left
		}
		return !found
	})
	return found
}
