package design

import (
	"go/types"

	"github.com/temporalio/canon/internal/contextsyntax"
	"github.com/temporalio/canon/internal/syntax"
)

func isContext(t types.Type) bool {
	return syntax.HasNamedType(t, contextsyntax.StdContextPath, "Context")
}
