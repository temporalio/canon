package design

import (
	"golang.org/x/tools/go/analysis"
)

// The sources the rules come from: Temporal's own conventions, written
// down in documents that are not public.
// conventionSource cites them.
const buildConventionSource = "Temporal convention"

// check inspects one package.
type buildCheck func(pass *analysis.Pass)
