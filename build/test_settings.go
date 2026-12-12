package build

import (
	"golang.org/x/tools/go/analysis"
)

// The sources the rules come from: Temporal's own conventions, written
// down in documents that are not public.
// conventionSource cites them.
const conventionSource = "Temporal convention"

// check inspects one package.
type check func(pass *analysis.Pass)
