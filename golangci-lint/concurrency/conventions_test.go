package concurrency_test

import (
	"flag"
	"slices"
	"testing"

	"go.temporal.io/testx/parallelsuite"

	topic "github.com/temporalio/lintx/golangci-lint/concurrency"
	"github.com/temporalio/lintx/internal/ruletest"
)

type conventionsSuite struct {
	parallelsuite.Suite[*conventionsSuite]
}

func TestConventionsRules(t *testing.T) {
	parallelsuite.Run(t, &conventionsSuite{})
}

func (s *conventionsSuite) TestAnalyzers() {
	ruletest.RunConventionsCases(s.T(), topic.NewAnalyzers,
		"goroutine-lifecycle-ctx",
		"goroutine-owner-has-lifecycle",
		"goroutine-pool-arguments",
		"guarded-fields-in-mu",
		"lock-unlock-paired",
		"locked-caller-holds-lock",
		"locked-no-relock",
		"locked-suffix-earned",
		"mu-read-needs-lock",
		"mu-write-needs-lock",
		"mutex-embedded-in-mu",
		"no-bare-go",
		"no-named-mutex",
		"rlocked-caller-holds-lock",
		"unguarded-fields-outside-mu",
	)
}

// TestInertByDefault checks that the rules about packages, types and paths
// that only a configuration can name check nothing without one.
func (s *conventionsSuite) TestInertByDefault() {
	t := s.T()
	tests := []struct {
		rule     string
		packages []string
	}{
		{rule: "goroutine-pool-arguments", packages: []string{"project/poolargs"}},
	}
	var patterns []string
	for _, test := range tests {
		patterns = append(patterns, test.packages...)
	}
	loaded := ruletest.LoadConventionsTestdata(t, patterns...)
	for _, test := range tests {
		s.Run(test.rule, func(s *conventionsSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, topic.NewAnalyzers, "", test.rule)
			if got := ruletest.ConventionsDiagnostics(t, analyzer, ruletest.SelectConventionsPackages(loaded, test.packages...)); len(got) != 0 {
				t.Errorf("%s with default settings reported %q, want nothing", test.rule, got)
			}
		})
	}
}

func (s *conventionsSuite) TestPoolRuleFlags() {
	t := s.T()
	want := map[string][]string{
		"goroutine_lifecycle_ctx":       {"package", "submit", "type"},
		"goroutine_owner_has_lifecycle": {"package", "submit", "type"},
		"goroutine_pool_arguments":      {"constructor", "package"},
	}
	for _, analyzer := range topic.Analyzers {
		names, ok := want[analyzer.Name]
		if !ok {
			continue
		}
		var got []string
		analyzer.Flags.VisitAll(func(f *flag.Flag) { got = append(got, f.Name) })
		if !slices.Equal(names, got) {
			t.Errorf("%s flags = %v, want %v", analyzer.Name, got, names)
		}
	}
}
