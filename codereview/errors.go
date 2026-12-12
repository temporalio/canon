package codereview

import (
	"github.com/temporalio/lintx/internal/rule"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// midSentenceCapital matches a capitalized word that follows a lower-case
// word in the same sentence, as Nexus does in "failed to load Nexus data".
var midSentenceCapital = regexp.MustCompile(`\b[a-z][A-Za-z0-9]*[ \t]+([A-Z][a-z]+)\b`)

// properNouns returns the capitalized words that the package's comments and
// string literals capitalize in the middle of a sentence, where only a
// proper noun is capitalized.
func properNouns(pass *analysis.Pass) map[string]bool {
	nouns := map[string]bool{}
	add := func(text string) {
		for _, match := range midSentenceCapital.FindAllStringSubmatch(text, -1) {
			nouns[match[1]] = true
		}
	}
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, group := range file.Comments {
			add(group.Text())
		}
		ast.Inspect(file, func(node ast.Node) bool {
			if literal, ok := node.(*ast.BasicLit); ok && literal.Kind == token.STRING {
				add(literal.Value)
			}
			return true
		})
	}
	return nouns
}

// capitalizedWord reports whether word is an ordinary word with a capital
// first letter. A word with another upper-case letter or a digit after the
// first, such as GitHub, SearchPrecision or HTTP, is taken for a proper noun,
// an identifier or an initialism, which Code Review Comments allows an error
// string to start with, as staticcheck's ST1005 does.
func capitalizedWord(word string) bool {
	initial, size := utf8.DecodeRuneInString(word)
	rest := word[size:]
	return unicode.IsUpper(initial) && strings.ContainsFunc(rest, unicode.IsLower) &&
		!strings.ContainsFunc(rest, func(r rune) bool { return unicode.IsUpper(r) || unicode.IsDigit(r) })
}

// failureCheck reports whether cond tests for failure: an error compared
// with nil using !=, or a negated bool variable that is not a parameter. A
// bool parameter, as in computeUpgrade(info, inherit bool), is an option
// the caller chose, not the outcome of something the function tried, so
// the value returned when it is false is an ordinary result, not an in-band
// error.
func failureCheck(info *types.Info, params map[types.Object]bool, cond ast.Expr) bool {
	switch cond := ast.Unparen(cond).(type) {
	case *ast.BinaryExpr:
		return cond.Op == token.NEQ && comparesErrorWithNil(info, cond)
	case *ast.UnaryExpr:
		ident, ok := ast.Unparen(cond.X).(*ast.Ident)
		return ok && cond.Op == token.NOT && isBool(info.TypeOf(ident)) && !params[info.Uses[ident]]
	}
	return false
}

// parameters returns the parameters of every function signature in the
// non-generated files.
func parameters(pass *analysis.Pass) map[types.Object]bool {
	params := map[types.Object]bool{}
	inspectSource(pass, func(node ast.Node) bool {
		if signature, ok := node.(*ast.FuncType); ok {
			for _, field := range signature.Params.List {
				for _, name := range field.Names {
					params[pass.TypesInfo.Defs[name]] = true
				}
			}
		}
		return true
	})
	return params
}

func comparesErrorWithNil(info *types.Info, cond *ast.BinaryExpr) bool {
	return isNil(info, cond.Y) && isError(info.TypeOf(cond.X)) || isNil(info, cond.X) && isError(info.TypeOf(cond.Y))
}

func isNil(info *types.Info, expr ast.Expr) bool {
	return info.Types[expr].IsNil()
}

// sentinel reports whether expr is -1, "" or nil.
func sentinel(info *types.Info, expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	if isNil(info, expr) {
		return true
	}
	value := info.Types[expr].Value
	if value == nil {
		return false
	}
	switch expr.(type) {
	case *ast.BasicLit:
		return value.Kind() == constant.String && constant.StringVal(value) == ""
	case *ast.UnaryExpr:
		return value.Kind() == constant.Int && constant.Compare(value, token.EQL, constant.MakeInt64(-1))
	}
	return false
}

func checkInBandErrors(pass *analysis.Pass) {
	params := parameters(pass)
	for _, function := range functionsWithBodies(pass) {
		if function.signature.Results == nil || hasErrorOrBool(pass.TypesInfo, function.signature.Results) {
			continue
		}
		results := resultTypes(pass.TypesInfo, function.signature.Results)
		reported := unreachableReturns(pass.TypesInfo, function.body)
		inspectBody(function.body, func(node ast.Node) {
			check, ok := node.(*ast.IfStmt)
			if !ok || !failureCheck(pass.TypesInfo, params, check.Cond) {
				return
			}
			inspectBody(check.Body, func(node ast.Node) {
				ret, ok := node.(*ast.ReturnStmt)
				if !ok || reported[ret] {
					return
				}
				if passesErrorOut(pass.TypesInfo, check, ret) {
					return
				}
				for index, result := range ret.Results {
					if sentinel(pass.TypesInfo, result) && !emptyCollection(pass.TypesInfo, result, results[index]) {
						reported[ret] = true
						pass.Reportf(result.Pos(), "in-band error: return an extra error or bool instead of a sentinel value")
						break
					}
				}
			})
		})
	}
}

// passesErrorOut reports whether a return inside an `if err != nil` check
// hands the error to the caller in another of its results: a result that
// uses err, as in return report{Err: err.Error()}, nil, or a variable the
// block assigned from an expression using err before the return, as in
// result.Error = fmt.Sprint(err); return result, nil. The caller then
// learns of the failure from that result, which is the additional value
// Code Review Comments asks for, not from the sentinel.
func passesErrorOut(info *types.Info, check *ast.IfStmt, ret *ast.ReturnStmt) bool {
	errorVar, compared := comparedError(info, check.Cond)
	if !compared {
		return false
	}
	recorded := map[types.Object]bool{}
	inspectBody(check.Body, func(node ast.Node) {
		assign, ok := node.(*ast.AssignStmt)
		if !ok || assign.Pos() > ret.Pos() || !slices.ContainsFunc(assign.Rhs, func(value ast.Expr) bool { return uses(info, value, errorVar) }) {
			return
		}
		for _, target := range assign.Lhs {
			if root, rooted := rootObject(info, target); rooted {
				recorded[root] = true
			}
		}
	})
	return slices.ContainsFunc(ret.Results, func(result ast.Expr) bool {
		root, rooted := rootObject(info, result)
		return uses(info, result, errorVar) || rooted && recorded[root]
	})
}

// comparedError returns the variable that a failure check, which
// failureCheck has accepted, compares with nil. It reports false when the
// check compares another expression or is an `if !ok` check.
func comparedError(info *types.Info, cond ast.Expr) (types.Object, bool) {
	binary, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok {
		return nil, false
	}
	operand := binary.X
	if isNil(info, operand) {
		operand = binary.Y
	}
	ident, ok := ast.Unparen(operand).(*ast.Ident)
	if !ok {
		return nil, false
	}
	return info.Uses[ident], true
}

// uses reports whether expr refers to object.
func uses(info *types.Info, expr ast.Expr, object types.Object) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		found = found || ok && info.Uses[ident] == object
		return !found
	})
	return found
}

// rootObject returns the object at the root of a selector, index or
// parenthesized expression, such as result in result.Error. It reports
// false when expr is not rooted at an identifier.
func rootObject(info *types.Info, expr ast.Expr) (types.Object, bool) {
	for {
		switch node := ast.Unparen(expr).(type) {
		case *ast.Ident:
			return info.ObjectOf(node), true
		case *ast.SelectorExpr:
			expr = node.X
		case *ast.IndexExpr:
			expr = node.X
		default:
			return nil, false
		}
	}
}

// unreachableReturns returns the return statements that follow, in the same
// statement list, a call that never returns. Such a return only satisfies
// the compiler; no caller ever receives its values.
func unreachableReturns(info *types.Info, body *ast.BlockStmt) map[*ast.ReturnStmt]bool {
	unreachable := map[*ast.ReturnStmt]bool{}
	inspectBody(body, func(node ast.Node) {
		var list []ast.Stmt
		switch node := node.(type) {
		case *ast.BlockStmt:
			list = node.List
		case *ast.CaseClause:
			list = node.Body
		case *ast.CommClause:
			list = node.Body
		}
		stopped := false
		for _, statement := range list {
			if ret, ok := statement.(*ast.ReturnStmt); ok && stopped {
				unreachable[ret] = true
			}
			stopped = stopped || stops(info, statement)
		}
	})
	return unreachable
}

// stops reports whether a statement is a call that never returns, or a
// call to panic.
func stops(info *types.Info, statement ast.Stmt) bool {
	expression, ok := statement.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := expression.X.(*ast.CallExpr)
	return ok && (neverReturns(calledFunc(info, call)) || isPanicCall(info, call))
}

// resultTypes lists a signature's result types, one per result.
func resultTypes(info *types.Info, results *ast.FieldList) []types.Type {
	var list []types.Type
	for _, field := range results.List {
		resultType := info.TypeOf(field.Type)
		for range max(len(field.Names), 1) {
			list = append(list, resultType)
		}
	}
	return list
}

// emptyCollection reports whether expr is nil returned as a slice or map,
// which is an empty collection rather than a sentinel.
func emptyCollection(info *types.Info, expr ast.Expr, result types.Type) bool {
	if !isNil(info, expr) {
		return false
	}
	switch result.Underlying().(type) {
	case *types.Slice, *types.Map:
		return true
	}
	return false
}

func hasErrorOrBool(info *types.Info, results *ast.FieldList) bool {
	for _, field := range results.List {
		resultType := info.TypeOf(field.Type)
		if isError(resultType) || isBool(resultType) {
			return true
		}
	}
	return false
}

func checkIndentErrorFlow(pass *analysis.Pass) {
	tails := tailIfs(pass)
	enclosing := enclosingFuncs(pass)
	results := resultOwners(pass)
	inspectSource(pass, func(node ast.Node) bool {
		check, ok := node.(*ast.IfStmt)
		final, tail := tails[check]
		if !ok || check.Else == nil && !tail {
			return true
		}
		cond, ok := ast.Unparen(check.Cond).(*ast.BinaryExpr)
		if ok && cond.Op == token.EQL && comparesErrorWithNil(pass.TypesInfo, cond) && handledError(pass.TypesInfo, cond) &&
			!endsFlow(pass.TypesInfo, check.Body) && !reportsFailure(pass.TypesInfo, check.Body) &&
			!carriesError(pass.TypesInfo, cond, final) && !outerResult(pass.TypesInfo, cond, enclosing[check], results) &&
			!rejoiningChain(pass.TypesInfo, check) && !rejoiningElse(pass.TypesInfo, check, tail) {
			pass.Reportf(check.Pos(), "handle the error first with err != nil and keep the normal path unindented")
		}
		return true
	})
}

// enclosingFuncs maps each if statement to the signature of the innermost
// function declaration or literal it is in.
func enclosingFuncs(pass *analysis.Pass) map[*ast.IfStmt]*ast.FuncType {
	enclosing := map[*ast.IfStmt]*ast.FuncType{}
	var stack []*ast.FuncType
	var nodes []ast.Node
	inspectSource(pass, func(node ast.Node) bool {
		if node == nil {
			if _, ok := funcSignature(nodes[len(nodes)-1]); ok {
				stack = stack[:len(stack)-1]
			}
			nodes = nodes[:len(nodes)-1]
			return true
		}
		nodes = append(nodes, node)
		if signature, ok := funcSignature(node); ok {
			stack = append(stack, signature)
		}
		if check, ok := node.(*ast.IfStmt); ok {
			enclosing[check] = stack[len(stack)-1]
		}
		return true
	})
	return enclosing
}

// funcSignature returns the signature of a function declaration or literal.
func funcSignature(node ast.Node) (*ast.FuncType, bool) {
	switch node := node.(type) {
	case *ast.FuncDecl:
		return node.Type, true
	case *ast.FuncLit:
		return node.Type, true
	}
	return nil, false
}

// resultOwners maps each named result to the signature that declares it.
func resultOwners(pass *analysis.Pass) map[types.Object]*ast.FuncType {
	owners := map[types.Object]*ast.FuncType{}
	inspectSource(pass, func(node ast.Node) bool {
		if signature, ok := node.(*ast.FuncType); ok && signature.Results != nil {
			for _, field := range signature.Results.List {
				for _, name := range field.Names {
					owners[pass.TypesInfo.Defs[name]] = signature
				}
			}
		}
		return true
	})
	return owners
}

// outerResult reports whether the error a comparison with nil tests is a
// named result of a function enclosing the literal the comparison is in, as
// in a deferred hook that acts once the function has succeeded:
// defer func() { if retErr == nil { ... } }(). The hook observes the outcome
// the function has already returned; it has no error to handle, nothing to
// return early from, and no normal path of its own.
func outerResult(info *types.Info, cond *ast.BinaryExpr, enclosing *ast.FuncType, owners map[types.Object]*ast.FuncType) bool {
	operand := cond.X
	if isNil(info, cond.X) {
		operand = cond.Y
	}
	ident, ok := ast.Unparen(operand).(*ast.Ident)
	if !ok {
		return false
	}
	owner, named := owners[info.Uses[ident]]
	return named && owner != enclosing
}

// rejoiningChain reports whether an if statement heads an else-if chain
// with a branch for a non-nil error that does not end in return, break,
// continue, goto, panic or a call that never returns, counting a missing
// final else as such a branch. Such a chain sorts an outcome into three or
// more peer cases that all rejoin, as in
// if err == nil { ok() } else if timedOut(err) { timeout() } else { failed() },
// which Effective Go says is idiomatically written as a switch: the error
// branches cannot become early returns, so handling the error first would
// only nest them inside an err != nil block. Code Review Comments' advice is
// about one error branch and one normal path.
func rejoiningChain(info *types.Info, check *ast.IfStmt) bool {
	next, ok := check.Else.(*ast.IfStmt)
	if !ok {
		return false
	}
	for {
		if !endsFlow(info, next.Body) {
			return true
		}
		switch tail := next.Else.(type) {
		case *ast.IfStmt:
			next = tail
		case *ast.BlockStmt:
			return !endsFlow(info, tail)
		default:
			return true
		}
	}
}

// rejoiningElse reports whether an `if err == nil { ... } else { ... }`
// that is not the last statement of a function or loop body has an else
// block that does not end the flow, as in
// if err == nil { outcome = ok } else { outcome = failed }; emit(outcome).
// Both branches rejoin at the code after the if, so the error branch cannot
// return early: handling the error first would either skip that code or
// repeat it, and swapping the branches leaves the normal path just as
// indented. Code Review Comments' fix, an error branch that returns, does
// not apply.
func rejoiningElse(info *types.Info, check *ast.IfStmt, tail bool) bool {
	block, ok := check.Else.(*ast.BlockStmt)
	return ok && !tail && !endsFlow(info, block)
}

// handledError reports whether the error a comparison with nil tests is one
// the code is handling: a variable or the result of a call. A field or
// element, such as a table test's expected error, is data the code branches
// on, not an error to handle first.
func handledError(info *types.Info, cond *ast.BinaryExpr) bool {
	operand := cond.X
	if isNil(info, cond.X) {
		operand = cond.Y
	}
	switch ast.Unparen(operand).(type) {
	case *ast.Ident, *ast.CallExpr:
		return true
	}
	return false
}

// carriesError reports whether the final return after the if uses the
// error variable the condition compares with nil inside a result, as in
// return newResult(value, err), rather than as a result of its own. The
// error is then data that both paths put into one value, not an error to
// handle first: handling it first would repeat the whole return.
func carriesError(info *types.Info, cond *ast.BinaryExpr, final *ast.ReturnStmt) bool {
	operand, ok := ast.Unparen(cond.X).(*ast.Ident)
	if isNil(info, cond.X) {
		operand, ok = ast.Unparen(cond.Y).(*ast.Ident)
	}
	if !ok || final == nil {
		return false
	}
	errorVar := info.Uses[operand]
	return slices.ContainsFunc(final.Results, func(result ast.Expr) bool {
		ident, whole := ast.Unparen(result).(*ast.Ident)
		return !(whole && info.Uses[ident] == errorVar) && uses(info, result, errorVar)
	})
}

// tailIfs returns the if statements after which the normal path could end
// with a return or continue: the last statement of a function body (or the
// one before a final return, which is mapped to that return) and the last
// statement of a loop body. Inverting such an `if err == nil` to handle the
// error first and return or continue leaves the rest of the block unchanged.
// Elsewhere, code after the if runs either way, so the block is an optional
// step, not the normal path.
func tailIfs(pass *analysis.Pass) map[*ast.IfStmt]*ast.ReturnStmt {
	tails := map[*ast.IfStmt]*ast.ReturnStmt{}
	mark := func(block *ast.BlockStmt, function bool) {
		list := block.List
		var final *ast.ReturnStmt
		if function && len(list) > 1 {
			if ret, ok := list[len(list)-1].(*ast.ReturnStmt); ok {
				list, final = list[:len(list)-1], ret
			}
		}
		if len(list) == 0 {
			return
		}
		if check, ok := list[len(list)-1].(*ast.IfStmt); ok {
			tails[check] = final
		}
	}
	inspectSource(pass, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncDecl:
			if node.Body != nil {
				mark(node.Body, true)
			}
		case *ast.FuncLit:
			mark(node.Body, true)
		case *ast.ForStmt:
			mark(node.Body, false)
		case *ast.RangeStmt:
			mark(node.Body, false)
		}
		return true
	})
	return tails
}

// endsFlow reports whether a block ends in a terminating statement or in a
// call to a function or method that never returns.
func endsFlow(info *types.Info, block *ast.BlockStmt) bool {
	if terminating(info, block) != "" {
		return true
	}
	if len(block.List) == 0 {
		return false
	}
	statement, ok := block.List[len(block.List)-1].(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := statement.X.(*ast.CallExpr)
	return ok && neverReturns(calledFunc(info, call))
}

// The names the failure-handling checks recognize.
const (
	errorfName     = "Errorf"
	testingPackage = "testing"
	rapidPackage   = "pgregory.net/rapid"
)

// reportsFailure reports whether every statement of a non-empty block is a
// call that marks a test failed: the Error, Errorf and Fail methods of the
// testing and pgregory.net/rapid packages. Such a block is the error
// handling of a test that expects an error, not an indented normal path.
func reportsFailure(info *types.Info, block *ast.BlockStmt) bool {
	failures := []string{errorName, errorfName, "Fail"}
	for _, statement := range block.List {
		expression, ok := statement.(*ast.ExprStmt)
		if !ok {
			return false
		}
		call, ok := expression.X.(*ast.CallExpr)
		if !ok {
			return false
		}
		function := calledFunc(info, call)
		if !isFunc(function, testingPackage, failures...) && !isFunc(function, rapidPackage, failures...) {
			return false
		}
	}
	return len(block.List) > 0
}

// neverReturns reports whether calling function ends the goroutine or the
// program: testing and rapid Fatal, FailNow and Skip methods, os.Exit,
// runtime.Goexit, the log package's Fatal and Panic functions, and any
// method named Fatal, Fatalf, Fatalln or Fatalw, which by the convention of
// log, testing and the logging libraries that follow them (zap, logrus,
// glog) logs and then exits.
func neverReturns(function *types.Func) bool {
	stops := []string{fatalName, fatalfName, "FailNow", "Skip", "Skipf", "SkipNow"}
	return isFunc(function, testingPackage, stops...) ||
		isFunc(function, rapidPackage, stops...) ||
		isFunc(function, "os", "Exit") ||
		isFunc(function, "runtime", "Goexit") ||
		isFunc(function, "log", fatalName, fatalfName, "Fatalln", "Panic", "Panicf", "Panicln") ||
		fatalMethod(function)
}

// fatalMethod reports whether function is a method named Fatal, Fatalf,
// Fatalln or Fatalw.
func fatalMethod(function *types.Func) bool {
	if function == nil || function.Signature().Recv() == nil {
		return false
	}
	return slices.Contains([]string{fatalName, fatalfName, "Fatalln", "Fatalw"}, function.Name())
}

// indentErrorFlowHow explains what indent-error-flow flags.
const indentErrorFlowHow = "Flags `if err == nil { ... }`, an error variable or call result compared with nil using ==, whose block " +
	"does not end in return, break, continue, goto or panic, or in a call that never returns: the Fatal, Fatalf, " +
	"FailNow, Skip, Skipf and SkipNow methods of the testing and pgregory.net/rapid packages, os.Exit, " +
	"runtime.Goexit, the log package's Fatal and Panic functions and methods, and any method named Fatal, " +
	"Fatalf, Fatalln or Fatalw, resolved through type information. Only an if that has an else, or that ends a " +
	"function body (possibly before a final return) or a loop body, is flagged: there the error can be handled " +
	"first with a return or continue; elsewhere the code after the if runs either way, so the block is an " +
	"optional step, not the normal path. Nor is an if before a final return that uses the error variable inside " +
	"a result, as in return newResult(value, err): the error is data both paths put into one value, and " +
	"handling it first would repeat the whole return. Nor is a function literal's comparison of a named result of a " +
	"function enclosing it, as in a deferred hook `defer func() { if retErr == nil { ... } }()`: the hook observes " +
	"an outcome already returned and has no error to handle. Nor is the head of an else-if chain in which a branch " +
	"for a non-nil error (or a missing final else) does not end the flow, as in `if err == nil { a() } else if " +
	"timedOut(err) { b() } else { c() }`: that is a multi-way classification whose branches rejoin, idiomatically " +
	"a switch, and its error branches cannot become early returns. A chain whose error branches all end the flow " +
	"is flagged. Nor, for the same reason, is an if with an else block that does not end the flow when code follows " +
	"the if in its block, as in `if err == nil { outcome = ok } else { outcome = failed }; emit(outcome)`: both " +
	"branches rejoin, so the error branch cannot return early. A field or element compared with nil, such as a table test's expected " +
	"error, is not an error being handled and is not flagged. A block made only of calls to the testing and " +
	"rapid Error, Errorf and Fail methods is not flagged: in a test that expects an error, it is the error " +
	"handling, not an indented normal path."

// inBandErrorHow explains what in-band-error flags.
const inBandErrorHow = "In functions with no error or bool result, flags returning -1, \"\" or nil from inside an `if x != nil` " +
	"check of an error or an `if !ok` check of a bool variable. A bool parameter is an option the caller chose, " +
	"not the outcome of something the function tried, so `if !enabled { return nil }` is not flagged. Nil returned as a slice or map is an empty collection, " +
	"not a sentinel, and is not flagged. Nor is a return that follows a call that never returns (see " +
	"indent-error-flow, plus panic): it is unreachable, so no caller sees its value. Nor is a return inside " +
	"`if err != nil` that hands err to the caller in another result, one that uses err or a variable the block " +
	"assigned from err before the return, as in `result.Error = err.Error(); return result, nil`: that result " +
	"is the additional value the guidance asks for."

// errorRules describes the rules about errors and error flow.
func errorRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: idInBandError, Source: sourceReview, Class: rule.Design, Family: "errors", Summary: "no in-band errors: return an extra error or bool instead of -1, \"\" or nil"},
			how:  inBandErrorHow,
			run:  checkInBandErrors,
		},
		{
			info: rule.Info{ID: idIndentErrorFlow, Source: sourceReview, Class: rule.Style, Family: "idioms", Summary: "handle the error first and return; the normal path continues unindented"},
			how:  indentErrorFlowHow,
			run:  checkIndentErrorFlow,
		},
	}
}
