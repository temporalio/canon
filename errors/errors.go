package errors

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// errorHandlingRules are the rules about what code does with an error it
// receives.
// handleOnceDetail explains what idHandleOnce flags.
const handleOnceDetail = "Flags a log call in a block when an error variable passed to it is also returned by a later return " +
	"statement of the same block, unless a statement in between assigns the variable a new error: a value that " +
	"does not refer to the variable, or one result of a call assigned with others, as in _, err = " +
	"client.Respond(...). " +
	"An assignment that wraps the variable, such as err = fmt.Errorf(\"...: %w\", err), keeps the logged error and is still flagged."

// wrapErrorsDetail explains what idWrapErrors flags.
func wrapErrorsDetail() string {
	return "Flags, in non-test files, returning an error variable unchanged from the body of an \"if err != nil\" " +
		"when err was assigned, in the if's init or the statement just before it, from a call to a function declared " +
		"outside the analyzed module: the standard library or another module. " +
		"A call of an interface method counts where the method is declared, so a method io.Reader declares is outside even through a local interface that embeds it. " +
		"Without a known module (GOPATH mode), every package but the analyzed one is outside. Calls in the same module " +
		"are not flagged: wrapping is for errors crossing in from code the module does not own. " +
		"Calls whose signature, as types.Func.String prints it, contains one of the ignoreSigs substrings are not " +
		"flagged either; the defaults are wrapcheck's, the functions that construct or wrap errors (" + strings.Join(defaultIgnoreSigs(), " ") + "). " +
		"Setting ignoreSigs replaces the defaults; extraIgnoreSigs adds to them. " +
		"A return after a statement of the body that does not return (a call of panic, os.Exit or runtime.Goexit, or a log call at the fatal or panic level) never runs and is not flagged."
}

// noErrorTextDetail explains what idNoErrorText flags.
const noErrorTextDetail = "Flags, in non-test files, the result of an Error() call on an error used in == or != comparisons, as a " +
	"switch tag, or as an argument to a strings function that searches or compares, or to a regexp Match or Find " +
	"method."

// errorVars returns the error variables referenced anywhere under node.
func errorVars(pass *analysis.Pass, node ast.Node) []types.Object {
	var found []types.Object
	ast.Inspect(node, func(child ast.Node) bool {
		if ident, ok := child.(*ast.Ident); ok {
			if variable, ok := pass.TypesInfo.Uses[ident].(*types.Var); ok && syntax.ImplementsBuiltinError(variable.Type()) {
				found = append(found, variable)
			}
		}
		return true
	})
	return found
}

func checkHandleOnce(pass *analysis.Pass) {
	files := syntax.Handwritten(pass.Files)
	reported := map[token.Pos]bool{}
	syntax.Inspect(files, func(node ast.Node) {
		block, ok := node.(*ast.BlockStmt)
		if !ok {
			return
		}
		for index, statement := range block.List {
			expression, ok := statement.(*ast.ExprStmt)
			if !ok {
				continue
			}
			call, ok := expression.X.(*ast.CallExpr)
			if !ok || syntax.LogLevel(syntax.CalleeFunc(pass, call)) == none {
				continue
			}
			if logged := loggedAndReturned(pass, block.List[index+1:], errorVars(pass, call)); logged != nil {
				reported[call.Pos()] = true
				pass.Reportf(call.Pos(), "error %s is logged and returned; handle it once", logged.Name())
			}
		}
	})
	for _, file := range files {
		reportBranchLogs(pass, file, reported)
	}
}

// loggedAndReturned returns the first of the logged error variables that a
// return statement among the statements after the log call returns while
// it still holds the logged error, or nil.
func loggedAndReturned(pass *analysis.Pass, after []ast.Stmt, logged []types.Object) types.Object {
	for index, statement := range after {
		result, ok := statement.(*ast.ReturnStmt)
		if !ok {
			continue
		}
		returned := errorVars(pass, result)
		for _, obj := range logged {
			if slices.Contains(returned, obj) && !replaced(pass, after[:index], obj) {
				return obj
			}
		}
	}
	return nil
}

// replaced reports whether the statements assign obj a new error: an
// assignment whose value for obj does not refer to obj, such as the error
// of another call, rather than one that wraps it. A call whose several
// results are assigned at once produces its own error.
func replaced(pass *analysis.Pass, statements []ast.Stmt, obj types.Object) bool {
	found := false
	for _, statement := range statements {
		ast.Inspect(statement, func(node ast.Node) bool {
			assign, ok := node.(*ast.AssignStmt)
			if !ok {
				return !found
			}
			for index, lhs := range assign.Lhs {
				ident, isIdent := lhs.(*ast.Ident)
				if !isIdent || pass.TypesInfo.ObjectOf(ident) != obj {
					continue
				}
				found = found || len(assign.Rhs) != len(assign.Lhs) || !syntax.ReferencedIn(pass, assign.Rhs[index], obj)
			}
			return !found
		})
	}
	return found
}

// errNotNil returns the error variable an "x != nil" condition tests, and
// whether the condition is such a test.
func errNotNil(pass *analysis.Pass, expr ast.Expr) (types.Object, bool) {
	binary, ok := expr.(*ast.BinaryExpr)
	if !ok || binary.Op != token.NEQ || !pass.TypesInfo.Types[binary.Y].IsNil() {
		return nil, false
	}
	ident, ok := binary.X.(*ast.Ident)
	if !ok {
		return nil, false
	}
	obj := pass.TypesInfo.Uses[ident]
	return obj, obj != nil
}

// ignoredSig reports whether a function's signature contains one of the
// ignored substrings.
func ignoredSig(fn *types.Func, ignored []string) bool {
	signature := fn.String()
	return slices.ContainsFunc(ignored, func(sig string) bool { return strings.Contains(signature, sig) })
}

// foreignSource returns the function declared outside the module whose
// result an assignment stores in obj, and whether there is one.
func foreignSource(pass *analysis.Pass, statement ast.Stmt, obj types.Object, ignored []string) (*types.Func, bool) {
	assign, ok := statement.(*ast.AssignStmt)
	if !ok || len(assign.Rhs) != 1 {
		return nil, false
	}
	call, ok := assign.Rhs[0].(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	assigned := slices.ContainsFunc(assign.Lhs, func(lhs ast.Expr) bool {
		ident, ok := lhs.(*ast.Ident)
		return ok && pass.TypesInfo.ObjectOf(ident) == obj
	})
	fn := syntax.CalleeFunc(pass, call)
	if !assigned || fn == nil || fn.Pkg() == nil || syntax.InModule(pass, fn.Pkg().Path()) || ignoredSig(fn, ignored) {
		return nil, false
	}
	return fn, true
}

func checkWrapErrors(pass *analysis.Pass, ignored []string) {
	syntax.Inspect(syntax.Production(pass.Fset, pass.Files), func(node ast.Node) {
		block, ok := node.(*ast.BlockStmt)
		if !ok {
			return
		}
		for index, statement := range block.List {
			check, ok := statement.(*ast.IfStmt)
			if !ok {
				continue
			}
			variable, isCheck := errNotNil(pass, check.Cond)
			source := check.Init
			if source == nil && index > 0 {
				source = block.List[index-1]
			}
			if !isCheck || source == nil {
				continue
			}
			if fn, ok := foreignSource(pass, source, variable, ignored); ok {
				reportBareReturns(pass, check.Body, variable, fn)
			}
		}
	})
}

func reportBareReturns(pass *analysis.Pass, body *ast.BlockStmt, obj types.Object, fn *types.Func) {
	for _, statement := range body.List {
		if neverReturns(pass, statement) {
			// The statements after it never run, so no error is returned.
			return
		}
		result, ok := statement.(*ast.ReturnStmt)
		if !ok {
			continue
		}
		for _, value := range result.Results {
			if ident, ok := value.(*ast.Ident); ok && pass.TypesInfo.Uses[ident] == obj {
				pass.Reportf(value.Pos(), "error from %s.%s returned without context; wrap it", fn.Pkg().Name(), fn.Name())
			}
		}
	}
}

// endingLevels are the log levels whose calls do not return: they exit or
// panic.
func endingLevels() []string {
	return []string{"fatal", panicName}
}

// neverReturns reports whether a statement is a call that does not return:
// panic, os.Exit, runtime.Goexit, or a log call at the fatal or panic
// level.
func neverReturns(pass *analysis.Pass, statement ast.Stmt) bool {
	expression, ok := statement.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := expression.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	return syntax.CallsPanic(pass, call) || isFunction(pass, call, "os", "Exit") || isFunction(pass, call, "runtime", "Goexit") ||
		slices.Contains(endingLevels(), syntax.LogLevel(syntax.CalleeFunc(pass, call)))
}

// textSearches are the strings functions that search or compare text.
func textSearches() []string {
	return []string{"Contains", "ContainsAny", "HasPrefix", "HasSuffix", "Index", "EqualFold", "Compare", "Count", "Cut", "CutPrefix", "CutSuffix"}
}

// inspectsText reports whether a call searches or compares its arguments'
// text.
func inspectsText(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn := syntax.CalleeFunc(pass, call)
	if fn == nil {
		return false
	}
	if recv := fn.Signature().Recv(); recv != nil {
		return types.TypeString(recv.Type(), nil) == "*regexp.Regexp" && (strings.HasPrefix(fn.Name(), "Match") || strings.HasPrefix(fn.Name(), "Find"))
	}
	return fn.Pkg().Path() == "strings" && slices.Contains(textSearches(), fn.Name())
}

// isErrorText reports whether node is a call of Error() on an error.
func isErrorText(pass *analysis.Pass, node ast.Node) bool {
	call, ok := node.(*ast.CallExpr)
	if !ok || len(call.Args) > 0 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == errorMethod && syntax.ImplementsBuiltinError(pass.TypesInfo.TypeOf(sel.X))
}

func checkErrorText(pass *analysis.Pass) {
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		syntax.Walk(file, func(node ast.Node, parents []ast.Node) {
			if !isErrorText(pass, node) {
				return
			}
			inspected := false
			switch parent := parents[len(parents)-1].(type) {
			case *ast.BinaryExpr:
				inspected = parent.Op == token.EQL || parent.Op == token.NEQ
			case *ast.SwitchStmt:
				inspected = parent.Tag == node
			case *ast.CallExpr:
				inspected = inspectsText(pass, parent)
			}
			if inspected {
				pass.Reportf(node.Pos(), "error text inspected; use errors.Is, errors.As or the error's behaviour")
			}
		})
	}
}

// packageVars calls visit for each name a package-level var declaration in
// the files declares, with its initializer or nil.
func packageVars(files []*ast.File, visit func(name *ast.Ident, value ast.Expr)) {
	for _, file := range files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				switch valueSpec := spec.(type) {
				case *ast.ValueSpec:
					visitSpec(valueSpec, visit)
				}
			}
		}
	}
}

// visitSpec calls visit for each name a var spec declares, with its
// initializer or nil.
func visitSpec(spec *ast.ValueSpec, visit func(name *ast.Ident, value ast.Expr)) {
	for index, name := range spec.Names {
		var value ast.Expr
		if index < len(spec.Values) {
			value = spec.Values[index]
		}
		visit(name, value)
	}
}

func checkExportedSentinels(pass *analysis.Pass) {
	packageVars(syntax.Production(pass.Fset, pass.Files), func(name *ast.Ident, _ ast.Expr) {
		if name.IsExported() && syntax.ImplementsBuiltinError(pass.TypesInfo.Defs[name].Type()) {
			pass.Reportf(name.Pos(), "exported sentinel error %s is API; expose behaviour instead", name.Name)
		}
	})
}

// concrete reports whether an asserted type is a concrete type.
func concrete(pass *analysis.Pass, expr ast.Expr) bool {
	typ := pass.TypesInfo.TypeOf(expr)
	return typ != nil && !types.IsInterface(typ) && !pass.TypesInfo.Types[expr].IsNil()
}

// errorMethods are the methods every error, or every wrapping error, has:
// calling them asks nothing of the error's behaviour.
func errorMethods() []string {
	return []string{errorMethod, "Unwrap"}
}

// behaviourUses records the variables and fields, and the expressions, on
// which the package calls a method other than Error and Unwrap.
type behaviourUses struct {
	vars  map[types.Object]bool
	exprs map[ast.Expr]bool
}

func methodCalls(pass *analysis.Pass) behaviourUses {
	uses := behaviourUses{vars: map[types.Object]bool{}, exprs: map[ast.Expr]bool{}}
	for selector, selection := range pass.TypesInfo.Selections {
		if selection.Kind() != types.MethodVal || slices.Contains(errorMethods(), selection.Obj().Name()) {
			continue
		}
		receiver := ast.Unparen(selector.X)
		if obj := syntax.ExprObject(pass, receiver); obj != nil {
			uses.vars[obj] = true
		}
		uses.exprs[receiver] = true
	}
	return uses
}

// assertable reports whether code could assert for the behaviour of a
// concrete error type instead of the type: the analyzed module declares
// the type, so it can give it behaviour; or the code calls a method of the
// type, other than Error and Unwrap, on the asserted value, so an interface
// of that method asserts the behaviour it uses. A type of another module
// that the code only tells apart from other errors, or reads fields of,
// offers no behaviour to assert.
func assertable(pass *analysis.Pass, typ types.Type, behaviourUsed bool) bool {
	named, ok := syntax.Deref(typ).(*types.Named)
	return !ok || syntax.DeclaredInModule(pass, named.Obj()) || behaviourUsed
}

// boundUsed reports whether the code calls a method other than Error and
// Unwrap on the variable an assignment or declaration binds the value of
// expr to, when expr is its only value.
func boundUsed(pass *analysis.Pass, uses behaviourUses, expr ast.Expr, parent ast.Node) bool {
	var lhs ast.Expr
	switch parent := parent.(type) {
	case *ast.AssignStmt:
		if len(parent.Rhs) == 1 && parent.Rhs[0] == expr {
			lhs = parent.Lhs[0]
		}
	case *ast.ValueSpec:
		if len(parent.Values) == 1 && parent.Values[0] == expr {
			lhs = parent.Names[0]
		}
	}
	ident, ok := lhs.(*ast.Ident)
	return ok && uses.vars[pass.TypesInfo.ObjectOf(ident)]
}

// targetUsed reports whether the code calls a method other than Error and
// Unwrap on the variable errors.As stores into: x in &x.
func targetUsed(pass *analysis.Pass, uses behaviourUses, arg ast.Expr) bool {
	unary, ok := ast.Unparen(arg).(*ast.UnaryExpr)
	return ok && unary.Op == token.AND && uses.vars[syntax.ExprObject(pass, unary.X)]
}

func checkAssertBehaviour(pass *analysis.Pass) {
	uses := methodCalls(pass)
	report := func(node ast.Node) {
		pass.Reportf(node.Pos(), "error asserted to a concrete type; assert for behaviour with an interface")
	}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		syntax.Walk(file, func(node ast.Node, parents []ast.Node) {
			switch node := node.(type) {
			case *ast.TypeAssertExpr:
				if node.Type != nil && syntax.ImplementsBuiltinError(pass.TypesInfo.TypeOf(node.X)) && concrete(pass, node.Type) &&
					assertable(pass, pass.TypesInfo.TypeOf(node.Type), uses.exprs[node] || boundUsed(pass, uses, node, parents[len(parents)-1])) {
					report(node)
				}
			case *ast.TypeSwitchStmt:
				reportSwitchCases(pass, uses, node, report)
			case *ast.CallExpr:
				if len(node.Args) < 2 || !isFunction(pass, node, pathErrors, "As") {
					return
				}
				if pointer, ok := pass.TypesInfo.TypeOf(node.Args[1]).(*types.Pointer); ok && !types.IsInterface(pointer.Elem()) &&
					assertable(pass, pointer.Elem(), targetUsed(pass, uses, node.Args[1])) {
					report(node)
				}
			}
		})
	}
}

// switchedOperand returns the expression a type switch inspects: x in
// "switch x.(type)" or "switch v := x.(type)".
func switchedOperand(statement *ast.TypeSwitchStmt) ast.Expr {
	var guard ast.Expr
	switch assign := statement.Assign.(type) {
	case *ast.AssignStmt:
		guard = assign.Rhs[0]
	case *ast.ExprStmt:
		guard = assign.X
	}
	var operand ast.Expr
	switch assertion := guard.(type) {
	case *ast.TypeAssertExpr:
		operand = assertion.X
	}
	return operand
}

func reportSwitchCases(pass *analysis.Pass, uses behaviourUses, statement *ast.TypeSwitchStmt, report func(ast.Node)) {
	if !syntax.ImplementsBuiltinError(pass.TypesInfo.TypeOf(switchedOperand(statement))) {
		return
	}
	for _, clause := range statement.Body.List {
		switch clause := clause.(type) {
		case *ast.CaseClause:
			for _, expr := range clause.List {
				if concrete(pass, expr) && assertable(pass, pass.TypesInfo.TypeOf(expr), uses.vars[pass.TypesInfo.Implicits[clause]]) {
					report(expr)
				}
			}
		}
	}
}

// errorMethod is the name of the error interface's method, and of the
// logging functions at the error level.
const errorMethod = "Error"

// failureCheck reports whether cond tests for failure: an error compared
// with nil using !=, or a negated bool variable that is not a parameter. A
// bool parameter, as in computeUpgrade(info, inherit bool), is an option
// the caller chose, not the outcome of something the function tried, so
// the value returned when it is false is an ordinary result, not an in-band
// error.
func failureCheck(info *types.Info, params map[types.Object]bool, cond ast.Expr) bool {
	switch cond := ast.Unparen(cond).(type) {
	case *ast.BinaryExpr:
		return cond.Op == token.NEQ && syntax.ComparesErrorWithNil(info, cond)
	case *ast.UnaryExpr:
		ident, ok := ast.Unparen(cond.X).(*ast.Ident)
		return ok && cond.Op == token.NOT && syntax.IsBool(info.TypeOf(ident)) && !params[info.Uses[ident]]
	}
	return false
}

// parameters returns the parameters of every function signature in the
// non-generated files.
func parameters(pass *analysis.Pass) map[types.Object]bool {
	params := map[types.Object]bool{}
	syntax.InspectSource(pass, func(node ast.Node) bool {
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

// sentinel reports whether expr is -1, "" or nil.
func sentinel(info *types.Info, expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	if syntax.IsNilExpr(info, expr) {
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
	for _, function := range syntax.FunctionsWithBodies(pass) {
		if function.Signature.Results == nil || hasErrorOrBool(pass.TypesInfo, function.Signature.Results) {
			continue
		}
		results := resultTypes(pass.TypesInfo, function.Signature.Results)
		reported := unreachableReturns(pass.TypesInfo, function.Body)
		syntax.InspectBody(function.Body, func(node ast.Node) {
			check, ok := node.(*ast.IfStmt)
			if !ok || !failureCheck(pass.TypesInfo, params, check.Cond) {
				return
			}
			syntax.InspectBody(check.Body, func(node ast.Node) {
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
	syntax.InspectBody(check.Body, func(node ast.Node) {
		assign, ok := node.(*ast.AssignStmt)
		if !ok || assign.Pos() > ret.Pos() || !slices.ContainsFunc(assign.Rhs, func(value ast.Expr) bool { return syntax.Uses(info, value, errorVar) }) {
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
		return syntax.Uses(info, result, errorVar) || rooted && recorded[root]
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
	if syntax.IsNilExpr(info, operand) {
		operand = binary.Y
	}
	ident, ok := ast.Unparen(operand).(*ast.Ident)
	if !ok {
		return nil, false
	}
	return info.Uses[ident], true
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
	syntax.InspectBody(body, func(node ast.Node) {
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
	return ok && (syntax.NeverReturns(syntax.CalledFunc(info, call)) || syntax.IsPanicCall(info, call))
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
	if !syntax.IsNilExpr(info, expr) {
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
		if syntax.IsBuiltinError(resultType) || syntax.IsBool(resultType) {
			return true
		}
	}
	return false
}

const testingPackage = "testing"

const rapidPackage = "pgregory.net/rapid"

// inBandErrorHow explains what in-band-error flags.
const inBandErrorHow = "In functions with no error or bool result, flags returning -1, \"\" or nil from inside an `if x != nil` " +
	"check of an error or an `if !ok` check of a bool variable. A bool parameter is an option the caller chose, " +
	"not the outcome of something the function tried, so `if !enabled { return nil }` is not flagged. Nil returned as a slice or map is an empty collection, " +
	"not a sentinel, and is not flagged. Nor is a return that follows a call that never returns (see " +
	"indent-error-flow, plus panic): it is unreachable, so no caller sees its value. Nor is a return inside " +
	"`if err != nil` that hands err to the caller in another result, one that uses err or a variable the block " +
	"assigned from err before the return, as in `result.Error = err.Error(); return result, nil`: that result " +
	"is the additional value the guidance asks for."

// blank is the blank identifier.
const blank = "_"

// checkedError returns the error variable an if err != nil condition
// checks, or nil.
func checkedError(pass *analysis.Pass, cond ast.Expr) types.Object {
	binary, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok || binary.Op != token.NEQ {
		return nil
	}
	if obj := errorComparedWithNil(pass, binary.X, binary.Y); obj != nil {
		return obj
	}
	return errorComparedWithNil(pass, binary.Y, binary.X)
}

// errorComparedWithNil returns the error variable operand refers to when
// other is nil, or nil.
func errorComparedWithNil(pass *analysis.Pass, operand, other ast.Expr) types.Object {
	obj, ok := syntax.ObjectOf(pass, operand)
	if !ok || !isError(obj.Type()) || !syntax.IsNil(pass, other) {
		return nil
	}
	return obj
}

// isSimpleStatement reports whether stmt does not branch, so that the
// statements after it run whenever it does.
func isSimpleStatement(stmt ast.Stmt) bool {
	switch stmt.(type) {
	case *ast.ExprStmt, *ast.AssignStmt, *ast.DeclStmt, *ast.IncDecStmt, *ast.SendStmt, *ast.DeferStmt, *ast.GoStmt:
		return true
	}
	return false
}

// lastIsBlank reports whether the last of exprs is the blank identifier.
func lastIsBlank(exprs []ast.Expr) bool {
	ident, ok := exprs[len(exprs)-1].(*ast.Ident)
	return ok && ident.Name == blank
}

// discardsError reports whether the error a call returns as its last result
// is dropped by the statement around it.
func discardsError(parent ast.Node, results int) bool {
	switch parent := parent.(type) {
	case *ast.ExprStmt:
		return true
	case *ast.AssignStmt:
		return len(parent.Lhs) == results && lastIsBlank(parent.Lhs)
	case *ast.ValueSpec:
		names := make([]ast.Expr, 0, len(parent.Names))
		for _, name := range parent.Names {
			names = append(names, name)
		}
		return len(names) == results && lastIsBlank(names)
	}
	return false
}

func checkStrconvError(pass *analysis.Pass) {
	syntax.Visit(pass, func(node ast.Node, stack []ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return
		}
		fn := syntax.CalleeFunc(pass, call)
		if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "strconv" {
			return
		}
		// Every strconv function returns at least one value.
		results := fn.Signature().Results()
		count := results.Len()
		if isError(results.At(count-1).Type()) && discardsError(syntax.ParentOf(stack), count) {
			pass.Reportf(call.Pos(), "strconv.%s error is ignored", fn.Name())
		}
	})
}

// statementLists returns the statement list a node holds directly.
func statementList(node ast.Node) []ast.Stmt {
	switch node := node.(type) {
	case *ast.BlockStmt:
		return node.List
	case *ast.CaseClause:
		return node.Body
	case *ast.CommClause:
		return node.Body
	}
	return nil
}

// The methods whose errors report lost writes.
const closeMethod = "Close"

const flushMethod = "Flush"

const syncMethod = "Sync"

const writeMethod = "Write"

// isWritable reports whether typ, or a pointer to it, has a Write method.
func isWritable(pkg *types.Package, typ types.Type) bool {
	if types.NewMethodSet(typ).Lookup(pkg, writeMethod) != nil {
		return true
	}
	return types.NewMethodSet(types.NewPointer(typ)).Lookup(pkg, writeMethod) != nil
}

// allBlank reports whether every expression is the blank identifier.
func allBlank(exprs []ast.Expr) bool {
	for _, expr := range exprs {
		if ident, ok := expr.(*ast.Ident); !ok || ident.Name != blank {
			return false
		}
	}
	return true
}

func checkUncheckedClose(pass *analysis.Pass) {
	syntax.Visit(pass, func(node ast.Node, stack []ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !slices.Contains([]string{closeMethod, flushMethod, syncMethod}, selector.Sel.Name) {
			return
		}
		if !isError(pass.TypesInfo.TypeOf(call)) || !isWritable(pass.Pkg, pass.TypesInfo.TypeOf(selector.X)) ||
			isReadOnlyFile(pass, stack, selector.X) || !discardsResult(syntax.ParentOf(stack)) {
			return
		}
		if selector.Sel.Name == closeMethod && isSynced(pass, stack, selector.X) || neverWritten(pass, stack, selector.X) ||
			onFailurePath(pass, stack) {
			return
		}
		pass.Reportf(call.Pos(), "the error from %s can report lost writes; check it", selector.Sel.Name)
	})
}

// onFailurePath reports whether the statement holding a call, the last node
// of the stack, is neither a defer nor a go statement and is followed in its
// statement list, after only statements that do not branch, by a return
// statement that returns an error that is not nil.
func onFailurePath(pass *analysis.Pass, stack []ast.Node) bool {
	statement := syntax.ParentOf(stack)
	switch statement.(type) {
	case *ast.DeferStmt, *ast.GoStmt:
		return false
	}
	list := statementList(syntax.ParentOf(stack[:len(stack)-1]))
	at := slices.IndexFunc(list, func(stmt ast.Stmt) bool { return stmt == statement })
	if at < 0 {
		return false
	}
	for _, later := range list[at+1:] {
		if ret, ok := later.(*ast.ReturnStmt); ok {
			return returnsFailure(pass, stack, ret)
		}
		if !isSimpleStatement(later) {
			return false
		}
	}
	return false
}

// returnsFailure reports whether ret, inside the stack, returns as its final
// result an error that is not nil: a call of fmt.Errorf or errors.New, or an
// error variable that the condition of an if statement whose body encloses
// ret checks with err != nil.
func returnsFailure(pass *analysis.Pass, stack []ast.Node, ret *ast.ReturnStmt) bool {
	if len(ret.Results) == 0 {
		return false
	}
	last := ast.Unparen(ret.Results[len(ret.Results)-1])
	if call, ok := last.(*ast.CallExpr); ok {
		return slices.Contains([]string{"fmt.Errorf", "errors.New"}, syntax.QualifiedFuncPath(syntax.CalleeFunc(pass, call)))
	}
	obj, ok := syntax.ObjectOf(pass, last)
	if !ok || !isError(obj.Type()) {
		return false
	}
	for index, node := range stack[:len(stack)-1] {
		if ifStmt, ok := node.(*ast.IfStmt); ok && stack[index+1] == ifStmt.Body && impliesSet(pass, ifStmt.Cond, obj) {
			return true
		}
	}
	return false
}

// impliesSet reports whether cond holds only when the error obj is not nil:
// it is obj != nil, alone or joined to other conditions by &&.
func impliesSet(pass *analysis.Pass, cond ast.Expr, obj types.Object) bool {
	if binary, ok := ast.Unparen(cond).(*ast.BinaryExpr); ok && binary.Op == token.LAND {
		return impliesSet(pass, binary.X, obj) || impliesSet(pass, binary.Y, obj)
	}
	return checkedError(pass, cond) == obj
}

// discardsResult reports whether parent, the parent of a call, drops the
// call's result: the call is a statement, is deferred or started as a
// goroutine, or is assigned to the blank identifier.
func discardsResult(parent ast.Node) bool {
	switch parent := parent.(type) {
	case *ast.AssignStmt:
		return allBlank(parent.Lhs)
	case *ast.ExprStmt, *ast.DeferStmt, *ast.GoStmt:
		return true
	}
	return false
}

// writeMethods returns the names of the methods that write to a file.
func writeMethods() []string {
	return []string{writeMethod, "WriteString", "WriteAt", "ReadFrom", "Truncate"}
}

// isSynced reports whether expr is a local variable that the outermost
// function of the stack syncs with a checked Sync call, and after that call
// neither writes to with a Write, WriteString, WriteAt, ReadFrom or Truncate
// method nor passes to a call: every write has been flushed and checked.
func isSynced(pass *analysis.Pass, stack []ast.Node, expr ast.Expr) bool {
	obj, ok := syntax.ObjectOf(pass, expr)
	outer := outermostFunc(stack)
	if !ok || outer == nil {
		return false
	}
	synced := token.NoPos
	syntax.InspectWithStack(outer, func(node ast.Node, inner []ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok || synced.IsValid() {
			return
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if ok && selector.Sel.Name == syncMethod && syntax.RefersTo(pass, selector.X, obj) && !discardsResult(syntax.ParentOf(inner)) {
			synced = call.End()
		}
	})
	if !synced.IsValid() {
		return false
	}
	written := false
	ast.Inspect(outer, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || call.Pos() < synced {
			return !written
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		written = written || ok && slices.Contains(writeMethods(), selector.Sel.Name) && syntax.RefersTo(pass, selector.X, obj) ||
			slices.ContainsFunc(call.Args, func(arg ast.Expr) bool { return syntax.RefersTo(pass, arg, obj) })
		return !written
	})
	return !written
}

// neverWritten reports whether expr is a variable of the outermost
// function of the stack that the function assigns, and assigns only the
// results of calls, such as tls.Dial, and otherwise only compares with ==
// or != and calls Close, Flush or Sync on: nothing is written to it, so
// there is no write to lose. A parameter the function does not assign
// holds what its caller may have written to.
func neverWritten(pass *analysis.Pass, stack []ast.Node, expr ast.Expr) bool {
	obj, ok := syntax.ObjectOf(pass, expr)
	outer := outermostFunc(stack)
	if !ok || outer == nil || obj.Pos() < outer.Pos() || obj.Pos() >= outer.End() {
		return false
	}
	calls, others := 0, 0
	ast.Inspect(outer, func(node ast.Node) bool {
		for _, value := range syntax.ValuesAssignedTo(pass, node, obj) {
			if _, ok := ast.Unparen(value).(*ast.CallExpr); ok {
				calls++
			} else {
				others++
			}
		}
		return true
	})
	if calls == 0 || others > 0 {
		return false
	}
	written := false
	syntax.InspectWithStack(outer, func(node ast.Node, inner []ast.Node) {
		ident, ok := node.(*ast.Ident)
		if !ok || written || pass.TypesInfo.Uses[ident] != obj {
			return
		}
		switch parent := syntax.ParentOf(inner).(type) {
		case *ast.AssignStmt:
			written = !slices.Contains(parent.Lhs, ast.Expr(ident))
		case *ast.BinaryExpr:
			// A comparison writes nothing.
		case *ast.SelectorExpr:
			written = !slices.Contains([]string{closeMethod, flushMethod, syncMethod}, parent.Sel.Name)
		default:
			written = true
		}
	})
	return !written
}

// isReadOnlyFile reports whether expr is a local variable that every
// assignment in the outermost function of the stack opens for reading only.
func isReadOnlyFile(pass *analysis.Pass, stack []ast.Node, expr ast.Expr) bool {
	obj, ok := syntax.ObjectOf(pass, expr)
	if !ok {
		return false
	}
	outer := outermostFunc(stack)
	if outer == nil || obj.Pos() < outer.Pos() || obj.Pos() >= outer.End() {
		return false
	}
	opens, others := 0, 0
	ast.Inspect(outer, func(node ast.Node) bool {
		for _, value := range syntax.ValuesAssignedTo(pass, node, obj) {
			if isReadOnlyOpen(pass, value) {
				opens++
			} else {
				others++
			}
		}
		return true
	})
	return opens > 0 && others == 0
}

// outermostFunc returns the outermost function declaration or literal in
// the stack, or nil.
func outermostFunc(stack []ast.Node) ast.Node {
	for _, node := range stack {
		switch node.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			return node
		}
	}
	return nil
}

// isReadOnlyOpen reports whether expr opens a file for reading only:
// os.Open, or os.OpenFile with a constant flag that asks for no write access.
func isReadOnlyOpen(pass *analysis.Pass, expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	switch syntax.QualifiedFuncPath(syntax.CalleeFunc(pass, call)) {
	case "os.Open":
		return true
	case "os.OpenFile":
		if len(call.Args) < 2 {
			return false
		}
		flag := pass.TypesInfo.Types[call.Args[1]].Value
		if flag == nil {
			return false
		}
		value, _ := constant.Int64Val(flag)
		return value&int64(os.O_WRONLY|os.O_RDWR) == 0
	}
	return false
}

func checkErrorStringConcat(pass *analysis.Pass) {
	syntax.Visit(pass, func(node ast.Node, stack []ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) != 0 {
			return
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || selector.Sel.Name != errorMethodName || !implementsError(pass.TypesInfo.TypeOf(selector.X)) {
			return
		}
		if becomesError(pass, stack, call, selector.X) {
			pass.Reportf(call.Pos(), "building an error from %s.Error() loses the original error; wrap it with %%w or errors.Join", types.ExprString(selector.X))
		}
	})
}

// becomesError reports whether the string expr, the message of the error
// cause, enclosed by the stack, is built into a string that is passed to an
// error constructor that is not also given cause, directly or through a
// variable of the enclosing function.
func becomesError(pass *analysis.Pass, stack []ast.Node, expr, cause ast.Expr) bool {
	built, parent := stringSink(pass, stack, expr)
	if call, ok := parent.(*ast.CallExpr); ok {
		return losesCause(pass, call, cause)
	}
	obj := assignedObject(pass, parent, built)
	body := syntax.EnclosingBody(stack)
	if obj == nil || body == nil {
		return false
	}
	found := false
	syntax.InspectWithStack(body, func(node ast.Node, inner []ast.Node) {
		if ident, ok := node.(*ast.Ident); ok && !found && pass.TypesInfo.Uses[ident] == obj {
			_, parent := stringSink(pass, inner, ident)
			call, ok := parent.(*ast.CallExpr)
			found = ok && losesCause(pass, call, cause)
		}
	})
	return found
}

// stringSink climbs from the string expression expr through the
// expressions that build a larger string from it (parentheses, + and
// fmt.Sprintf) and returns the outermost of them with the node enclosing it.
func stringSink(pass *analysis.Pass, stack []ast.Node, expr ast.Expr) (ast.Expr, ast.Node) {
	for index := len(stack) - 1; ; index-- {
		switch parent := stack[index].(type) {
		case *ast.ParenExpr:
			expr = parent
			continue
		case *ast.BinaryExpr:
			if parent.Op == token.ADD {
				expr = parent
				continue
			}
		case *ast.CallExpr:
			if syntax.QualifiedFuncPath(syntax.CalleeFunc(pass, parent)) == "fmt.Sprintf" {
				expr = parent
				continue
			}
		}
		return expr, stack[index]
	}
}

// losesCause reports whether call is an error constructor that is not given
// an error built from the error cause, such as the cause argument of
// NewApplicationError(err.Error(), "type", err), which keeps it in the chain.
func losesCause(pass *analysis.Pass, call *ast.CallExpr, cause ast.Expr) bool {
	signature, ok := errorConstructor(pass, call)
	return ok && canKeepCause(pass, call, signature) && !carriesCause(pass, call, types.ExprString(cause))
}

// carriesCause reports whether one of the call's arguments is an error, or
// a slice of errors, that mentions the cause, whose text is given, other
// than through its message: the cause itself, as in NewApplicationError(
// err.Error(), "type", err), or errors taken from it, as in
// NewMultiOperationExecution(err.Error(), []error{err.OperationErrors()[0]}),
// which rebuilds the error with a changed part.
func carriesCause(pass *analysis.Pass, call *ast.CallExpr, cause string) bool {
	return slices.ContainsFunc(call.Args, func(arg ast.Expr) bool {
		typ := pass.TypesInfo.TypeOf(arg)
		if slice, ok := typ.Underlying().(*types.Slice); ok {
			typ = slice.Elem()
		}
		return implementsError(typ) && mentionsBeyondMessage(arg, cause)
	})
}

// mentionsBeyondMessage reports whether expr holds the expression whose
// text is given other than as the receiver of a call of its Error method.
func mentionsBeyondMessage(expr ast.Expr, text string) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			if selector, ok := call.Fun.(*ast.SelectorExpr); ok && selector.Sel.Name == errorMethodName && types.ExprString(selector.X) == text {
				return false
			}
		}
		if child, ok := node.(ast.Expr); ok && types.ExprString(child) == text {
			found = true
		}
		return !found
	})
	return found
}

// canKeepCause reports whether the error constructor call, of the given
// signature, could keep a cause in the chain without changing the error type
// it builds or the cause the code gave it: it is errors.New or fmt.Errorf,
// which errors.Join and %w replace, or it has a parameter of slice of errors
// (variadic or not), which can take one more, or an error parameter that the
// call passes nil for. A constructor of a message-only error type
// translates the error instead, and one whose every error parameter is given
// another error holds the cause the code chose: joining the error into it
// would change that cause, not keep a chain.
func canKeepCause(pass *analysis.Pass, call *ast.CallExpr, signature *types.Signature) bool {
	switch syntax.QualifiedFuncPath(syntax.CalleeFunc(pass, call)) {
	case "errors.New", "fmt.Errorf":
		return true
	}
	params := signature.Params()
	for param := range params.Variables() {
		if slice, ok := param.Type().(*types.Slice); ok && isError(slice.Elem()) {
			return true
		}
	}
	// A variadic parameter takes the arguments past the last one.
	return slices.ContainsFunc(call.Args, func(arg ast.Expr) bool {
		index := slices.Index(call.Args, arg)
		return isError(params.At(min(index, params.Len()-1)).Type()) && syntax.IsNil(pass, arg)
	})
}

// errorConstructor returns the signature of call when it returns only an
// error, as errors.New, fmt.Errorf and error constructors do.
func errorConstructor(pass *analysis.Pass, call *ast.CallExpr) (*types.Signature, bool) {
	signature, ok := pass.TypesInfo.TypeOf(call.Fun).(*types.Signature)
	return signature, ok && signature.Results().Len() == 1 && implementsError(signature.Results().At(0).Type())
}
