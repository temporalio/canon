package logsyntax

import (
	"go/types"
)

// dot separates a package path from a name, and a type name from a method.
const dot = "."

// errorMethod is the method of the error interface.
const errorMethod = "Error"

// isNamed reports whether typ is the named type pkgPath.name.
func isNamed(typ types.Type, qualified string) bool {
	named, ok := types.Unalias(typ).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	return named.Obj().Pkg().Path()+dot+named.Obj().Name() == qualified
}
