package testsyntax

import (
	"go/types"
)

// IsMethod reports whether the object is a method.
func IsMethod(object types.Object) bool {
	function, ok := object.(*types.Func)
	return ok && function.Signature().Recv() != nil
}
