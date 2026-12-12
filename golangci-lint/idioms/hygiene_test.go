package idioms_test

import (
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	topic "github.com/temporalio/lintx/golangci-lint/idioms"
	"github.com/temporalio/lintx/internal/ruletest"
)

type hygieneSuite struct {
	parallelsuite.Suite[*hygieneSuite]
}

func TestHygieneRules(t *testing.T) {
	parallelsuite.Run(t, &hygieneSuite{})
}

func (s *hygieneSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnce(t, topic.NewAnalyzers,
		ruletest.Case{Rule: "no-goto", Patterns: []string{"gotos"}},
		ruletest.Case{Rule: "repeated-strings", Patterns: []string{"literals"}},
		ruletest.Case{Rule: "repeated-strings", Settings: `{"minimum": 2}`, Patterns: []string{"repeatedtwo"}},
		ruletest.Case{Rule: "repeated-strings", Settings: `{"minimumLength": 1}`, Patterns: []string{"repeatedshort"}},
	)
}

// hygieneIgnoreErrors is a testing.T that ignores the errors analysistest reports,
// so a test can check the error of an analyzer that fails.
type hygieneIgnoreErrors struct{ *testing.T }

func (*hygieneIgnoreErrors) Errorf(string, ...any) {}

func (s *hygieneSuite) TestBadFlags() {
	for _, flag := range []string{"minimum", "minimumLength"} {
		s.Run(flag, func(s *hygieneSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, topic.NewAnalyzers, `{"`+flag+`": "three"}`, "repeated-strings")
			results := analysistest.Run(&hygieneIgnoreErrors{T: t}, analysistest.TestData(), analyzer, "repeatedtwo")
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "flag repeated_strings."+flag+": ") {
				t.Errorf("results %v, want an error naming the flag", results)
			}
		})
	}
}
