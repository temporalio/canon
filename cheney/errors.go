package cheney

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/temporalio/lintx/internal/setting"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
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

func errorHandlingRules() []entry {
	return []entry{
		{
			info: rule.Info{
				ID: idHandleOnce, Class: rule.Style, Family: "errors", Source: source + "; Bill Kennedy, Ardan Labs (Ultimate Go, Service)",
				Summary: "handle an error once: either log it or return it, never both",
			},
			detail: handleOnceDetail + " " + errorBranchLogDetail,
			check:  checkHandleOnce,
		},
		{
			info:   rule.Info{ID: idWrapErrors, Source: source, Class: rule.Style, Family: "errors", Summary: "wrap errors with context when returning them up a layer"}.Mirroring(rule.Whole("wrapcheck")),
			detail: wrapErrorsDetail(),
			configure: func(analyzer *analysis.Analyzer) {
				wrap := setting.PlainFlags(analyzer, wrapSettings{IgnoreSigs: defaultIgnoreSigs()}, nil)
				analyzer.Run = setting.Run(wrap, func(pass *analysis.Pass, wrap wrapSettings) {
					checkWrapErrors(pass, slices.Concat(wrap.IgnoreSigs, wrap.ExtraIgnoreSigs))
				})
			},
		},
		{
			info:   rule.Info{ID: idNoErrorText, Source: source, Class: rule.Bug, Family: "errors", Summary: "never inspect err.Error() text"},
			detail: noErrorTextDetail,
			check:  checkErrorText,
		},
	}
}

// errorAPIRules are the rules about errors a package exposes to its callers.
func errorAPIRules() []entry {
	return []entry{
		{
			info:   rule.Info{ID: idNoSentinels, Source: source, Class: rule.Design, Family: "errors", Summary: "avoid sentinel errors as API"},
			detail: "Flags exported package-level variables whose type implements error.",
			check:  checkExportedSentinels,
		},
		{
			info: rule.Info{ID: idAssertBehaviour, Source: source, Class: rule.Design, Family: "errors", Summary: "assert errors for behaviour, not type"},
			detail: "Flags, in non-test files, type assertions and type switch cases on an error that name a concrete type, " +
				"and errors.As calls whose target points to a concrete type, when the code could assert for behaviour instead: " +
				"the analyzed package or module declares the type, so it can give the type behaviour to assert; or the code " +
				"calls a method of the type other than Error and Unwrap on the asserted value (the variable an assignment, " +
				"the switch or errors.As binds it to, or the assertion itself), so an interface of that method asserts the " +
				"behaviour it uses. " +
				"A type of another module that the code only tells apart from other errors, or reads fields of, such as a " +
				"*serviceerror.NotFound, offers no behaviour to assert, and is not flagged: the coupling is that module's " +
				"API, which the exported error types rule flags where it is declared.",
			check: checkAssertBehaviour,
		},
	}
}

// errorVars returns the error variables referenced anywhere under node.
func errorVars(pass *analysis.Pass, node ast.Node) []types.Object {
	var found []types.Object
	ast.Inspect(node, func(child ast.Node) bool {
		if ident, ok := child.(*ast.Ident); ok {
			if variable, ok := pass.TypesInfo.Uses[ident].(*types.Var); ok && isError(variable.Type()) {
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
	inspect(files, func(node ast.Node) {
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
			if !ok || syntax.LogLevel(callee(pass, call)) == none {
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
				found = found || len(assign.Rhs) != len(assign.Lhs) || !referencedIn(pass, assign.Rhs[index], obj)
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
	fn := callee(pass, call)
	if !assigned || fn == nil || fn.Pkg() == nil || inModule(pass, fn.Pkg().Path()) || ignoredSig(fn, ignored) {
		return nil, false
	}
	return fn, true
}

func checkWrapErrors(pass *analysis.Pass, ignored []string) {
	inspect(syntax.Production(pass.Fset, pass.Files), func(node ast.Node) {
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
	return callsPanic(pass, call) || isFunction(pass, call, "os", "Exit") || isFunction(pass, call, "runtime", "Goexit") ||
		slices.Contains(endingLevels(), syntax.LogLevel(callee(pass, call)))
}

// textSearches are the strings functions that search or compare text.
func textSearches() []string {
	return []string{"Contains", "ContainsAny", "HasPrefix", "HasSuffix", "Index", "EqualFold", "Compare", "Count", "Cut", "CutPrefix", "CutSuffix"}
}

// inspectsText reports whether a call searches or compares its arguments'
// text.
func inspectsText(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn := callee(pass, call)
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
	return ok && sel.Sel.Name == errorMethod && isError(pass.TypesInfo.TypeOf(sel.X))
}

func checkErrorText(pass *analysis.Pass) {
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		walk(file, func(node ast.Node, parents []ast.Node) {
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
		if name.IsExported() && isError(pass.TypesInfo.Defs[name].Type()) {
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
		if obj := exprObject(pass, receiver); obj != nil {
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
	named, ok := deref(typ).(*types.Named)
	return !ok || declaredInModule(pass, named.Obj()) || behaviourUsed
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
	return ok && unary.Op == token.AND && uses.vars[exprObject(pass, unary.X)]
}

func checkAssertBehaviour(pass *analysis.Pass) {
	uses := methodCalls(pass)
	report := func(node ast.Node) {
		pass.Reportf(node.Pos(), "error asserted to a concrete type; assert for behaviour with an interface")
	}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		walk(file, func(node ast.Node, parents []ast.Node) {
			switch node := node.(type) {
			case *ast.TypeAssertExpr:
				if node.Type != nil && isError(pass.TypesInfo.TypeOf(node.X)) && concrete(pass, node.Type) &&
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
	if !isError(pass.TypesInfo.TypeOf(switchedOperand(statement))) {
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
