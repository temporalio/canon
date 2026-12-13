package style_test

import (
	"path/filepath"
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

type idiomsHygieneSuite struct {
	parallelsuite.Suite[*idiomsHygieneSuite]
}

func TestIdiomsHygieneRules(t *testing.T) {
	parallelsuite.Run(t, &idiomsHygieneSuite{})
}

func (s *idiomsHygieneSuite) TestRules() {
	t := s.T()
	ruletest.RunCasesOnceIn(t, filepath.Join(analysistest.TestData(), "idioms"), style.NewAnalyzers,
		ruletest.Case{Rule: "func-goto", Patterns: []string{"gotos"}},
		ruletest.Case{Rule: "string-repeated-literals", Patterns: []string{"literals"}},
		ruletest.Case{Rule: "string-repeated-literals", Settings: `{"minimum": 2}`, Patterns: []string{"repeatedtwo"}},
		ruletest.Case{Rule: "string-repeated-literals", Settings: `{"minimumLength": 1}`, Patterns: []string{"repeatedshort"}},
	)
}

// hygieneIgnoreErrors is a testing.T that ignores the errors analysistest reports,
// so a test can check the error of an analyzer that fails.
type hygieneIgnoreErrors struct{ *testing.T }

func (*hygieneIgnoreErrors) Errorf(string, ...any) {}

func (s *idiomsHygieneSuite) TestBadFlags() {
	for _, flag := range []string{"minimum", "minimumLength"} {
		s.Run(flag, func(s *idiomsHygieneSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, style.NewAnalyzers, `{"`+flag+`": "three"}`, "string-repeated-literals")
			results := analysistest.Run(&hygieneIgnoreErrors{T: t}, filepath.Join(analysistest.TestData(), "idioms"), analyzer, "repeatedtwo")
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "flag string_repeated_literals."+flag+": ") {
				t.Errorf("results %v, want an error naming the flag", results)
			}
		})
	}
}
