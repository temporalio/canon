package contextsyntax

import (
	"go/ast"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// pebbleSettings names Pebble's packages.
type PebbleSettings struct {
	// Packages are the import paths of Pebble's packages.
	Packages []string `json:"packages"`
}

func DefaultPebble() *PebbleSettings {
	return &PebbleSettings{Packages: []string{"github.com/cockroachdb/pebble", "github.com/cockroachdb/pebble/v2"}}
}

func (p *PebbleSettings) Method(pass *analysis.Pass, call *ast.CallExpr, names ...string) bool {
	callee := syntax.CallObject(pass, call)
	return callee != nil && callee.Pkg() != nil && slices.Contains(p.Packages, callee.Pkg().Path()) &&
		slices.Contains(names, callee.Name())
}
