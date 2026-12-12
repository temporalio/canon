package testsyntax

import (
	"golang.org/x/tools/go/analysis"
)

// The sources the rules come from: Temporal's own conventions, written
// down in documents that are not public.
// ConventionSource cites them.
const ConventionSource = "Temporal convention"

// Check inspects one package.
type Check func(pass *analysis.Pass)
