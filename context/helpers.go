package context

import (
	"go/types"

	"github.com/temporalio/lintx/internal/syntax"
)

// Names of the packages and identifiers the rules recognize.
const stdContextPath = "context"

func isContext(t types.Type) bool {
	return syntax.HasNamedType(t, stdContextPath, "Context")
}
