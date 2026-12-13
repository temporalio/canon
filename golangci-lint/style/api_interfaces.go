package style

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/apisyntax"
)

func checkUnusedInterfaces(pass *analysis.Pass) {
	for _, fact := range apisyntax.InterfaceReport(pass) {
		if !fact.Object.Exported() && fact.Uses == 0 {
			pass.Reportf(fact.Pos, "interface %s is never used; define an interface when something needs it", fact.Object.Name())
		}
	}
}
