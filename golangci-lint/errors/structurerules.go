package errors

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

const initName = "init"

// mustDoc explains what must-functions flags.
const mustDoc = "Flags a function named Must or Must followed by an upper-case letter (or must...) whose body " +
	"does nothing that stops the program or the test on failure: it calls none of panic, log's Fatal " +
	"and Panic functions, os.Exit, t.Fatal, t.Fatalf, t.FailNow, t.Skip, testify's require or another " +
	"Must function. Test helpers that stop the test follow the convention too. It also flags a call to " +
	"such a function from inside a function declaration in a file that is not test code, unless the caller is init " +
	"or itself a Must function, or the call takes no input: its arguments, and a method's receiver, are built " +
	"from constants alone, as regexp.MustCompile(`^v\\d+$`) or sp.MustRegister(\"op\", NewProcessor(handler{})) " +
	"on sp := NewServiceProcessor(\"svc\") are. Built from constants alone are a constant, nil or a function; a " +
	"composite literal, or its address, whose elements are; a conversion, or a call of a constructor (a function " +
	"or method whose name starts with New or new, which builds its value from its arguments) whose arguments " +
	"and receiver are, while any other call, such as os.Getenv(\"N\"), may read input of its own; and a local variable that its function assigns at least once, only such values, and whose " +
	"address it never takes. Such a call fails, if ever, on every run, as a programmer error testing finds, " +
	"never on \"things like user input\", which the guide keeps Must functions away from; a parameter or a " +
	"package-level variable may hold input. Test code is a _test.go file or a file that imports testing, testify or " +
	"gomock, such as a package of tests' shared suite code. Calls in package-level variable initializers are allowed. Not Must " +
	"functions: a Must-named function with an empty body, which is a marker method sealing an " +
	"interface (mustImplementResult); a chaining builder method that returns its receiver's " +
	"type, such as a query builder's MustNot; and a predicate, whose only result is a bool, such as " +
	"mustBeFresh() bool, which says whether something must happen. The guide's Must functions return the value " +
	"they made, or nothing, so a bool alone is read as an answer, not a made value."

// noLibraryPanicDoc explains what no-library-panic flags.
const noLibraryPanicDoc = "Flags a call of the panic builtin, in a function declaration in a file of library code: not a test file " +
	"(a _test.go file, or a file that imports testing, testify or gomock, such as a package of tests' shared " +
	"environment code, which runs only in tests), and not in package main, that reports a failure the code could " +
	"return as an error: its argument uses a local variable, parameter or field whose type implements error, as in " +
	"panic(err) or panic(fmt.Sprintf(\"load: %v\", err)), or it runs in the block of an if that checks such a " +
	"value != nil (alone or joined by &&) or in the else of one that checks == nil. Effective Go reserves panic " +
	"for when \"the program simply cannot continue\" and calls it \"a way to indicate that something impossible " +
	"has happened\", so a panic on an impossible state or on API misuse, such as the default of an exhaustive " +
	"switch or Next called without HasNext, is not flagged. Nor are panics in init, Effective Go's counterexample " +
	"of a library that truly cannot set itself up; panics in functions named Must or must; and a re-panic of a " +
	"value assigned the result of recover, or a type assertion of one, in the same function, which resumes a panic " +
	"already under way after cleaning up. Function literals at package level are not checked."

func checkLibraryPanic(pass *analysis.Pass) {
	if pass.Pkg.Name() == mainPackage {
		return
	}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		if isTestCode(pass, file) {
			continue
		}
		for _, decl := range file.Decls {
			fn, _ := decl.(*ast.FuncDecl)
			if fn == nil || fn.Body == nil || isMustName(fn.Name.Name) || fn.Recv == nil && fn.Name.Name == initName {
				continue
			}
			reportErrorPanics(pass, fn.Body)
		}
	}
}

// reportErrorPanics reports the panics in the body that report an error:
// with an argument that carries one (see carriesError), or in a branch that
// runs when one is not nil (see failureBranch). Re-panics of recovered
// values are left alone.
func reportErrorPanics(pass *analysis.Pass, body *ast.BlockStmt) {
	recovered := recoveredValues(pass, body)
	var failures []ast.Node
	inFailure := func(pos token.Pos) bool {
		return slices.ContainsFunc(failures, func(branch ast.Node) bool { return within(pos, branch) })
	}
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.IfStmt:
			if branch := failureBranch(pass, node); branch != nil {
				failures = append(failures, branch)
			}
		case *ast.CallExpr:
			if syntax.IsBuiltinCall(pass, node, panicBuiltin) && !recovered[syntax.IdentObject(pass, node.Args[0])] &&
				(carriesError(pass, node.Args[0]) || inFailure(node.Pos())) {
				pass.Reportf(node.Pos(), "library code returns an error instead of panicking")
			}
		}
		return true
	})
}

// failureBranch returns the branch of the if that runs when an error value
// is not nil: the block of if err != nil (alone or joined by &&), or the
// else of if err == nil. It returns nil for any other if.
func failureBranch(pass *analysis.Pass, check *ast.IfStmt) ast.Node {
	if comparesError(pass, check.Cond, token.NEQ) {
		return check.Body
	}
	if check.Else != nil && comparesError(pass, check.Cond, token.EQL) {
		return check.Else
	}
	return nil
}

// comparesError reports whether cond compares a value whose type implements
// error with nil using op; with token.NEQ, either side of && may.
func comparesError(pass *analysis.Pass, cond ast.Expr, op token.Token) bool {
	binary, _ := ast.Unparen(cond).(*ast.BinaryExpr)
	if binary == nil {
		return false
	}
	if binary.Op == token.LAND && op == token.NEQ {
		return comparesError(pass, binary.X, op) || comparesError(pass, binary.Y, op)
	}
	return binary.Op == op && (syntax.IsNil(pass, binary.Y) && assignableToError(pass.TypesInfo.TypeOf(binary.X)) ||
		syntax.IsNil(pass, binary.X) && assignableToError(pass.TypesInfo.TypeOf(binary.Y)))
}

// carriesError reports whether the expression uses a local variable,
// parameter or field whose type implements error: the panic reports a
// failure the function was handed, as in panic(err) or
// panic(fmt.Sprintf("load: %v", err)). Package-level error variables are
// values the package defines, not failures it received.
func carriesError(pass *analysis.Pass, expr ast.Expr) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok {
			v, _ := pass.TypesInfo.Uses[ident].(*types.Var)
			found = found || v != nil && v.Parent() != v.Pkg().Scope() && assignableToError(v.Type())
		}
		return !found
	})
	return found
}

// assignableToError reports whether values of the type are errors.
func assignableToError(t types.Type) bool {
	errorInterface, _ := syntax.ErrorType().Underlying().(*types.Interface)
	return t != nil && types.Implements(t, errorInterface)
}

// recoveredValues returns the variables the body assigns the result of
// recover to, or a type assertion of one of them, as in
// err, ok := r.(error). Panicking with one of them resumes a panic that was
// already under way, after cleaning up, and starts none.
func recoveredValues(pass *analysis.Pass, body *ast.BlockStmt) map[types.Object]bool {
	recovered := map[types.Object]bool{}
	ast.Inspect(body, func(node ast.Node) bool {
		if assign, ok := node.(*ast.AssignStmt); ok && len(assign.Rhs) == 1 && fromRecover(pass, recovered, assign.Rhs[0]) {
			recovered[syntax.IdentObject(pass, assign.Lhs[0])] = true
		}
		return true
	})
	delete(recovered, nil)
	return recovered
}

// fromRecover reports whether the value is a call of recover or a type
// assertion of a recovered variable.
func fromRecover(pass *analysis.Pass, recovered map[types.Object]bool, value ast.Expr) bool {
	switch value := ast.Unparen(value).(type) {
	case *ast.CallExpr:
		return syntax.IsBuiltinCall(pass, value, "recover")
	case *ast.TypeAssertExpr:
		return recovered[syntax.IdentObject(pass, value.X)]
	}
	return false
}

// within reports whether the position lies inside the node.
func within(pos token.Pos, node ast.Node) bool {
	return node.Pos() <= pos && pos < node.End()
}
