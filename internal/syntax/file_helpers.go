package syntax

import (
	"go/ast"
	"go/token"
	"go/types"
)

// HasNamedElementType reports whether t, after removing aliases and pointers, is the
// named type name declared in the package with path packagePath.
func HasNamedElementType(t types.Type, packagePath, name string) bool {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	object := named.Obj()
	return object.Name() == name && object.Pkg() != nil && object.Pkg().Path() == packagePath
}

// InspectFunction walks node like ast.Inspect but does not enter function
// literals, whose bodies run at another time.
func InspectFunction(node ast.Node, visit func(ast.Node) bool) {
	ast.Inspect(node, func(child ast.Node) bool {
		if _, ok := child.(*ast.FuncLit); ok && child != node {
			return false
		}
		return visit(child)
	})
}

// Text is a comment or the value of a string literal.
type Text struct {
	Pos   token.Pos
	Value string
}
