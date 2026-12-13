package style_test

import (
	"path/filepath"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	lintstyle "github.com/temporalio/canon/linters/golangci-lint/style"
)

// correctnessRules are the rules covered by the original correctness fixtures.
var loggingCorrectnessRules = []string{
	"log-key-style",
}

type loggingCorrectnessSuite struct {
	parallelsuite.Suite[*loggingCorrectnessSuite]
}

func TestLoggingCorrectnessRules(t *testing.T) {
	parallelsuite.Run(t, &loggingCorrectnessSuite{})
}

// TestRules runs every rule over the testdata package named after it, and
// the log key style rule over one package per configured style. The
// testdata is loaded once for all of them.
func (s *loggingCorrectnessSuite) TestRules() {
	t := s.T()
	cases := make([]ruletest.Case, 0, len(loggingCorrectnessRules)+3)
	for _, entry := range loggingCorrectnessRules {
		cases = append(cases, ruletest.Case{Rule: entry, Patterns: []string{entry}})
	}
	for _, style := range []string{"snake", "camel", "kebab"} {
		cases = append(cases, ruletest.Case{Rule: "log-key-style", Settings: `{"style": "` + style + `"}`, Patterns: []string{"log-key-style-" + style}})
	}
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "logging"), lintstyle.NewAnalyzers, cases...)
}

// correctnessIgnoreErrors is a testing.T that ignores the errors analysistest reports,
// so a test can check the error of an analyzer that fails.
type correctnessIgnoreErrors struct{ *testing.T }

func (*correctnessIgnoreErrors) Errorf(string, ...any) {}

func (s *loggingCorrectnessSuite) TestBadStyle() {
	for name, style := range map[string]string{"unknown style": "pascal", "empty style": ""} {
		s.Run(name, func(s *loggingCorrectnessSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, lintstyle.NewAnalyzers, `{"style": "`+style+`"}`, "log-key-style")
			results := analysistest.Run(&correctnessIgnoreErrors{T: t}, filepath.Join(analysistest.TestData(), "logging"), analyzer, "log-key-style-snake")
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "flag log_key_style.style: ") {
				t.Errorf("results %v, want an error naming the flag", results)
			}
		})
	}
}
