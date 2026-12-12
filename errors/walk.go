package errors

import (
	"go/types"

	"github.com/temporalio/lintx/internal/syntax"
)

// dot separates a package path from a name, and a type name from a method.
const dot = "."

// errorMethodName is the method of the error interface.
const errorMethodName = "Error"

// isError reports whether typ is the predeclared error type.
func isError(typ types.Type) bool {
	return types.Identical(typ, syntax.ErrorType())
}

// implementsError reports whether values of typ are errors.
func implementsError(typ types.Type) bool {
	iface, _ := syntax.ErrorType().Underlying().(*types.Interface)
	return types.Implements(typ, iface)
}
