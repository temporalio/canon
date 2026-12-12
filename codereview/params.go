package codereview

import (
	"github.com/temporalio/lintx/internal/rule"
	"go/ast"
	"go/token"
	"go/types"
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// smallValue reports whether t is one of the fixed-size values Code Review
// Comments names: a basic type, such as string, or an interface, such as
// io.Reader. Structs are left out: the advice "does not apply to large
// structs, or even small structs that might grow", and whether a struct
// might grow is not in the code. A type parameter, whose underlying type is
// its constraint, is not an interface value.
func smallValue(t types.Type) bool {
	if _, ok := t.(*types.TypeParam); ok {
		return false
	}
	switch under := t.Underlying().(type) {
	case *types.Basic:
		return under.Info()&(types.IsBoolean|types.IsNumeric|types.IsString) != 0
	case *types.Interface:
		return true
	}
	return false
}

// baseIdent returns the variable at the root of an expression like
// x.f[i].g, *x or x, or nil.
func baseIdent(expr ast.Expr) *ast.Ident {
	for {
		switch current := ast.Unparen(expr).(type) {
		case *ast.Ident:
			return current
		case *ast.SelectorExpr:
			expr = current.X
		case *ast.IndexExpr:
			expr = current.X
		case *ast.StarExpr:
			expr = current.X
		default:
			return nil
		}
	}
}

// writtenIdents returns the identifiers at the root of every expression the
// body assigns to, increments, ranges into or takes the address of.
func writtenIdents(body *ast.BlockStmt) map[*ast.Ident]bool {
	written := map[*ast.Ident]bool{}
	mark := func(exprs ...ast.Expr) {
		for _, expr := range exprs {
			if ident := baseIdent(expr); ident != nil {
				written[ident] = true
			}
		}
	}
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			mark(node.Lhs...)
		case *ast.IncDecStmt:
			mark(node.X)
		case *ast.UnaryExpr:
			if node.Op == token.AND {
				mark(node.X)
			}
		case *ast.RangeStmt:
			if node.Key != nil {
				mark(node.Key)
			}
			if node.Value != nil {
				mark(node.Value)
			}
		}
		return true
	})
	return written
}

func parentsOf(body *ast.BlockStmt) map[ast.Node]ast.Node {
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(body, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			parents[node] = stack[len(stack)-1]
		}
		stack = append(stack, node)
		return true
	})
	return parents
}

// onlyRead reports whether the body uses the pointer parameter, and uses it
// only to read the value it points to.
func onlyRead(info *types.Info, body *ast.BlockStmt, param *types.Var) bool {
	written := writtenIdents(body)
	parents := parentsOf(body)
	used := false
	for ident, object := range info.Uses {
		if object != param {
			continue
		}
		used = true
		if written[ident] {
			return false
		}
		if _, deref := parents[ident].(*ast.StarExpr); !deref {
			return false
		}
	}
	return used
}

func checkSmallPointers(pass *analysis.Pass) {
	values := funcValues(pass)
	deferred := deferredAddresses(pass)
	index := sync.OnceValue(func() methodIndex { return newMethodIndex(pass) })
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, decl := range file.Decls {
			function, ok := decl.(*ast.FuncDecl)
			if !ok || function.Body == nil || values[pass.TypesInfo.Defs[function.Name]] {
				continue
			}
			for _, name := range readOnlyPointers(pass.TypesInfo, function, deferred[pass.TypesInfo.Defs[function.Name]]) {
				if fixedSignature(pass.TypesInfo, function, index) {
					break
				}
				pointer, _ := pass.TypesInfo.Defs[name].Type().(*types.Pointer)
				pass.Reportf(name.Pos(), "parameter %s points to the small value %s and is only read; pass it by value", name.Name, typeString(pass, pointer.Elem()))
			}
		}
	}
}

// readOnlyPointers returns the parameters of a function that point to a
// small value and that the body uses only to read it, leaving out those at
// the positions in deferred.
func readOnlyPointers(info *types.Info, function *ast.FuncDecl, deferred map[int]bool) []*ast.Ident {
	var found []*ast.Ident
	position := 0
	for _, field := range function.Type.Params.List {
		for _, name := range field.Names {
			param, _ := info.Defs[name].(*types.Var)
			pointer, ok := types.Unalias(param.Type()).(*types.Pointer)
			if ok && !deferred[position] && smallValue(pointer.Elem()) && onlyRead(info, function.Body, param) {
				found = append(found, name)
			}
			position++
		}
	}
	return found
}

// deferredAddresses returns, for each function a defer statement calls, the
// positions of the parameters to which one of those calls passes an address,
// as in defer recordResult(&err). Arguments to a deferred call are
// evaluated when the defer statement runs, so the pointer is how the call
// sees the value the variable holds when the function returns, such as a
// named result set by a later return: it is not there to save bytes.
func deferredAddresses(pass *analysis.Pass) map[types.Object]map[int]bool {
	deferred := map[types.Object]map[int]bool{}
	inspectSource(pass, func(node ast.Node) bool {
		statement, ok := node.(*ast.DeferStmt)
		if !ok {
			return true
		}
		function := calledFunc(pass.TypesInfo, statement.Call)
		if function == nil {
			return true
		}
		for position, arg := range statement.Call.Args {
			if unary, ok := ast.Unparen(arg).(*ast.UnaryExpr); ok && unary.Op == token.AND {
				if deferred[function] == nil {
					deferred[function] = map[int]bool{}
				}
				deferred[function][position] = true
			}
		}
		return true
	})
	return deferred
}

// fixedSignature reports whether a method implements an interface that
// declares a method of the same name, which fixes its signature.
func fixedSignature(info *types.Info, function *ast.FuncDecl, index func() methodIndex) bool {
	method, _ := info.Defs[function.Name].(*types.Func)
	return function.Recv != nil && index().all.implementsInterface(method)
}

// paramRules describes the rules about parameters.
func paramRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: idSmallPointer, Source: sourceReview, Class: rule.Style, Family: "api", Summary: "don't pass pointers to small values to save bytes"},
			how: "Flags a parameter that points to a boolean, numeric or string type or to an interface, the fixed-size " +
				"values Code Review Comments names (*string, *io.Reader), when the function uses it and only reads through " +
				"it: it never writes through it, compares it with nil, calls a method on it, or passes it on. Pointers to " +
				"structs are not flagged, however small, since the advice does not apply to \"small structs that might " +
				"grow\". Nor is a parameter to which a defer statement in the package passes an address, as in " +
				"`defer recordResult(&err)`: the pointer lets the deferred call see the value the variable holds when " +
				"the function returns, not save bytes. Functions whose signature is fixed elsewhere are not checked: methods that " +
				"implement an interface declaring a method of the same name, in the package or any package it imports, " +
				"and functions and methods used as values rather than only called.",
			run: checkSmallPointers,
		},
	}
}
