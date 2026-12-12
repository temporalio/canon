package cheney

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// variadicDetail explains what the variadic parameters rule flags.
const variadicDetail = "Flags a function or method whose last parameter is a non-variadic slice (other than []byte) when every call of it passes a slice literal for it. " +
	"Only functions whose every call the package can see are checked: those of package main, unexported functions, and unexported methods whose name no interface the package can name has. " +
	"Calls in tests count: a package whose directory has test files of the same package is checked only in its test " +
	"variant, which sees their calls. A function that is also used as a value, not called, is not flagged: its calls " +
	"cannot all be seen. " +
	"Exported functions are not flagged: their callers in other packages, which may pass a slice they already hold, are not visible."

// lengthOnlyArgs is the number of arguments of make([]E, n): the type and
// the length, without a capacity.
const lengthOnlyArgs = 2

// earlyReturnDetail explains what the return early rule flags.
const earlyReturnDetail = "Flags an if with an else block that ends in return, break, continue, goto or panic when " +
	"the if block does not, unless the if is the else if of a chain: its else is the default of a dispatch, and " +
	"inverting one condition of the chain does not give a guard clause. " +
	"Also flags an if without else or init whose only statement is another such if, when the inner if's block ends in " +
	"return, break, continue, goto or panic, so that combining the conditions gives a guard clause, or when the " +
	"outer if is the last statement of a function's or a loop's body, so that a return or continue gives one. " +
	"Cheney's remedy for nesting is the guard clause; a nested if in the middle of a body that neither exits nor could exit early has none, and is not flagged."

// zeroValueDetail explains what the useful zero value rule flags.
const zeroValueDetail = "Flags an exported New<T> function with no parameters that returns T or *T for an exported struct type T of the same package. " +
	"A constructor whose body is only return T{}, return &T{} or return new(T) is not flagged: it returns the zero " +
	"value, so the zero value is already what it provides, which is what the proverb asks for. " +
	"Nor is one that returns a literal of T whose every field value cannot be told apart from the field's zero value: " +
	"nil, a zero constant, an empty struct or array literal, any value of a type that holds no state (a struct " +
	"without fields, or an array of length zero or of such values), " +
	"or an empty slice, make([]E, 0) or []E{}, in an unexported field that the package only ranges over, indexes, " +
	"passes to len, cap or copy, appends from, appends to and stores back, or assigns: such uses treat a nil slice " +
	"as an empty one, so the zero value already behaves as the constructed one. " +
	"Nor is a constructor that returns T itself, not a pointer, when T has a pointer, map or channel field and no " +
	"pointer-receiver methods: T is used as a copy, and copies of a zero value cannot share state that one of them " +
	"creates lazily, so only the constructor can make every copy share it. " +
	"Nor is a constructor of a T whose zero value is not useful, the constructors constructor-required asks " +
	"for: code of the package uses a field of T, or of a struct of the package T holds by value, in a way that fails " +
	"while it is nil (writing to a map, using a channel, calling a function, reaching through a pointer or " +
	"interface, including an embedded one, or asserting the type of what an atomic.Value loads), and never compares " +
	"that field with nil, as lazy initialisation does, unless T's doc comment declares its zero value valid, usable, " +
	"ready or useful. " +
	"Such a T needs what its constructor makes, so its zero value cannot be made useful without restructuring it; a " +
	"constructor that only sets values, such as a default number or a non-nil empty slice whose nil-ness the package " +
	"or its importers can observe, is flagged."

// noNilArgsDetail explains what idNoNilArgs flags.
const noNilArgsDetail = "Flags, in non-test files, calls to functions declared in the package that pass a literal nil for a " +
	"parameter the function gives a meaning when nil: it compares the parameter with nil, or passes it on to a " +
	"function of the package that does. " +
	"A nil the function only uses, as it uses a nil map or slice as an empty one or passes it through, has no meaning of its own and is not flagged. " +
	"Parameters of type error, variadic arguments, calls that spread a slice with ... and calls of functions whose " +
	"body the package does not have (interface methods, function values) are not checked."

// narrowParamsDetail explains what idNarrowParams flags.
const narrowParamsDetail = "Flags parameters of type *os.File, *bytes.Buffer, *bytes.Reader, *strings.Builder, *strings.Reader, " +
	"*bufio.Reader or *bufio.Writer that are only used by calling Read, Write, WriteString or Close, or by passing " +
	"them where an interface is expected. " +
	"A *bytes.Buffer or *strings.Builder is not flagged when the function discards the error of a write to it (a " +
	"Write or WriteString call, or a call it is passed to, such as fmt.Fprintf, used as a statement or assigned " +
	"only to _): " +
	"writes to these in-memory buffers never fail, and the code relies on it; accepting io.Writer would leave those errors unhandled, which Cheney's error guidance rules out."

func apiRules() []entry {
	return []entry{
		{
			info:   rule.Info{ID: idEarlyReturn, Source: source, Class: rule.Style, Family: "idioms", Summary: "return early: guard clauses, not nested ifs"}.Mirroring(rule.Check(rule.Revive, "early-return")),
			detail: earlyReturnDetail,
			check:  checkEarlyReturn,
		},
		{
			info:   rule.Info{ID: idNoNilArgs, Source: source, Class: rule.Design, Family: "api", Summary: "don't take nil as a meaningful argument"},
			detail: noNilArgsDetail,
			check:  checkNilArgs,
		},
		{
			info:   rule.Info{ID: idVariadic, Source: source, Class: rule.Style, Family: "api", Summary: "prefer variadic ...T over []T parameters when callers usually pass a few items"},
			detail: variadicDetail,
			check:  checkVariadic,
		},
		{
			info:   rule.Info{ID: idNarrowParams, Source: source, Class: rule.Design, Family: "api", Summary: "functions require only the behaviour they use: accept the narrowest interface"},
			detail: narrowParamsDetail,
			check:  checkNarrowParams,
		},
		{
			info:   rule.Info{ID: idUsefulZeroValue, Source: source, Class: rule.Design, Family: "api", Summary: "make the zero value useful"},
			detail: zeroValueDetail,
			check:  checkZeroValue,
		},
	}
}

// exits reports whether a block ends in return, break, continue, goto or a
// call to panic.
func exits(pass *analysis.Pass, body *ast.BlockStmt) bool {
	if len(body.List) == 0 {
		return false
	}
	switch last := body.List[len(body.List)-1].(type) {
	case *ast.ReturnStmt, *ast.BranchStmt:
		return true
	case *ast.ExprStmt:
		call, ok := last.X.(*ast.CallExpr)
		return ok && callsPanic(pass, call)
	}
	return false
}

// loneIf reports whether an if statement has no init and no else.
func loneIf(statement *ast.IfStmt) bool {
	return statement.Init == nil && statement.Else == nil
}

func checkEarlyReturn(pass *analysis.Pass) {
	for _, file := range syntax.Handwritten(pass.Files) {
		walk(file, func(node ast.Node, parents []ast.Node) {
			statement, ok := node.(*ast.IfStmt)
			if !ok {
				return
			}
			parent := parents[len(parents)-1]
			if elseBlock, ok := statement.Else.(*ast.BlockStmt); ok && exits(pass, elseBlock) && !exits(pass, statement.Body) && !isElseIf(statement, parent) {
				pass.Reportf(statement.Pos(), "the else branch exits; invert the condition and return early")
			}
			if !loneIf(statement) || len(statement.Body.List) != 1 {
				return
			}
			if inner, ok := statement.Body.List[0].(*ast.IfStmt); ok && loneIf(inner) && (exits(pass, inner.Body) || endsBody(statement, parents)) {
				pass.Reportf(inner.Pos(), "nested if; use a guard clause or combine the conditions")
			}
		})
	}
}

// isElseIf reports whether an if statement is the else if of its parent.
func isElseIf(statement *ast.IfStmt, parent ast.Node) bool {
	outer, ok := parent.(*ast.IfStmt)
	return ok && outer.Else == statement
}

// endsBody reports whether a statement is the last of a function's or a
// loop's body, where a return or continue can leave early.
func endsBody(statement ast.Stmt, parents []ast.Node) bool {
	block, ok := parents[len(parents)-1].(*ast.BlockStmt)
	if !ok || block.List[len(block.List)-1] != statement {
		return false
	}
	switch owner := parents[:len(parents)-1]; owner[len(owner)-1].(type) {
	case *ast.FuncDecl, *ast.FuncLit, *ast.ForStmt, *ast.RangeStmt:
		return true
	}
	return false
}

// paramType returns the type of the parameter an argument at index fills.
func paramType(signature *types.Signature, index int) types.Type {
	params := signature.Params()
	last := params.Len() - 1
	if slice, ok := params.At(last).Type().(*types.Slice); ok && signature.Variadic() && index >= last {
		return slice.Elem()
	}
	return params.At(index).Type()
}

// funcDecls indexes the package's hand-written function and method
// declarations by the objects they declare.
func funcDecls(pass *analysis.Pass) map[types.Object]*ast.FuncDecl {
	decls := map[types.Object]*ast.FuncDecl{}
	for _, decl := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		decls[pass.TypesInfo.Defs[decl.Name]] = decl
	}
	return decls
}

func checkNilArgs(pass *analysis.Pass) {
	decls := funcDecls(pass)
	inspect(syntax.Production(pass.Fset, pass.Files), func(node ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return
		}
		fn := callee(pass, call)
		decl, declared := decls[fn]
		if !declared || call.Ellipsis.IsValid() {
			return
		}
		params := fn.Signature().Params()
		for index, arg := range call.Args {
			if fn.Signature().Variadic() && index >= params.Len()-1 || !pass.TypesInfo.Types[arg].IsNil() {
				continue
			}
			param := params.At(index)
			if !types.Identical(param.Type(), errorType()) && nilMeaningful(pass, decls, param, decl, map[*ast.FuncDecl]bool{}) {
				pass.Reportf(arg.Pos(), "nil passed to %s, which gives nil a meaning; make the API not need it", fn.Name())
			}
		}
	})
}

// nilMeaningful reports whether a function gives its parameter param a
// meaning when it is nil: it compares param with nil, or passes param on
// to a function of the package that does. A function that only uses the
// parameter, as it uses a nil map or slice as an empty one, gives nil no
// meaning of its own.
func nilMeaningful(pass *analysis.Pass, decls map[types.Object]*ast.FuncDecl, param types.Object, decl *ast.FuncDecl, visited map[*ast.FuncDecl]bool) bool {
	visited[decl] = true
	found := false
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.BinaryExpr:
			found = found || (node.Op == token.EQL || node.Op == token.NEQ) && nilComparison(pass, node, param)
		case *ast.CallExpr:
			found = found || passesNilOn(pass, decls, param, node, visited)
		}
		return !found
	})
	return found
}

// nilComparison reports whether a comparison compares param itself with
// nil.
func nilComparison(pass *analysis.Pass, binary *ast.BinaryExpr, param types.Object) bool {
	return isUse(pass, binary.X, param) && pass.TypesInfo.Types[binary.Y].IsNil() || isUse(pass, binary.Y, param) && pass.TypesInfo.Types[binary.X].IsNil()
}

// isUse reports whether expr is an identifier that refers to obj.
func isUse(pass *analysis.Pass, expr ast.Expr, obj types.Object) bool {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && pass.TypesInfo.Uses[ident] == obj
}

// passesNilOn reports whether a call passes param itself to a function of
// the package that gives the matching parameter a meaning when it is nil.
func passesNilOn(pass *analysis.Pass, decls map[types.Object]*ast.FuncDecl, param types.Object, call *ast.CallExpr, visited map[*ast.FuncDecl]bool) bool {
	target, ok := decls[callee(pass, call)]
	if !ok || visited[target] {
		return false
	}
	params := signatureOf(pass.TypesInfo.Defs[target.Name]).Params()
	for index, arg := range call.Args {
		if index < params.Len() && isUse(pass, arg, param) && nilMeaningful(pass, decls, params.At(index), target, visited) {
			return true
		}
	}
	return false
}

// sliceTail reports whether a declaration's last parameter is a slice other
// than []byte and not variadic.
func sliceTail(pass *analysis.Pass, decl *ast.FuncDecl) bool {
	signature := signatureOf(pass.TypesInfo.Defs[decl.Name])
	params := signature.Params()
	if params.Len() == 0 || signature.Variadic() {
		return false
	}
	slice, ok := params.At(params.Len() - 1).Type().Underlying().(*types.Slice)
	return ok && !types.Identical(slice.Elem(), types.Typ[types.Byte])
}

// literalTails counts the calls of the function obj in the package, how
// many of them pass a composite literal as the last argument, and how many
// times the package refers to obj at all.
func literalTails(pass *analysis.Pass, obj types.Object) (int, int, int) {
	calls, literals, refs := 0, 0, 0
	inspect(syntax.Handwritten(pass.Files), func(node ast.Node) {
		switch node := node.(type) {
		case *ast.Ident:
			if pass.TypesInfo.Uses[node] == obj {
				refs++
			}
		case *ast.CallExpr:
			if callee(pass, node) != obj {
				return
			}
			calls++
			if _, ok := node.Args[len(node.Args)-1].(*ast.CompositeLit); ok {
				literals++
			}
		}
	})
	return calls, literals, refs
}

// callsVisible reports whether every call of a declared function is in its
// package: package main cannot be imported, an unexported function cannot
// be named elsewhere, and an unexported method cannot be either, unless an
// interface the package can name has a method of that name, through which
// it could be called.
func callsVisible(pass *analysis.Pass, decl *ast.FuncDecl, index map[string][]*types.Interface) bool {
	if pass.Pkg.Name() == mainPackage {
		return true
	}
	return !decl.Name.IsExported() && (decl.Recv == nil || len(index[decl.Name.Name]) == 0)
}

func checkVariadic(pass *analysis.Pass) {
	if testedElsewhere(pass) {
		return
	}
	index := interfaceMethods(pass.Pkg)
	for _, decl := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		if !callsVisible(pass, decl, index) || !sliceTail(pass, decl) {
			continue
		}
		calls, literals, refs := literalTails(pass, pass.TypesInfo.Defs[decl.Name])
		if calls > 0 && calls == literals && calls == refs {
			pass.Reportf(decl.Name.Pos(), "every call of %s passes a slice literal; make the last parameter variadic", decl.Name.Name)
		}
	}
}

// testedElsewhere reports whether this pass sees a package without its test
// files while its directory has test files in the same package: the test
// variant of the package sees every call, so only it is checked.
func testedElsewhere(pass *analysis.Pass) bool {
	for _, file := range pass.Files {
		if syntax.IsTest(pass.Fset, file) {
			return false
		}
	}
	dir := filepath.Dir(pass.Fset.Position(pass.Files[0].Pos()).Filename)
	// A directory that cannot be read lists nothing, and is not tested
	// elsewhere.
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), testFileSuffix) {
			continue
		}
		clause, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, entry.Name()), nil, parser.PackageClauseOnly)
		if err == nil && clause.Name.Name == pass.Pkg.Name() {
			return true
		}
	}
	return false
}

// concreteIO are the concrete types whose parameters usually only need an
// io interface.
func concreteIO() []string {
	return []string{"*os.File", bytesBuffer, "*bytes.Reader", stringsBuilder, "*strings.Reader", "*bufio.Reader", "*bufio.Writer"}
}

// ioMethods are the methods an io interface provides.
func ioMethods() []string {
	return []string{"Read", writeMethod, "WriteString", "Close"}
}

// narrowUse reports whether a use of a parameter needs only an interface:
// it calls an io method, or passes the parameter where an interface is
// expected.
func narrowUse(pass *analysis.Pass, name *ast.Ident, parents []ast.Node) bool {
	parent := parents[len(parents)-1]
	if sel, ok := parent.(*ast.SelectorExpr); ok {
		return slices.Contains(ioMethods(), sel.Sel.Name)
	}
	call, ok := parent.(*ast.CallExpr)
	if !ok {
		return false
	}
	signature, ok := pass.TypesInfo.TypeOf(call.Fun).(*types.Signature)
	if !ok {
		return false
	}
	index := slices.Index(call.Args, ast.Expr(name))
	return index >= 0 && types.IsInterface(paramType(signature, index))
}

func checkNarrowParams(pass *analysis.Pass) {
	for _, decl := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		for _, field := range decl.Type.Params.List {
			typeName := types.TypeString(pass.TypesInfo.TypeOf(field.Type), nil)
			if !slices.Contains(concreteIO(), typeName) {
				continue
			}
			for _, name := range field.Names {
				reportNarrowable(pass, decl, name, typeName)
			}
		}
	}
}

// The in-memory buffers, as types.TypeString prints them.
const (
	bytesBuffer    = "*bytes.Buffer"
	stringsBuilder = "*strings.Builder"
)

// infallibleWriters are the concrete types whose writes never fail.
func infallibleWriters() []string {
	return []string{bytesBuffer, stringsBuilder}
}

// dropsWriteError reports whether a use of a parameter writes to it, by
// calling its Write or WriteString method or by passing it to a call, and
// discards the error the call returns.
func dropsWriteError(pass *analysis.Pass, parents []ast.Node) bool {
	depth := len(parents) - 1
	if sel, ok := parents[depth].(*ast.SelectorExpr); ok {
		if sel.Sel.Name != writeMethod && sel.Sel.Name != "WriteString" {
			return false
		}
		depth--
	}
	call, ok := parents[depth].(*ast.CallExpr)
	if !ok || !returnsError(pass, call) {
		return false
	}
	switch statement := parents[depth-1].(type) {
	case *ast.ExprStmt:
		return true
	case *ast.AssignStmt:
		return !slices.ContainsFunc(statement.Lhs, func(lhs ast.Expr) bool {
			ident, isIdent := lhs.(*ast.Ident)
			return !isIdent || ident.Name != blank
		})
	}
	return false
}

// returnsError reports whether a call's last result is an error.
func returnsError(pass *analysis.Pass, call *ast.CallExpr) bool {
	result := pass.TypesInfo.TypeOf(call)
	if tuple, ok := result.(*types.Tuple); ok {
		if tuple.Len() == 0 {
			return false
		}
		result = tuple.At(tuple.Len() - 1).Type()
	}
	return isError(result)
}

func reportNarrowable(pass *analysis.Pass, decl *ast.FuncDecl, name *ast.Ident, typeName string) {
	param := pass.TypesInfo.Defs[name]
	uses, narrow, dropped := 0, 0, false
	walk(decl.Body, func(node ast.Node, parents []ast.Node) {
		ident, ok := node.(*ast.Ident)
		if !ok || pass.TypesInfo.Uses[ident] != param {
			return
		}
		uses++
		if narrowUse(pass, ident, parents) {
			narrow++
			dropped = dropped || dropsWriteError(pass, parents)
		}
	})
	if dropped && slices.Contains(infallibleWriters(), typeName) {
		return
	}
	if uses > 0 && uses == narrow {
		pass.Reportf(name.Pos(), "%s is a %s but only used through an interface; accept the interface", name.Name, typeName)
	}
}

// constructedStruct returns the exported struct type of the same package
// that a New<T> declaration returns, and whether there is one.
func constructedStruct(pass *analysis.Pass, decl *ast.FuncDecl) (*types.Named, *types.Struct, bool) {
	if decl.Type.Results.NumFields() == 0 {
		return nil, nil, false
	}
	named, ok := deref(pass.TypesInfo.TypeOf(decl.Type.Results.List[0].Type)).(*types.Named)
	if !ok || named.Obj().Pkg() != pass.Pkg || !named.Obj().Exported() {
		return nil, nil, false
	}
	structure, isStruct := named.Underlying().(*types.Struct)
	return named, structure, isStruct
}

// returnsZero reports whether a function's body only returns a value of
// the struct type it constructs that cannot be told apart from its zero
// value: T{}, &T{} or new(T), or a literal of T whose every field value is
// zero-equivalent. Such a constructor shows that the zero value is already
// what callers get.
func returnsZero(pass *analysis.Pass, decl *ast.FuncDecl, structure *types.Struct) bool {
	if len(decl.Body.List) != 1 {
		return false
	}
	statement, ok := decl.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(statement.Results) != 1 {
		return false
	}
	result := statement.Results[0]
	if unary, ok := result.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		result = unary.X
	}
	switch result := result.(type) {
	case *ast.CompositeLit:
		for index, element := range result.Elts {
			field, value := structure.Field(index), element
			if pair, ok := element.(*ast.KeyValueExpr); ok {
				field, value = fieldNamed(structure, types.ExprString(pair.Key)), pair.Value
			}
			if !zeroEquivalent(pass, field, value) {
				return false
			}
		}
		return true
	case *ast.CallExpr:
		ident, ok := result.Fun.(*ast.Ident)
		// The only builtin that returns a struct or a pointer is new.
		_, builtin := pass.TypesInfo.Uses[ident].(*types.Builtin)
		return ok && builtin
	}
	return false
}

// fieldNamed returns the field of a struct with the given name, which a
// keyed literal of the struct names.
func fieldNamed(structure *types.Struct, name string) *types.Var {
	var named *types.Var
	for field := range structure.Fields() {
		if field.Name() == name {
			named = field
		}
	}
	return named
}

// zeroEquivalent reports whether a value a constructor gives a field cannot
// be told apart from the field's zero value: nil, a zero constant, an empty
// struct or array literal, any value of a type that holds no state (a
// struct without fields, or an array of length zero or of such values),
// or an empty slice, make([]E, 0) or []E{}, in an unexported field that the
// package uses only in ways that treat nil and empty alike.
func zeroEquivalent(pass *analysis.Pass, field *types.Var, value ast.Expr) bool {
	value = ast.Unparen(value)
	typed := pass.TypesInfo.Types[value]
	if typed.IsNil() || isZeroConstant(typed.Value) || stateless(typed.Type) {
		return true
	}
	literal, isLiteral := value.(*ast.CompositeLit)
	switch typed.Type.Underlying().(type) {
	case *types.Struct, *types.Array:
		return isLiteral && len(literal.Elts) == 0
	case *types.Slice:
		return emptySlice(pass, value) && !field.Exported() && nilUnobservable(pass, field)
	}
	return false
}

// stateless reports whether a type has a single value, its zero value: a
// struct whose fields are all stateless, or an array of length zero or of
// stateless elements.
func stateless(typ types.Type) bool {
	switch typ := typ.Underlying().(type) {
	case *types.Struct:
		for field := range typ.Fields() {
			if !stateless(field.Type()) {
				return false
			}
		}
		return true
	case *types.Array:
		return typ.Len() == 0 || stateless(typ.Elem())
	}
	return false
}

// emptySlice reports whether an expression of slice type is make([]E, 0)
// or the literal []E{}.
func emptySlice(pass *analysis.Pass, value ast.Expr) bool {
	switch value := value.(type) {
	case *ast.CompositeLit:
		return len(value.Elts) == 0
	case *ast.CallExpr:
		return isBuiltin(pass, value, "make") && len(value.Args) == lengthOnlyArgs && isZeroConstant(pass.TypesInfo.Types[value.Args[1]].Value)
	}
	return false
}

// isBuiltin reports whether a call is a call of the named builtin.
func isBuiltin(pass *analysis.Pass, call *ast.CallExpr, name string) bool {
	builtin, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Builtin)
	return ok && builtin.Name() == name
}

// nilUnobservable reports whether every use of a slice field in the
// package treats a nil slice and an empty one alike: ranging over it,
// indexing it, passing it to len, cap or copy, appending its elements to
// another slice, appending to it and storing the result back in the field,
// or assigning the field.
func nilUnobservable(pass *analysis.Pass, field *types.Var) bool {
	unobservable := true
	for _, file := range pass.Files {
		walk(file, func(node ast.Node, parents []ast.Node) {
			selector, ok := node.(*ast.SelectorExpr)
			if ok && pass.TypesInfo.Selections[selector] != nil && pass.TypesInfo.Selections[selector].Obj() == field {
				unobservable = unobservable && nilAgnosticUse(pass, field, selector, parents)
			}
		})
	}
	return unobservable
}

// nilAgnosticUse reports whether one use of a slice field treats a nil
// slice and an empty one alike.
func nilAgnosticUse(pass *analysis.Pass, field *types.Var, use *ast.SelectorExpr, parents []ast.Node) bool {
	switch parent := parents[len(parents)-1].(type) {
	case *ast.RangeStmt:
		return parent.X == use
	case *ast.IndexExpr:
		return parent.X == use
	case *ast.AssignStmt:
		return slices.Contains(parent.Lhs, ast.Expr(use))
	case *ast.CallExpr:
		if isBuiltin(pass, parent, "len") || isBuiltin(pass, parent, "cap") || isBuiltin(pass, parent, "copy") {
			return true
		}
		if !isBuiltin(pass, parent, "append") {
			return false
		}
		return parent.Args[0] != use || storedBack(pass, field, parent, parents[:len(parents)-1])
	}
	return false
}

// storedBack reports whether an append call, whose ancestors are parents,
// is the only value of an assignment to the field it appends to.
func storedBack(pass *analysis.Pass, field *types.Var, call *ast.CallExpr, parents []ast.Node) bool {
	assign, ok := parents[len(parents)-1].(*ast.AssignStmt)
	if !ok || len(assign.Lhs) != 1 || assign.Rhs[0] != call {
		return false
	}
	target, ok := assign.Lhs[0].(*ast.SelectorExpr)
	return ok && pass.TypesInfo.Selections[target] != nil && pass.TypesInfo.Selections[target].Obj() == field
}

// sharedByCopies reports whether a constructor returns a value type whose
// copies share state: it returns T itself, not a pointer, T has a pointer,
// map or channel field, and no method of T has a pointer receiver, so T is
// only ever used as a copy. Copies of the zero value cannot share state
// that one of them creates lazily, so only a constructor can give every
// copy the same state.
func sharedByCopies(pass *analysis.Pass, decl *ast.FuncDecl, named *types.Named, structure *types.Struct) bool {
	if _, pointer := pass.TypesInfo.TypeOf(decl.Type.Results.List[0].Type).(*types.Pointer); pointer {
		return false
	}
	for method := range named.Methods() {
		if _, pointer := method.Signature().Recv().Type().(*types.Pointer); pointer {
			return false
		}
	}
	for field := range structure.Fields() {
		switch field.Type().Underlying().(type) {
		case *types.Pointer, *types.Map, *types.Chan:
			return true
		}
	}
	return false
}

func checkZeroValue(pass *analysis.Pass) {
	production := syntax.Production(pass.Fset, pass.Files)
	for _, decl := range syntax.FuncDecls(production) {
		if decl.Recv != nil || len(decl.Type.Params.List) > 0 {
			continue
		}
		named, structure, ok := constructedStruct(pass, decl)
		if ok && decl.Name.Name == constructorPrefix+named.Obj().Name() && !returnsZero(pass, decl, structure) && !sharedByCopies(pass, decl, named, structure) &&
			syntax.ZeroValueUseful(pass.TypesInfo, production, named) {
			pass.Reportf(decl.Name.Pos(), "%s takes no arguments; make the zero value of %s useful instead", decl.Name.Name, named.Obj().Name())
		}
	}
}
