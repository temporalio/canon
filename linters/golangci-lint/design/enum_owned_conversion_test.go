package design

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
)

type enumOwnedConversionSuite struct {
	parallelsuite.Suite[*enumOwnedConversionSuite]
}

func TestEnumOwnedConversion(t *testing.T) {
	parallelsuite.Run(t, &enumOwnedConversionSuite{})
}

func (s *enumOwnedConversionSuite) TestBoundaries() {
	pkgs := ruletest.LoadModule(s.T(), filepath.Join(analysistest.TestData(), "enumownedconversion"))
	const module = "example.org/enumfixture"

	s.Run("narrow by default", func(s *enumOwnedConversionSuite) {
		analyzer := ruletest.Analyzer(s.T(), newAnalyzers, "", enumOwnedConversionID)
		ruletest.Run(s.T(), pkgs, analyzer, module+"/caller", module+"/values", module+"/narrow")
	})
	s.Run("wide by configuration", func(s *enumOwnedConversionSuite) {
		analyzer := ruletest.Analyzer(s.T(), newAnalyzers, `{"enum-definition":"wide"}`, enumOwnedConversionID)
		ruletest.Run(s.T(), pkgs, analyzer, module+"/caller", module+"/values", module+"/wide")
	})
}
