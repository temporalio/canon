package design

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
)

type coreNoContextSuite struct {
	parallelsuite.Suite[*coreNoContextSuite]
}

func TestCoreNoContext(t *testing.T) {
	parallelsuite.Run(t, &coreNoContextSuite{})
}

func (s *coreNoContextSuite) TestBoundaries() {
	pkgs := ruletest.LoadModule(s.T(), filepath.Join(analysistest.TestData(), "corenocontext"))
	build := func() []*analysis.Analyzer {
		return []*analysis.Analyzer{coreNoContextRule().Build()}
	}
	s.Run("production core only", func(s *coreNoContextSuite) {
		analyzer := ruletest.Analyzer(s.T(), build, "", coreNoContextID)
		ruletest.Run(s.T(), pkgs, analyzer,
			"example.org/project/feature/internal/domain",
			"example.org/project/feature/internal/domainish",
			"example.org/project/feature/internal/domain/forward",
		)
	})
	s.Run("custom directory", func(s *coreNoContextSuite) {
		analyzer := ruletest.Analyzer(s.T(), build, `{"core-dirs":["component/logic"]}`, coreNoContextID)
		ruletest.Run(s.T(), pkgs, analyzer, "example.org/project/feature/component/logic")
	})
	s.Run("signature only disabled explicitly", func(s *coreNoContextSuite) {
		analyzer := ruletest.Analyzer(s.T(), build, `{"allow-context-parameters":false}`, coreNoContextID)
		ruletest.Run(s.T(), pkgs, analyzer, "example.org/project/feature/internal/domain")
	})
	s.Run("signature only", func(s *coreNoContextSuite) {
		analyzer := ruletest.Analyzer(s.T(), build, `{"allow-context-parameters":true}`, coreNoContextID)
		ruletest.Run(s.T(), pkgs, analyzer,
			"example.org/project/feature/internal/domain/signatures",
			"example.org/project/feature/internal/domain/consume",
		)
	})
	s.Run("signature only in a custom directory", func(s *coreNoContextSuite) {
		analyzer := ruletest.Analyzer(s.T(), build, `{"core-dirs":["component/logic"],"allow-context-parameters":true}`, coreNoContextID)
		ruletest.Run(s.T(), pkgs, analyzer, "example.org/project/feature/component/logic/forward")
	})
}
