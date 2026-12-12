package codereview

import (
	"github.com/temporalio/lintx/internal/rule"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// failureCalls calls visit for every testing Error, Errorf, Fatal and Fatalf
// call in the non-generated test files.
func failureCalls(pass *analysis.Pass, visit func(call *ast.CallExpr)) {
	for _, file := range syntax.Handwritten(pass.Files) {
		if !syntax.IsTest(pass.Fset, file) {
			continue
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if ok && isFunc(calledFunc(pass.TypesInfo, call), "testing", errorName, "Errorf", fatalName, fatalfName) {
				visit(call)
			}
			return true
		})
	}
}

func constantString(pass *analysis.Pass, expr ast.Expr) (string, bool) {
	value := pass.TypesInfo.Types[expr].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(value), true
}

// valuelessCases returns the statements of select cases that receive no
// value: a receive whose value is discarded, such as a timeout, a send, or
// the default case. A failure there reports that something did or did not
// happen in time; there is no got or want to show.
func valuelessCases(pass *analysis.Pass) map[ast.Stmt]bool {
	statements := map[ast.Stmt]bool{}
	inspectSource(pass, func(node ast.Node) bool {
		clause, ok := node.(*ast.CommClause)
		if !ok {
			return true
		}
		if _, receives := clause.Comm.(*ast.AssignStmt); !receives {
			for _, statement := range clause.Body {
				statements[statement] = true
			}
		}
		return true
	})
	return statements
}

// statementCalls returns the calls that are whole statements among
// statements.
func statementCalls(statements map[ast.Stmt]bool) map[*ast.CallExpr]bool {
	calls := map[*ast.CallExpr]bool{}
	for statement := range statements {
		if expression, ok := statement.(*ast.ExprStmt); ok {
			if call, ok := expression.X.(*ast.CallExpr); ok {
				calls[call] = true
			}
		}
	}
	return calls
}

// predicateBodies returns the statements of if blocks whose condition is a
// predicate with no value to show: see valuelessCondition.
func predicateBodies(pass *analysis.Pass) map[ast.Stmt]bool {
	statements := map[ast.Stmt]bool{}
	inspectSource(pass, func(node ast.Node) bool {
		check, ok := node.(*ast.IfStmt)
		if ok && valuelessCondition(pass, check.Cond) {
			for _, statement := range check.Body.List {
				statements[statement] = true
			}
		}
		return true
	})
	return statements
}

// valuelessCondition reports whether a condition holds no value a failure
// message could show beyond its own truth: it joins with !, && and || calls
// returning bool whose arguments are all constants or functions, such as
// hb.HasBufferEvents(), HasEvent(98) or HasAny(isStarted), comparisons of
// those with true or false, comparisons of any operand with nil, and a
// variable or field tested for equality with a constant, as in
// dir == "", and a length compared so that it holds only for zero, as in
// len(batch) < 1. The constant message then states the got and want that the
// condition implies: a function has no value a message could print, and a
// variable equal to a constant has the constant's value. Any other
// variable argument is an input the message should show, and a comparison
// of two values is a got and a want.
func valuelessCondition(pass *analysis.Pass, cond ast.Expr) bool {
	switch cond := ast.Unparen(cond).(type) {
	case *ast.UnaryExpr:
		return cond.Op == token.NOT && valuelessCondition(pass, cond.X)
	case *ast.BinaryExpr:
		return valuelessComparison(pass, cond)
	case *ast.CallExpr:
		return isBool(pass.TypesInfo.TypeOf(cond)) && !slices.ContainsFunc(cond.Args, func(arg ast.Expr) bool {
			_, function := pass.TypesInfo.TypeOf(arg).Underlying().(*types.Signature)
			return pass.TypesInfo.Types[arg].Value == nil && !function
		})
	}
	return false
}

// valuelessComparison reports whether a binary condition holds no value to
// show: see valuelessCondition.
func valuelessComparison(pass *analysis.Pass, cond *ast.BinaryExpr) bool {
	switch cond.Op {
	case token.LAND, token.LOR:
		return valuelessCondition(pass, cond.X) && valuelessCondition(pass, cond.Y)
	case token.EQL, token.NEQ:
		return cond.Op == token.EQL && emptinessCheck(pass, cond) ||
			isNil(pass.TypesInfo, cond.X) || isNil(pass.TypesInfo, cond.Y) ||
			isBoolConstant(pass, cond.Y) && valuelessCondition(pass, cond.X) ||
			isBoolConstant(pass, cond.X) && valuelessCondition(pass, cond.Y) ||
			cond.Op == token.EQL && (impliedEqual(pass, cond.X, cond.Y) || impliedEqual(pass, cond.Y, cond.X))
	default:
		// The ordering comparisons <, <=, > and >=, the rest of a
		// condition's binary operators.
		return emptinessCheck(pass, cond)
	}
}

// emptinessCheck reports whether a comparison holds exactly when a length is
// zero: len(x) == 0, len(x) < 1 or len(x) <= 0, either way round. The
// value it implies, an empty x, is all there is to show.
func emptinessCheck(pass *analysis.Pass, cond *ast.BinaryExpr) bool {
	length, other, op := cond.X, cond.Y, cond.Op
	if isLenCall(pass, other) {
		mirrored := map[token.Token]token.Token{token.LSS: token.GTR, token.GTR: token.LSS, token.LEQ: token.GEQ, token.GEQ: token.LEQ, token.EQL: token.EQL}
		length, other, op = other, length, mirrored[op]
	}
	bound, exact := constant.Int64Val(constant.ToInt(pass.TypesInfo.Types[other].Value))
	if !isLenCall(pass, length) || !exact {
		return false
	}
	return (op == token.EQL || op == token.LEQ) && bound == 0 || op == token.LSS && bound == 1
}

// isLenCall reports whether expr calls the built-in len.
func isLenCall(pass *analysis.Pass, expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	ident, _ := ast.Unparen(call.Fun).(*ast.Ident)
	builtin, _ := pass.TypesInfo.Uses[ident].(*types.Builtin)
	return builtin != nil && builtin.Name() == "len"
}

// impliedEqual reports whether value is a variable or a field of one, and
// other a constant other than true or false, so that value == other leaves
// no value to show. A bool variable compared with true or false is judged
// as the variable alone would be, as in if !ok: the outcome of a check
// whose inputs the message should show.
func impliedEqual(pass *analysis.Pass, value, other ast.Expr) bool {
	if pass.TypesInfo.Types[other].Value == nil || isBoolConstant(pass, other) {
		return false
	}
	for {
		switch expr := ast.Unparen(value).(type) {
		case *ast.Ident:
			_, variable := pass.TypesInfo.Uses[expr].(*types.Var)
			return variable
		case *ast.SelectorExpr:
			value = expr.X
		default:
			return false
		}
	}
}

// isBoolConstant reports whether expr is a constant true or false.
func isBoolConstant(pass *analysis.Pass, expr ast.Expr) bool {
	value := pass.TypesInfo.Types[expr].Value
	return value != nil && value.Kind() == constant.Bool
}

func checkFailureMessages(pass *analysis.Pass) {
	valueless := statementCalls(valuelessCases(pass))
	maps.Copy(valueless, statementCalls(predicateBodies(pass)))
	failureCalls(pass, func(call *ast.CallExpr) {
		if valueless[call] {
			return
		}
		if len(call.Args) == 0 {
			pass.Reportf(call.Pos(), "failure message is empty; say what was wrong and show got and want")
			return
		}
		message, ok := constantString(pass, call.Args[0])
		if len(call.Args) == 1 && ok && !strings.Contains(message, "%") && !statesGotAndWant(message) {
			pass.Reportf(call.Pos(), "failure message %q shows no values; say what was wrong and show got and want", message)
		}
	})
}

// statesGotAndWant reports whether a constant message already shows the
// value it got and the value it wanted, as in "F(x) = false, want true".
func statesGotAndWant(message string) bool {
	_, after, found := strings.Cut(message, " = ")
	return found && strings.Contains(after, wantWord)
}

// legendWords is the number of words in a diff legend such as "-want +got".
const legendWords = 2

// isDiffLegend reports whether the text inside parentheses is a diff
// legend such as "-want +got": two words, each a sign followed by got or
// want.
func isDiffLegend(inside string) bool {
	words := strings.Fields(strings.ReplaceAll(inside, ",", space))
	if len(words) != legendWords {
		return false
	}
	for _, word := range words {
		sign, name := word[:1], word[1:]
		if (sign != "+" && sign != "-") || (name != "got" && name != wantWord) {
			return false
		}
	}
	return true
}

// withoutDiffLegends removes parenthesized diff legends, which describe the
// direction of a diff rather than the order of got and want.
func withoutDiffLegends(text string) string {
	var kept strings.Builder
	rest := text
	for {
		before, after, found := strings.Cut(rest, "(")
		kept.WriteString(before)
		if !found {
			return kept.String()
		}
		inside, tail, closed := strings.Cut(after, ")")
		if closed && isDiffLegend(inside) {
			rest = tail
			continue
		}
		kept.WriteString("(")
		rest = after
	}
}

func checkGotBeforeWant(pass *analysis.Pass) {
	failureCalls(pass, func(call *ast.CallExpr) {
		for _, arg := range call.Args {
			message, _ := constantString(pass, arg)
			lower := withoutDiffLegends(strings.ToLower(message))
			got, want := strings.Index(lower, "got"), strings.Index(lower, wantWord)
			if got >= 0 && want >= 0 && want < got {
				pass.Reportf(arg.Pos(), "report got before want")
			}
		}
	})
}

// failureMessageRules describes the rules about test failure messages.
func failureMessageRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: idFailureMessage, Source: sourceReview, Class: rule.Style, Family: "testing", Summary: "test failures say what was wrong"},
			how: "In _test.go files, flags testing Error, Errorf, Fatal and Fatalf calls with no arguments, or with a " +
				"single constant message that has no format verb, since such a message cannot show the values involved. " +
				"A constant message that already states the values, with \" = \" followed later by \"want\" as in " +
				"\"F(x) = false, want true\", is accepted. A call that is a statement of a select case receiving no value " +
				"(a receive whose value is discarded, such as a timeout, a send, or the default case) is not checked: it reports " +
				"that something did or did not happen in time, and there is no got or want to show. Nor is a call that is a " +
				"statement of an if block whose condition holds no value to show: calls returning bool whose arguments are " +
				"all constants or functions, such as hb.HasBufferEvents(), HasEvent(98) or HasAny(isStarted), those compared " +
				"with true or false, any operand compared with nil, and a variable or field compared using == with a constant " +
				"other than true or false (a bool variable compared with those is judged as the variable alone, an outcome whose inputs to show), " +
				"as in dir == \"\", and a len call compared with a constant so that the condition holds exactly when the length is 0 " +
				"(len(x) == 0, len(x) < 1, len(x) <= 0, either way round), whose empty value is all there is to show, " +
				"joined by !, && and ||. The message then states the got and want the condition implies: " +
				"a function has no value to print, and a variable equal to a constant has its value. Any other variable argument " +
				"is an input to show, a variable compared with != leaves its value unknown, and two values compared are a got and a want.",
			run: checkFailureMessages,
		},
		{
			info: rule.Info{ID: idGotBeforeWant, Source: sourceReview, Class: rule.Style, Family: "testing", Summary: "in a failure message, got comes before want"},
			how: "In _test.go files, flags constant strings passed to testing Error, Errorf, Fatal and Fatalf in which " +
				"\"want\" appears before \"got\". Parenthesized diff legends such as \"(-want +got)\", two words that are " +
				"each a sign followed by got or want, describe a diff's direction and are ignored.",
			run: checkGotBeforeWant,
		},
	}
}
