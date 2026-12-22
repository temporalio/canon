package design

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
)

type coreNoConcurrencySuite struct {
	parallelsuite.Suite[*coreNoConcurrencySuite]
}

func TestCoreNoConcurrency(t *testing.T) {
	parallelsuite.Run(t, &coreNoConcurrencySuite{})
}

func (s *coreNoConcurrencySuite) TestBoundaries() {
	pkgs := ruletest.LoadModule(s.T(), filepath.Join(analysistest.TestData(), "corenoconcurrency"))
	build := func() []*analysis.Analyzer {
		return []*analysis.Analyzer{coreNoConcurrencyRule().Build()}
	}
	s.Run("production core only", func(s *coreNoConcurrencySuite) {
		analyzer := ruletest.Analyzer(s.T(), build, "", coreNoConcurrencyID)
		ruletest.Run(s.T(), pkgs, analyzer,
			"example.org/project/feature/internal/domain",
			"example.org/project/feature/internal/domainish",
		)
	})
	s.Run("custom directory", func(s *coreNoConcurrencySuite) {
		analyzer := ruletest.Analyzer(s.T(), build, `{"core-dirs":["component/logic"]}`, coreNoConcurrencyID)
		ruletest.Run(s.T(), pkgs, analyzer, "example.org/project/feature/component/logic")
	})
}
