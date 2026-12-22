package design

import (
	"path/filepath"
	"slices"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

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
	s.Run("nested module fact", func(s *coreImportsSuite) {
		const orders = "example.org/project/feature/internal/domain/orders"
		const nested = "example.org/project/dep"
		index := slices.IndexFunc(pkgs, func(pkg *packages.Package) bool { return pkg.ID == orders })
		s.Require().NotEqual(-1, index)
		pkg := pkgs[index]
		dependency := pkg.Imports[nested]
		s.Require().NotNil(dependency)
		analyzer := ruletest.Analyzer(s.T(), newAnalyzers, "", coreImportsID)
		graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, []*packages.Package{pkg}, nil)
		s.Require().NoError(err)
		s.Require().NoError(graph.Roots[0].Err)
		s.Require().Contains(graph.Roots[0].AllPackageFacts(), analysis.PackageFact{
			Package: dependency.Types,
			Fact:    &coreModuleFact{Path: nested},
		})
	})

	for _, test := range []struct {
		name     string
		settings string
		paths    []string
	}{
		{
			name:  "production core only",
			paths: []string{"feature/internal/domain/orders", "feature/internal/domain/values", "feature/internal/domainish"},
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

func (s *coreImportsSuite) TestVendoredDependency() {
	pkgs := ruletest.LoadModule(s.T(), filepath.Join(analysistest.TestData(), "coreimportsvendor"))
	analyzer := ruletest.Analyzer(s.T(), newAnalyzers, "", coreImportsID)
	ruletest.Run(s.T(), pkgs, analyzer, "example.org/vendorfixture/internal/domain")
}

func (s *coreImportsSuite) TestModuleWithoutCore() {
	pkgs := ruletest.LoadModule(s.T(), filepath.Join(analysistest.TestData(), "coreimports", "dep"))
	analyzer := ruletest.Analyzer(s.T(), newAnalyzers, "", coreImportsID)
	ruletest.Run(s.T(), pkgs, analyzer, "example.org/project/dep")
}
