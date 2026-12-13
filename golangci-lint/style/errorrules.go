package style

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/errorsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

const errorsErrorfName = "Errorf"

// errorsNewName is the name of errors.New.
const errorsNewName = "New"

// wrapLastDoc explains what errorf-wrap-last flags.
const wrapLastDoc = "Flags fmt.Errorf whose literal format string contains %w but does not end with \": %w\" (or equal " +
	"\"%w\"). The guide's exception for sentinel errors, which serve as a primary categorization of the failure, " +
	"is not flagged: a format that starts with %w whose operand is a category, so that it reads first, as in " +
	"fmt.Errorf(\"%w: find fortune database: %v\", ErrInternal, err); the guide places the category at \"the " +
	"beginning of the error string\" and names no separator to follow it, so \"%w. version %v\" and \"%w from %v\" are not " +
	"flagged either. A category is a package-level variable or error constant, of this package or another, or an error built " +
	"from constants alone: a call with constant arguments, such as serviceerror.NewInternal(\"node lookup " +
	"failed\") (errors.New and fmt.Errorf aside, which build errors no caller can test for), or a composite " +
	"literal, or its address, whose elements are all constants, such as &serviceerror.ResourceExhausted{Cause: " +
	"enumspb.RESOURCE_EXHAUSTED_CAUSE_CIRCUIT_BREAKER_OPEN, Message: \"circuit breaker rejection\"}. Such a format may also wrap the cause with a second %w at the end, as in " +
	"fmt.Errorf(\"%w: %w\", ErrStale, err): the category reads first and the chain then prints newest to oldest. " +
	"Any other format with more than one %w is flagged. Package main is checked too: where %w sits decides " +
	"how the message reads, whoever prints it."

// errorfFormat returns the literal format string of a fmt.Errorf call.
func errorfFormat(pass *analysis.Pass, call *ast.CallExpr) (string, bool) {
	if !syntax.IsPackageFunc(syntax.CalleeFunc(pass, call), errorsFmtPath, errorsErrorfName) || len(call.Args) == 0 {
		return "", false
	}
	return syntax.StringLiteral(call.Args[0])
}

func checkWrapLast(pass *analysis.Pass) {
	syntax.EachCall(pass, func(call *ast.CallExpr) {
		format, ok := errorfFormat(pass, call)
		if !ok {
			return
		}
		args := call.Args[1:]
		var first, last syntax.FormatVerb
		count := 0
		for verb := range syntax.FormatVerbs(format) {
			if verb.Verb != 'w' {
				continue
			}
			if count == 0 {
				first = verb
			}
			last = verb
			count++
		}
		if count == 0 {
			return
		}
		endsWithWrap := last.End == len(format) &&
			(last.Start == 0 || strings.HasSuffix(format[:last.Start], ": "))
		categoryFirst := first.Start == 0 && first.Arg < len(args) && !call.Ellipsis.IsValid() &&
			(isPackageCategory(pass, args[first.Arg]) || constructsCategory(pass, args[first.Arg]))
		placed := false
		switch count {
		case 1:
			placed = endsWithWrap || categoryFirst
		case wrapsWithCategory:
			placed = categoryFirst && endsWithWrap
		}
		if !placed {
			pass.Reportf(call.Pos(), "put %%w at the end of the format, after \": \"")
		}
	})
}

// wrapsWithCategory is the number of %w verbs in a format that wraps both a
// category, first, and a cause, last.
const wrapsWithCategory = 2

// constructsCategory reports whether expr builds an error from constants
// alone, such as serviceerror.NewInternal("lookup failed") or
// status.Error(codes.Internal, "internal"). No cause goes into such an
// error, so it names the kind of failure, as a sentinel does. errors.New and
// fmt.Errorf build errors that no caller could test for, and do not count.
func constructsCategory(pass *analysis.Pass, expr ast.Expr) bool {
	if literal, ok := compositeLiteral(expr); ok {
		return constantElements(pass, literal)
	}
	call, _ := ast.Unparen(expr).(*ast.CallExpr)
	if call == nil || len(call.Args) == 0 {
		return false
	}
	fn := syntax.CalleeFunc(pass, call)
	if syntax.IsPackageFunc(fn, errorsyntax.ErrorsPath, errorsNewName) || syntax.IsPackageFunc(fn, errorsFmtPath, errorsErrorfName) {
		return false
	}
	for _, arg := range call.Args {
		if pass.TypesInfo.Types[arg].Value == nil {
			return false
		}
	}
	return true
}

// compositeLiteral returns the composite literal expr is, or whose address
// it takes, as in &serviceerror.ResourceExhausted{...}.
func compositeLiteral(expr ast.Expr) (*ast.CompositeLit, bool) {
	expr = ast.Unparen(expr)
	if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		expr = ast.Unparen(unary.X)
	}
	literal, ok := expr.(*ast.CompositeLit)
	return literal, ok
}

// constantElements reports whether every element of the composite literal,
// or every value of a keyed one, is a constant: an error value built that
// way holds no cause, so it names the kind of failure, as a sentinel does.
func constantElements(pass *analysis.Pass, literal *ast.CompositeLit) bool {
	for _, element := range literal.Elts {
		if keyed, ok := element.(*ast.KeyValueExpr); ok {
			element = keyed.Value
		}
		if pass.TypesInfo.Types[element].Value == nil {
			return false
		}
	}
	return true
}

// isPackageCategory reports whether expr names a package-level variable or
// error constant, of this package or another: a sentinel error.
func isPackageCategory(pass *analysis.Pass, expr ast.Expr) bool {
	var ident *ast.Ident
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		ident = expr
	case *ast.SelectorExpr:
		ident = expr.Sel
	default:
		return false
	}
	obj := pass.TypesInfo.Uses[ident]
	if obj == nil || obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() {
		return false
	}
	switch obj := obj.(type) {
	case *types.Var:
		return true
	case *types.Const:
		return types.Implements(obj.Type(), syntax.ErrorType().Underlying().(*types.Interface))
	default:
		return false
	}
}
