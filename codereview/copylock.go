package codereview

import (
	"go/ast"
	"go/types"
	"slices"

	"github.com/temporalio/lintx/internal/rule"
	"golang.org/x/tools/go/analysis"
)

// lockFree reports whether copying a value of type t is safe: t is not, and
// does not hold by value, a type that must not be copied.
func lockFree(t types.Type) bool {
	return lockName(t, map[types.Type]bool{}) == ""
}

// lockName returns the name of the uncopyable type t is or holds by value,
// or "" when there is none.
func lockName(t types.Type, seen map[types.Type]bool) string {
	if seen[t] {
		return ""
	}
	seen[t] = true
	if named, ok := types.Unalias(t).(*types.Named); ok && uncopyable(named.Obj()) {
		return named.Obj().Pkg().Path() + dot + named.Obj().Name()
	}
	switch under := t.Underlying().(type) {
	case *types.Struct:
		for field := range under.Fields() {
			if name := lockName(field.Type(), seen); name != "" {
				return name
			}
		}
	case *types.Array:
		return lockName(under.Elem(), seen)
	}
	return ""
}

func uncopyable(object *types.TypeName) bool {
	if object.Pkg() == nil {
		return false
	}
	switch object.Pkg().Path() {
	case syncPackage:
		return slices.Contains([]string{"Cond", "Map", "Mutex", "Once", "Pool", "RWMutex", "WaitGroup"}, object.Name())
	case "sync/atomic":
		return true
	case "strings":
		return object.Name() == "Builder"
	}
	return false
}

func checkCopyLocks(pass *analysis.Pass) {
	inspectSource(pass, copyChecker{pass: pass}.visit)
}

// copyChecker reports the places a lock-holding value is copied.
type copyChecker struct {
	pass *analysis.Pass
}

// report flags expr when its type holds a lock.
func (c copyChecker) report(expr ast.Expr, what string) {
	t := c.pass.TypesInfo.TypeOf(expr)
	if !lockFree(t) {
		c.pass.Reportf(expr.Pos(), "%s copies a value of type %s, which contains %s", what, typeString(c.pass, t), lockName(t, map[types.Type]bool{}))
	}
}

// copied flags expr when it reads an existing variable of a lock-holding
// type.
func (c copyChecker) copied(expr ast.Expr, what string) {
	if copiesVariable(c.pass.TypesInfo, expr) {
		c.report(expr, what)
	}
}

// fields flags each field of a parameter or result list.
func (c copyChecker) fields(list *ast.FieldList, what string) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		c.report(field.Type, what)
	}
}

// visit checks one node for copies.
func (c copyChecker) visit(node ast.Node) bool {
	switch node := node.(type) {
	case *ast.FuncDecl:
		c.fields(node.Recv, "receiver")
	case *ast.FuncType:
		c.fields(node.Params, "parameter")
	case *ast.ReturnStmt:
		for _, value := range node.Results {
			c.copied(value, "return")
		}
	case *ast.AssignStmt:
		for _, value := range node.Rhs {
			c.copied(value, "assignment")
		}
	case *ast.ValueSpec:
		for _, value := range node.Values {
			c.copied(value, "declaration")
		}
	case *ast.CallExpr:
		if !builtinOrConversion(c.pass.TypesInfo, node) {
			for _, arg := range node.Args {
				c.copied(arg, "call")
			}
		}
	case *ast.RangeStmt:
		if node.Value != nil {
			c.report(node.Value, "range value")
		}
	}
	return true
}

// copiesVariable reports whether evaluating expr reads an existing variable,
// field, element or pointer target rather than producing a new value.
func copiesVariable(info *types.Info, expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	if index, ok := expr.(*ast.IndexExpr); ok {
		if _, isMap := info.TypeOf(index.X).Underlying().(*types.Map); isMap {
			return true
		}
	}
	return info.Types[expr].Addressable()
}

// builtinOrConversion reports whether a call is a conversion or calls a
// built-in function, including the unsafe package's Sizeof, Alignof and
// Offsetof, whose operands are never copied at run time.
func builtinOrConversion(info *types.Info, call *ast.CallExpr) bool {
	if info.Types[call.Fun].IsType() {
		return true
	}
	var ident *ast.Ident
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		ident = fun
	case *ast.SelectorExpr:
		ident = fun.Sel
	default:
		return false
	}
	_, builtin := info.Uses[ident].(*types.Builtin)
	return builtin
}

// copyLockRules describes the rules about copying locks.
func copyLockRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: idCopyLock, Source: sourceReview, Class: rule.Bug, Family: "concurrency", Summary: "don't copy a value that contains a mutex, sync.WaitGroup, sync.Cond, strings.Builder or sync/atomic type"}.
				Mirroring(rule.Check("govet", "copylocks")),
			how: "A value contains a lock when its type is one of sync's Cond, Map, Mutex, Once, Pool, RWMutex or WaitGroup, " +
				"strings.Builder or any sync/atomic type, or a struct or array holding one by value. Flags such values as " +
				"parameters and receivers; returned, assigned or declared from an addressable expression or map element; passed to " +
				"a call other than a conversion or a built-in function (unsafe.Sizeof, Alignof and Offsetof are built-ins); " +
				"or used as a range value. Every copy is flagged, used or not. A result type is not a copy in itself: " +
				"returning a new value, such as a constructor's composite literal, copies nothing, as vet's copylocks " +
				"also holds, so only a return of an existing variable, field, element or pointer target is flagged.",
			run: checkCopyLocks,
		},
	}
}
