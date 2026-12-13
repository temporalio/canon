package style

import (
	"golang.org/x/tools/go/analysis"
)

// The sources the rules come from: Temporal's own conventions, written
// down in documents that are not public.
// testConventionSource cites them.
const testConventionSource = "Temporal convention"

// check inspects one package.
type check func(pass *analysis.Pass)
