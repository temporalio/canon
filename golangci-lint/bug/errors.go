package bug

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/errorsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

// noErrorTextDetail explains what idNoErrorText flags.
const noErrorTextDetail = "Flags, in non-test files, the result of an Error() call on an error used in == or != comparisons, as a " +
	"switch tag, or as an argument to a strings function that searches or compares, or to a regexp Match or Find " +
	"method."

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
	return ok && sel.Sel.Name == errorsyntax.ErrorMethod && syntax.ImplementsBuiltinError(pass.TypesInfo.TypeOf(sel.X))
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
