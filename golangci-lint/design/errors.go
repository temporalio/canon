package design

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/errorsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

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
	return []string{errorsyntax.ErrorMethod, "Unwrap"}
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
				if len(node.Args) < 2 || !errorsyntax.IsFunction(pass, node, pathErrors, "As") {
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

// inBandErrorHow explains what error-in-band flags.
const inBandErrorHow = "In functions with no error or bool result, flags returning -1, \"\" or nil from inside an `if x != nil` " +
	"check of an error or an `if !ok` check of a bool variable. A bool parameter is an option the caller chose, " +
	"not the outcome of something the function tried, so `if !enabled { return nil }` is not flagged. Nil returned as a slice or map is an empty collection, " +
	"not a sentinel, and is not flagged. Nor is a return that follows a call that never returns (see " +
	"error-flow-indent, plus panic): it is unreachable, so no caller sees its value. Nor is a return inside " +
	"`if err != nil` that hands err to the caller in another result, one that uses err or a variable the block " +
	"assigned from err before the return, as in `result.Error = err.Error(); return result, nil`: that result " +
	"is the additional value the guidance asks for."
