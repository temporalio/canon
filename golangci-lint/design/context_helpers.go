package design

import (
	"go/types"

	"github.com/temporalio/lintx/internal/contextsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

func isContext(t types.Type) bool {
	return syntax.HasNamedType(t, contextsyntax.StdContextPath, "Context")
}
