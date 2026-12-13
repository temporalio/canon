package style

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/syntax"
	"github.com/temporalio/canon/internal/testsyntax"
)

type assertionLibrarySettings struct {
	// Forbidden lists the import path prefixes of assertion libraries other
	// than testify.
	Forbidden []string `json:"forbidden"`
}

func assertionLibraryRule() syntax.Definition {
	info := rule.Info{
		ID: "testify-assertions-only", Family: "testify", Class: rule.Style,
		Source:  testsyntax.ConventionSource,
		Summary: "assertions use testify/require and testify/assert only",
	}
	doc := `In test files and test_dep files, flags imports of other assertion
libraries. Plain testing package checks are allowed. The "forbidden"
setting lists import path prefixes.`
	defaults := assertionLibrarySettings{Forbidden: []string{
		"gotest.tools",
		"github.com/onsi/gomega",
		"github.com/matryer/is",
		"gopkg.in/check.v1",
		"github.com/smartystreets/goconvey",
		"github.com/smarty/assertions",
		"github.com/frankban/quicktest",
		"github.com/alecthomas/assert",
		"github.com/go-playground/assert",
		"github.com/franela/goblin",
	}}
	return syntax.SimpleRule(info, doc, defaults, func(config assertionLibrarySettings) testsyntax.Check {
		return func(pass *analysis.Pass) {
			for _, source := range testsyntax.SourceFiles(pass) {
				if !source.TestCode() {
					continue
				}
				for _, spec := range source.File.Imports {
					if path := testsyntax.ImportPath(spec); testsyntax.HasPathPrefix(path, config.Forbidden) {
						pass.Reportf(spec.Pos(), "assert with testify/require or testify/assert, not %s", path)
					}
				}
			}
		}
	})
}
