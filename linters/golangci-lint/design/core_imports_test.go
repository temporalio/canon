package design

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
)

type coreImportsSuite struct {
	parallelsuite.Suite[*coreImportsSuite]
}

func TestCoreImports(t *testing.T) {
	parallelsuite.Run(t, &coreImportsSuite{})
}

func (s *coreImportsSuite) TestBoundaries() {
	pkgs := ruletest.LoadModule(s.T(), filepath.Join(analysistest.TestData(), "coreimports"))
	for _, test := range []struct {
		name     string
		settings string
		paths    []string
	}{
		{
			name:  "production core only",
			paths: []string{"feature/internal/domain/orders", "feature/internal/domainish"},
		},
		{
			name:     "allowed import prefix",
			settings: `{"core-allowed-imports":["shared"]}`,
			paths:    []string{"internal/domain/pricing"},
		},
		{
			name:     "custom directory",
			settings: `{"core-dirs":["component/logic"]}`,
			paths:    []string{"feature/component/logic"},
		},
	} {
		s.Run(test.name, func(s *coreImportsSuite) {
			analyzer := ruletest.Analyzer(s.T(), newAnalyzers, test.settings, coreImportsID)
			paths := make([]string, 0, len(test.paths))
			for _, path := range test.paths {
				paths = append(paths, "example.org/project/"+path)
			}
			ruletest.Run(s.T(), pkgs, analyzer, paths...)
		})
	}
}
