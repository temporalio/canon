package googlestyle

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/runcache"
	"github.com/temporalio/lintx/internal/syntax"
)

const (
	errorfName = "Errorf"
	// errorsNewName is the name of errors.New.
	errorsNewName = "New"
)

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

func errorRules() []entry {
	allocating := runcache.New(newAllocatingIndex)
	return []entry{
		{
			info:  rule.Info{ID: "errorf-wrap-last", Source: googleStyle, Class: rule.Style, Family: "errors", Summary: "put %w at the end: \"...: %w\""},
			doc:   wrapLastDoc,
			check: checkWrapLast,
		},
		{
			info: rule.Info{ID: "error-compare-is", Source: googleStyle, Class: rule.Bug, Family: "errors", Summary: "compare errors with errors.Is and errors.As, never == or a type assertion"}.
				Mirroring(rule.Whole("errorlint")),
			doc: "Flags == and != where either side has the error interface type and neither side is nil, a case other " +
				"than nil of a switch on a value of the error interface type, which compares with ==, and type " +
				"assertions and type switches on a value of the error interface type. Bodies of methods named Is, As, Unwrap " +
				"and Error are not checked.",
			check: checkErrorCompare,
		},
		{
			info:  rule.Info{ID: "error-typed-nil", Source: googleStyle, Class: rule.Bug, Family: "errors", Summary: "do not return a typed nil pointer as an error"},
			doc:   typedNilDoc,
			check: func(pass *analysis.Pass) { checkTypedNil(pass, allocating.Get(pass.Fset)) },
		},
	}
}

// errorfFormat returns the literal format string of a fmt.Errorf call.
func errorfFormat(pass *analysis.Pass, call *ast.CallExpr) (string, bool) {
	if !isPackageFunc(calleeFunc(pass, call), fmtPath, errorfName) || len(call.Args) == 0 {
		return "", false
	}
	return stringLiteral(call.Args[0])
}

// eachCall calls visit for every call expression in the non-generated files.
func eachCall(pass *analysis.Pass, visit func(call *ast.CallExpr)) {
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			if call, ok := node.(*ast.CallExpr); ok {
				visit(call)
			}
			return true
		})
	}
}

func checkWrapLast(pass *analysis.Pass) {
	eachCall(pass, func(call *ast.CallExpr) {
		format, ok := errorfFormat(pass, call)
		if !ok {
			return
		}
		args := call.Args[1:]
		var first, last formatVerb
		count := 0
		for verb := range formatVerbs(format) {
			if verb.verb != 'w' {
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
		endsWithWrap := last.end == len(format) &&
			(last.start == 0 || strings.HasSuffix(format[:last.start], ": "))
		categoryFirst := first.start == 0 && first.arg < len(args) && !call.Ellipsis.IsValid() &&
			(isPackageCategory(pass, args[first.arg]) || constructsCategory(pass, args[first.arg]))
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
	fn := calleeFunc(pass, call)
	if isPackageFunc(fn, errorsPath, errorsNewName) || isPackageFunc(fn, fmtPath, errorfName) {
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
		return types.Implements(obj.Type(), errorType().Underlying().(*types.Interface))
	default:
		return false
	}
}

func errorType() types.Type {
	return types.Universe.Lookup("error").Type()
}

func isErrorInterface(t types.Type) bool {
	return t != nil && types.Identical(t, errorType())
}

func isNil(pass *analysis.Pass, expr ast.Expr) bool {
	return pass.TypesInfo.Types[expr].IsNil()
}

func checkErrorCompare(pass *analysis.Pass) {
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.FuncDecl:
				switch node.Name.Name {
				case "Is", "As", "Unwrap", "Error":
					return node.Recv == nil
				}
			case *ast.BinaryExpr:
				checkErrorEquality(pass, node)
			case *ast.TypeAssertExpr:
				if node.Type != nil && isErrorInterface(pass.TypesInfo.TypeOf(node.X)) {
					pass.Reportf(node.Pos(), "use errors.As, which sees through wrapping")
				}
			case *ast.TypeSwitchStmt:
				checkErrorTypeSwitch(pass, node)
			case *ast.SwitchStmt:
				checkErrorSwitch(pass, node)
			}
			return true
		})
	}
}

func checkErrorEquality(pass *analysis.Pass, binary *ast.BinaryExpr) {
	if binary.Op != token.EQL && binary.Op != token.NEQ || isNil(pass, binary.X) || isNil(pass, binary.Y) {
		return
	}
	if isErrorInterface(pass.TypesInfo.TypeOf(binary.X)) || isErrorInterface(pass.TypesInfo.TypeOf(binary.Y)) {
		pass.Reportf(binary.Pos(), "use errors.Is, which sees through wrapping")
	}
}

// checkErrorSwitch reports the cases of a switch on an error that compare
// it with ==, as switch err { case io.EOF: } does.
func checkErrorSwitch(pass *analysis.Pass, statement *ast.SwitchStmt) {
	if statement.Tag == nil || !isErrorInterface(pass.TypesInfo.TypeOf(statement.Tag)) {
		return
	}
	for _, clause := range statement.Body.List {
		for _, value := range clause.(*ast.CaseClause).List {
			if !isNil(pass, value) {
				pass.Reportf(value.Pos(), "use errors.Is, which sees through wrapping, instead of a switch on the error")
			}
		}
	}
}

func checkErrorTypeSwitch(pass *analysis.Pass, statement *ast.TypeSwitchStmt) {
	var subject ast.Expr
	switch assign := statement.Assign.(type) {
	case *ast.AssignStmt:
		subject = assign.Rhs[0]
	case *ast.ExprStmt:
		subject = assign.X
	}
	assertion, _ := subject.(*ast.TypeAssertExpr)
	if assertion != nil && isErrorInterface(pass.TypesInfo.TypeOf(assertion.X)) {
		pass.Reportf(statement.Pos(), "use errors.As, which sees through wrapping, instead of a type switch")
	}
}

// typedNilDoc explains what error-typed-nil flags.
const typedNilDoc = "Flags a returned value of a concrete pointer type in a result position of type error, unless " +
	"it is never nil: an &-expression or a call of new; a call of a function this package declares whose every " +
	"return statement returns one of those, or a local variable proven not nil there as below; a call to go-multierror's Append; a call of another " +
	"package's constructor, whose name starts with New or new; a sentinel error, a package-level variable named " +
	"ErrX or errX; a package-level variable of this package declared with one of those values that no code of " +
	"the package assigns or takes the address of; a local variable that its declaring function, function " +
	"literals included, only ever assigns such values and whose address it never takes; a local variable whose " +
	"assignment or nil check proves it non-nil on every path to the return; a variable a type " +
	"switch on an interface declares for a case, unless it is assigned or its address taken, since it holds the " +
	"dynamic value of an interface that was not nil; or a local variable returned where it was checked: in the " +
	"block of an if whose condition checks v != nil (alone or joined by &&), is the ok of v, ok := " +
	"errors.AsType[T](err) or v, ok := err.(T) in the if's init or in an earlier statement of the block that " +
	"holds the if, or calls errors.As(err, &v); in the else block of an if that checks v == nil; after an if in " +
	"an enclosing block that checks v == nil and ends in a return; or after such a v, ok in an enclosing block " +
	"when a later statement before the return stops unless ok: testify's require.True(t, ok) or its " +
	"Assertions' True(ok), or an if !ok whose block ends in a return, panic, os.Exit, log.Fatal, t.Fatal, " +
	"t.FailNow, t.Skip or a require assertion. A check holds only until the variable may be nil again: an " +
	"assignment between the check and the return of a value not known never to be nil, or taking its " +
	"address there, as e = lookup(\"\") after if e == nil { return nil }, undoes it. A call of another package's function whose name does not start " +
	"with New or new is not flagged when its source shows that every return statement of its body returns an " +
	"&-expression or a call of new, as nexus.HandlerErrorf returns &HandlerError{...}; it is flagged when " +
	"its source cannot be read or returns anything else, since it may then return nil."

func signature(t types.Type) *types.Signature {
	sig, _ := t.(*types.Signature)
	return sig
}

// nilFacts is what error-typed-nil knows about a package: the bodies of
// its functions, its package-level variables that are set once to a value
// that is never nil (see stableVars), and the variables type switches
// declare for their cases.
type nilFacts struct {
	pass     *analysis.Pass
	bodies   map[types.Object]*ast.BlockStmt
	stable   map[types.Object]bool
	switched map[types.Object]bool
	// constructing are the functions whose returns constructs is reading,
	// so that a function that returns its own result ends the reading.
	constructing map[types.Object]bool
	// allocating reads the source of other packages' functions.
	allocating *allocatingIndex
}

func checkTypedNil(pass *analysis.Pass, allocating *allocatingIndex) {
	facts := &nilFacts{
		pass:         pass,
		allocating:   allocating,
		bodies:       syntax.FunctionBodies(pass.TypesInfo, pass.Files),
		switched:     map[types.Object]bool{},
		constructing: map[types.Object]bool{},
	}
	for node, object := range pass.TypesInfo.Implicits {
		if _, ok := node.(*ast.CaseClause); ok {
			facts.switched[object] = true
		}
	}
	facts.stable = facts.stableVars()
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, decl := range file.Decls {
			ast.Inspect(decl, func(node ast.Node) bool {
				switch fn := node.(type) {
				case *ast.FuncDecl:
					if fn.Body != nil {
						facts.checkReturns(decl, signature(pass.TypesInfo.TypeOf(fn.Name)), fn.Body)
					}
				case *ast.FuncLit:
					facts.checkReturns(decl, signature(pass.TypesInfo.TypeOf(fn)), fn.Body)
				}
				return true
			})
		}
	}
}

// stableVars returns the package-level variables declared with a value
// that is never nil (see allocates and constructs) and that no code of the
// package assigns or takes the address of: they hold that value for good.
func (f *nilFacts) stableVars() map[types.Object]bool {
	stable := f.declaredNonNil()
	for _, file := range f.pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.AssignStmt:
				for _, target := range node.Lhs {
					delete(stable, identObject(f.pass, target))
				}
			case *ast.UnaryExpr:
				if node.Op == token.AND {
					delete(stable, identObject(f.pass, node.X))
				}
			}
			return true
		})
	}
	return stable
}

// declaredNonNil returns the package-level variables declared with a value
// that is never nil.
func (f *nilFacts) declaredNonNil() map[types.Object]bool {
	declared := map[types.Object]bool{}
	for _, file := range f.pass.Files {
		for _, decl := range file.Decls {
			gen, _ := decl.(*ast.GenDecl)
			if gen == nil {
				continue
			}
			for _, spec := range gen.Specs {
				value, _ := spec.(*ast.ValueSpec)
				if value == nil || len(value.Values) != len(value.Names) {
					continue
				}
				for i, name := range value.Names {
					declared[f.pass.TypesInfo.Defs[name]] = f.neverNil(value.Values[i])
				}
			}
		}
	}
	return declared
}

// neverNil reports whether the expression is an allocation (see allocates)
// or a call of a constructor (see constructs).
func (f *nilFacts) neverNil(expr ast.Expr) bool {
	call, _ := ast.Unparen(expr).(*ast.CallExpr)
	return allocates(f.pass, expr) || call != nil && f.constructs(calleeFunc(f.pass, call))
}

// allocates reports whether the expression is an &-expression or a call of
// new, which are never nil.
func allocates(pass *analysis.Pass, expr ast.Expr) bool {
	call, _ := ast.Unparen(expr).(*ast.CallExpr)
	return isAddressOf(expr) || call != nil && isBuiltinCall(pass, call, newBuiltin)
}

// checkReturns checks the return statements that belong to one function,
// leaving nested function literals to their own visit. Scope is the
// top-level declaration that holds the function, where the variables it
// returns are declared and assigned, including those a literal captures.
func (f *nilFacts) checkReturns(scope ast.Node, sig *types.Signature, body *ast.BlockStmt) {
	var stack []ast.Node
	ast.Inspect(body, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if _, ok := node.(*ast.FuncLit); ok {
			return false
		}
		stack = append(stack, node)
		statement, _ := node.(*ast.ReturnStmt)
		if statement == nil || len(statement.Results) != sig.Results().Len() {
			return true
		}
		for i, result := range statement.Results {
			if isErrorInterface(sig.Results().At(i).Type()) && f.mayBeTypedNil(result) && !f.provenNonNil(scope, stack, result) {
				f.pass.Reportf(result.Pos(), "a nil %s returned as an error is not a nil error; return the error interface", f.pass.TypesInfo.TypeOf(result))
			}
		}
		return true
	})
}

// provenNonNil reports whether a returned local variable cannot be a nil
// that turns into a non-nil error at the return: every assignment to it
// stores a value that is never nil (see allocated); the return is guarded
// by a check that it is not nil (see guarded); or a type switch on an
// interface value declared it for a case and nothing assigns it, so it holds
// the dynamic value of an interface that was not nil.
func (f *nilFacts) provenNonNil(scope ast.Node, stack []ast.Node, expr ast.Expr) bool {
	ident, _ := ast.Unparen(expr).(*ast.Ident)
	if ident == nil {
		return false
	}
	variable, _ := f.pass.TypesInfo.Uses[ident].(*types.Var)
	if variable == nil || variable.Parent() == variable.Pkg().Scope() {
		return false
	}
	unchanged := func(from token.Pos) bool { return !f.reassigned(scope, variable, from, stack[len(stack)-1].Pos()) }
	return f.allocated(scope, variable) || guarded(f.pass, stack, variable, unchanged) ||
		f.switched[variable] && len(assignedValues(f.pass, scope, variable)) == 0 && !addressTaken(f.pass, scope, variable) ||
		f.nonNilAtReturn(scope, stack[0].(*ast.BlockStmt), stack[len(stack)-1].(*ast.ReturnStmt), variable)
}

// reassigned reports whether the scope may store nil in the variable
// between the two positions: it assigns it a value that is not known never
// to be nil (see neverNil), or takes its address.
func (f *nilFacts) reassigned(scope ast.Node, variable *types.Var, from, to token.Pos) bool {
	found := false
	ast.Inspect(scope, func(node ast.Node) bool {
		if found || node == nil || node.End() <= from || node.Pos() >= to {
			return false
		}
		if node.Pos() < from {
			return true // it encloses the range: look inside
		}
		switch node := node.(type) {
		case *ast.AssignStmt:
			found = slices.ContainsFunc(storedIn(f.pass, node.Lhs, node.Rhs, variable), func(value ast.Expr) bool {
				return value == nil || !f.neverNil(value)
			})
		case *ast.UnaryExpr:
			found = node.Op == token.AND && identObject(f.pass, node.X) == variable
		}
		return !found
	})
	return found
}

// allocated reports whether the scope assigns the variable at least once
// and only ever a value that is never nil (see neverNil), and never takes
// its address.
func (f *nilFacts) allocated(scope ast.Node, variable *types.Var) bool {
	values := assignedValues(f.pass, scope, variable)
	return len(values) > 0 && !addressTaken(f.pass, scope, variable) && !slices.ContainsFunc(values, func(value ast.Expr) bool {
		return value == nil || !f.neverNil(value)
	}) && localDeclarations(f.pass, scope)[variable] != nil
}

// assignedValues returns the values the scope assigns to the variable, with
// nil for an assignment from a call with several results.
func assignedValues(pass *analysis.Pass, scope ast.Node, variable *types.Var) []ast.Expr {
	var values []ast.Expr
	ast.Inspect(scope, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			values = append(values, storedIn(pass, node.Lhs, node.Rhs, variable)...)
		case *ast.ValueSpec:
			values = append(values, storedIn(pass, node.Names, node.Values, variable)...)
		}
		return true
	})
	return values
}

// storedIn returns the values of one assignment or declaration that go to
// the variable, with nil where the values are a call with several results.
func storedIn[E ast.Expr](pass *analysis.Pass, targets []E, values []ast.Expr, variable *types.Var) []ast.Expr {
	var stored []ast.Expr
	for i, target := range targets {
		if identObject(pass, target) != variable {
			continue
		}
		if len(values) != len(targets) {
			stored = append(stored, nil)
			continue
		}
		stored = append(stored, values[i])
	}
	return stored
}

// addressTaken reports whether the scope takes the variable's address.
func addressTaken(pass *analysis.Pass, scope ast.Node, variable *types.Var) bool {
	taken := false
	ast.Inspect(scope, func(node ast.Node) bool {
		unary, _ := node.(*ast.UnaryExpr)
		taken = taken || unary != nil && unary.Op == token.AND && identObject(pass, unary.X) == variable
		return !taken
	})
	return taken
}

// guarded reports whether the return at the top of the stack runs only when
// the variable is not nil: it is in the block of an if whose condition
// checks v != nil (possibly joined with &&), or is the ok of
// v, ok := errors.AsType[T](err), or calls errors.As(err, &v); or it is in
// the else block of an if that checks v == nil; or an earlier statement of
// an enclosing block is an if that checks v == nil and ends in a return. A
// check counts only when unchanged reports that nothing between it and the
// return may store nil in the variable again.
func guarded(pass *analysis.Pass, stack []ast.Node, variable *types.Var, unchanged func(from token.Pos) bool) bool {
	for i := len(stack) - 1; i > 0; i-- {
		inner := stack[i]
		switch outer := stack[i-1].(type) {
		case *ast.IfStmt:
			if inner == outer.Body && (establishesNonNil(pass, outer, outer.Cond, variable) || okEarlier(pass, stack[:i-1], outer, variable)) ||
				inner == outer.Else && comparesNil(pass, outer.Cond, token.EQL, variable) {
				if unchanged(inner.Pos()) {
					return true
				}
			}
		case *ast.BlockStmt:
			if from, ok := earlierNilReturn(pass, outer.List, inner, variable); ok && unchanged(from) {
				return true
			}
			if from, ok := checkedEarlier(pass, outer.List, inner, variable); ok && unchanged(from) {
				return true
			}
		}
	}
	return false
}

// earlierNilReturn reports whether a statement of the list before inner is
// an if that checks v == nil and whose block ends in a return, and returns
// where the last such if ends.
func earlierNilReturn(pass *analysis.Pass, list []ast.Stmt, inner ast.Node, variable *types.Var) (token.Pos, bool) {
	position := slices.IndexFunc(list, func(statement ast.Stmt) bool { return statement == inner })
	for _, statement := range slices.Backward(list[:position]) {
		check, _ := statement.(*ast.IfStmt)
		if check == nil || !comparesNil(pass, check.Cond, token.EQL, variable) || len(check.Body.List) == 0 {
			continue
		}
		if _, ok := check.Body.List[len(check.Body.List)-1].(*ast.ReturnStmt); ok {
			return check.Body.End(), true
		}
	}
	return token.NoPos, false
}

// okEarlier reports whether the condition of the if is the ok of
// v, ok := err.(T) or v, ok := errors.AsType[T](err), an earlier statement
// of the block that holds the if, at the top of the stack.
func okEarlier(pass *analysis.Pass, stack []ast.Node, check *ast.IfStmt, variable *types.Var) bool {
	ok, _ := ast.Unparen(check.Cond).(*ast.Ident)
	block, _ := stack[len(stack)-1].(*ast.BlockStmt)
	if ok == nil || block == nil {
		return false
	}
	position := slices.IndexFunc(block.List, func(statement ast.Stmt) bool { return statement == check })
	return slices.ContainsFunc(block.List[:position], func(statement ast.Stmt) bool {
		return foundBy(pass, statement, ok, variable)
	})
}

// checkedEarlier reports whether a statement of the list before inner is
// v, ok := err.(T) or v, ok := errors.AsType[T](err), followed, still before
// inner, by a statement that stops unless ok: testify's require.True on ok,
// or an if !ok whose block ends in a return or stops the test or the
// program.
func checkedEarlier(pass *analysis.Pass, list []ast.Stmt, inner ast.Node, variable *types.Var) (token.Pos, bool) {
	position := slices.IndexFunc(list, func(statement ast.Stmt) bool { return statement == inner })
	for index, statement := range slices.Backward(list[:position]) {
		assign, _ := statement.(*ast.AssignStmt)
		if assign == nil {
			continue
		}
		ok, _ := assign.Lhs[len(assign.Lhs)-1].(*ast.Ident)
		if ok == nil || !foundBy(pass, assign, ok, variable) {
			continue
		}
		if slices.ContainsFunc(list[index+1:position], func(check ast.Stmt) bool { return stopsUnless(pass, check, identObject(pass, ok)) }) {
			return assign.End(), true
		}
	}
	return token.NoPos, false
}

// stopsUnless reports whether a statement stops the test or returns when
// ok is false: require.True(t, ok), r.True(ok) on testify's
// require.Assertions, or if !ok { ...; return }, with t.Fatal, FailNow, a
// require assertion, panic, os.Exit or log.Fatal in place of the return.
func stopsUnless(pass *analysis.Pass, statement ast.Stmt, ok types.Object) bool {
	switch statement := statement.(type) {
	case *ast.ExprStmt:
		call, isCall := statement.X.(*ast.CallExpr)
		if !isCall {
			return false
		}
		fn := calleeFunc(pass, call)
		if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != requirePath || fn.Name() != "True" {
			return false
		}
		index := 0
		if fn.Signature().Recv() == nil {
			index = 1
		}
		return index < len(call.Args) && identObject(pass, ast.Unparen(call.Args[index])) == ok
	case *ast.IfStmt:
		not, _ := ast.Unparen(statement.Cond).(*ast.UnaryExpr)
		if not == nil || not.Op != token.NOT || identObject(pass, ast.Unparen(not.X)) != ok || len(statement.Body.List) == 0 {
			return false
		}
		return endsFunction(pass, statement.Body.List[len(statement.Body.List)-1])
	}
	return false
}

// endsFunction reports whether a statement returns, or stops the test or
// the program.
func endsFunction(pass *analysis.Pass, statement ast.Stmt) bool {
	switch statement := statement.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.ExprStmt:
		call, _ := statement.X.(*ast.CallExpr)
		if call == nil {
			return false
		}
		fn := calleeFunc(pass, call)
		return isBuiltinCall(pass, call, panicBuiltin) || stopsTest(pass, call) || fn != nil && exitsProgram(fn)
	}
	return false
}

// establishesNonNil reports whether the condition of the if, when true,
// means the variable is not nil.
func establishesNonNil(pass *analysis.Pass, check *ast.IfStmt, cond ast.Expr, variable *types.Var) bool {
	switch cond := ast.Unparen(cond).(type) {
	case *ast.BinaryExpr:
		if cond.Op == token.LAND {
			return establishesNonNil(pass, check, cond.X, variable) || establishesNonNil(pass, check, cond.Y, variable)
		}
		return comparesNil(pass, cond, token.NEQ, variable)
	case *ast.Ident:
		return foundBy(pass, check.Init, cond, variable)
	case *ast.CallExpr:
		return isPackageFunc(calleeFunc(pass, cond), errorsPath, "As") && targets(pass, cond.Args[len(cond.Args)-1], variable)
	}
	return false
}

// targets reports whether expr is &v.
func targets(pass *analysis.Pass, expr ast.Expr, variable *types.Var) bool {
	unary, _ := ast.Unparen(expr).(*ast.UnaryExpr)
	return unary != nil && unary.Op == token.AND && identObject(pass, unary.X) == variable
}

// foundBy reports whether init is v, ok := errors.AsType[T](err) or
// v, ok := err.(T) and ok is the condition. A type assertion that succeeds
// gives the dynamic value of an interface that was not nil.
func foundBy(pass *analysis.Pass, init ast.Stmt, ok *ast.Ident, variable *types.Var) bool {
	assign, _ := init.(*ast.AssignStmt)
	if assign == nil || len(assign.Rhs) != 1 {
		return false
	}
	value, found := assign.Lhs[0], assign.Lhs[len(assign.Lhs)-1]
	if identObject(pass, value) != variable || identObject(pass, found) != identObject(pass, ok) {
		return false
	}
	switch rhs := ast.Unparen(assign.Rhs[0]).(type) {
	case *ast.CallExpr:
		return isPackageFunc(calleeFunc(pass, rhs), errorsPath, "AsType")
	case *ast.TypeAssertExpr:
		return true
	}
	return false
}

// comparesNil reports whether cond compares the variable with nil using op.
func comparesNil(pass *analysis.Pass, cond ast.Expr, op token.Token, variable *types.Var) bool {
	binary, _ := ast.Unparen(cond).(*ast.BinaryExpr)
	if binary == nil || binary.Op != op {
		return false
	}
	return isNil(pass, binary.Y) && identObject(pass, binary.X) == variable ||
		isNil(pass, binary.X) && identObject(pass, binary.Y) == variable
}

// mayBeTypedNil reports whether the expression has a pointer type and may be
// nil. Never nil: a value that neverNil accepts, a sentinel error variable
// (see isSentinel), and a stable package-level variable (see stableVars).
func (f *nilFacts) mayBeTypedNil(expr ast.Expr) bool {
	if _, ok := f.pass.TypesInfo.TypeOf(expr).(*types.Pointer); !ok || f.neverNil(expr) {
		return false
	}
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return !f.fixed(f.pass.TypesInfo.Uses[expr])
	case *ast.SelectorExpr:
		return !f.fixed(f.pass.TypesInfo.Uses[expr.Sel])
	}
	return true
}

// fixed reports whether the object is a sentinel error or a stable
// package-level variable.
func (f *nilFacts) fixed(object types.Object) bool {
	return isSentinel(object) || f.stable[object]
}

// constructs reports whether fn returns a value that is never nil. When the
// package declares fn, every return statement of its body returns an
// &-expression, a call of new, or a local variable proven not nil there
// (see provenNonNil). Otherwise fn is a constructor by the
// naming convention, its name starts with New or new, or its source shows
// that every return statement returns an &-expression or a call of new
// (see allocatingIndex). The go-multierror Append contract also guarantees
// a non-nil result.
func (f *nilFacts) constructs(fn *types.Func) bool {
	if fn == nil {
		return false
	}
	if isPackageFunc(fn, "github.com/hashicorp/go-multierror", "Append") {
		return true
	}
	body, ok := f.bodies[fn.Origin()]
	if !ok {
		return isConstructorName(fn.Name()) || f.allocating.allocates(f.pass.Fset, fn.Origin())
	}
	if f.constructing[fn.Origin()] {
		// A function that returns its own call's result proves nothing.
		return false
	}
	f.constructing[fn.Origin()] = true
	defer delete(f.constructing, fn.Origin())
	result := true
	var stack []ast.Node
	ast.Inspect(body, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if _, ok := node.(*ast.FuncLit); ok {
			return false
		}
		stack = append(stack, node)
		if statement, ok := node.(*ast.ReturnStmt); ok {
			result = result && len(statement.Results) == 1 &&
				(allocates(f.pass, statement.Results[0]) || f.provenNonNil(body, stack, statement.Results[0]))
		}
		return true
	})
	return result
}

// isAddressOf reports whether the expression is an &-expression.
func isAddressOf(expr ast.Expr) bool {
	unary, _ := ast.Unparen(expr).(*ast.UnaryExpr)
	return unary != nil && unary.Op == token.AND
}

// isSentinel reports whether the object is a sentinel error: a package-level
// variable named ErrX or errX, by the Go convention for error values that
// are set once and compared against.
func isSentinel(object types.Object) bool {
	v, ok := object.(*types.Var)
	if !ok || v.Parent() != v.Pkg().Scope() {
		return false
	}
	rest, ok := strings.CutPrefix(v.Name(), "Err")
	if !ok {
		rest, ok = strings.CutPrefix(v.Name(), "err")
	}
	return ok && (rest == "" || unicode.IsUpper([]rune(rest)[0]))
}
