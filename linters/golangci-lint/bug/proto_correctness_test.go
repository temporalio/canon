package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/bug"
)

// correctnessRules are the rules covered by the original correctness fixtures.
var protoCorrectnessRules = []string{
	"proto-equality",
	"proto-copy",
}

type protoCorrectnessSuite struct {
	parallelsuite.Suite[*protoCorrectnessSuite]
}

func TestProtoCorrectnessRules(t *testing.T) {
	parallelsuite.Run(t, &protoCorrectnessSuite{})
}

// TestRules runs every rule over the testdata package named after it. The
// testdata is loaded once for all of them.
func (s *protoCorrectnessSuite) TestRules() {
	t := s.T()
	cases := make([]ruletest.Case, 0, len(protoCorrectnessRules))
	for _, entry := range protoCorrectnessRules {
		cases = append(cases, ruletest.Case{Rule: entry, Patterns: []string{entry}})
	}
	ruletest.RunCasesOnceIn(t, filepath.Join(filepath.Join(analysistest.TestData(), "proto"), "correctness"), bug.NewAnalyzers, cases...)
}
