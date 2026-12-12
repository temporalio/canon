package logging_test

import (
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	topic "github.com/temporalio/lintx/golangci-lint/logging"
	"github.com/temporalio/lintx/internal/ruletest"
)

// correctnessRules are the rules covered by the original correctness fixtures.
var correctnessRules = []string{
	"log-key-value",
	"log-key-style",
}

type correctnessSuite struct {
	parallelsuite.Suite[*correctnessSuite]
}

func TestCorrectnessRules(t *testing.T) {
	parallelsuite.Run(t, &correctnessSuite{})
}

// TestRules runs every rule over the testdata package named after it, and
// the log key style rule over one package per configured style. The
// testdata is loaded once for all of them.
func (s *correctnessSuite) TestRules() {
	t := s.T()
	cases := make([]ruletest.Case, 0, len(correctnessRules)+3)
	for _, entry := range correctnessRules {
		cases = append(cases, ruletest.Case{Rule: entry, Patterns: []string{entry}})
	}
	for _, style := range []string{"snake", "camel", "kebab"} {
		cases = append(cases, ruletest.Case{Rule: "log-key-style", Settings: `{"style": "` + style + `"}`, Patterns: []string{"log-key-style-" + style}})
	}
	ruletest.RunCasesOnce(t, topic.NewAnalyzers, cases...)
}

// correctnessIgnoreErrors is a testing.T that ignores the errors analysistest reports,
// so a test can check the error of an analyzer that fails.
type correctnessIgnoreErrors struct{ *testing.T }

func (*correctnessIgnoreErrors) Errorf(string, ...any) {}

func (s *correctnessSuite) TestBadStyle() {
	for name, style := range map[string]string{"unknown style": "pascal", "empty style": ""} {
		s.Run(name, func(s *correctnessSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, topic.NewAnalyzers, `{"style": "`+style+`"}`, "log-key-style")
			results := analysistest.Run(&correctnessIgnoreErrors{T: t}, analysistest.TestData(), analyzer, "log-key-style-snake")
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "flag log_key_style.style: ") {
				t.Errorf("results %v, want an error naming the flag", results)
			}
		})
	}
}
