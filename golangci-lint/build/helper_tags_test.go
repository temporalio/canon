package build_test

import (
	"strings"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/lintx/golangci-lint/build"
	"github.com/temporalio/lintx/internal/ruletest"
)

// testConventionFailpointCases covers the build-tag rule.
func testConventionFailpointCases() []ruletest.TaggedCase {
	return []ruletest.TaggedCase{
		{ID: "test-helper-build-tag", Packages: []string{"project/helpertag", "project/helpertagmain", "project/tagged/helpertag"}},
	}
}

type testConventionsBuildSuite struct {
	parallelsuite.Suite[*testConventionsBuildSuite]
}

func TestTestConventionsBuild(t *testing.T) {
	parallelsuite.Run(t, &testConventionsBuildSuite{})
}

func (s *testConventionsBuildSuite) TestRules() {
	t := s.T()
	cases := testConventionFailpointCases()
	pkgs := ruletest.LoadTagged(t, "test_dep,integration", cases...)
	for _, c := range cases {
		if c.Name == "" {
			c.Settings = ""
		}
		s.Run(c.ID+" "+c.Name, func(s *testConventionsBuildSuite) {
			t := s.T()
			c.Run(t, build.NewAnalyzers, pkgs)
		})
	}
}

// testConventionsFailing is an analysistest.Testing that ignores the errors analysistest
// reports, so a test can check the error of an analyzer that fails.
type testConventionsFailing struct{ *testing.T }

func (*testConventionsFailing) Errorf(string, ...any) {}

func (s *testConventionsBuildSuite) TestBadSettingsAreRejected() {
	tests := []struct {
		id   string
		raw  string
		flag string
	}{
		{id: "test-helper-build-tag", raw: `{"pattern": "("}`, flag: "test_helper_build_tag.pattern"},
	}
	for _, test := range tests {
		s.Run(test.id+" "+test.raw, func(s *testConventionsBuildSuite) {
			t := s.T()
			analyzer := ruletest.Analyzer(t, build.NewAnalyzers, test.raw, test.id)
			results := analysistest.Run(&testConventionsFailing{T: t}, analysistest.TestData(), analyzer, "project/duplicates")
			if len(results) == 0 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), test.flag) {
				t.Errorf("settings %s for %s: results %v, want an error naming %s", test.raw, test.id, results, test.flag)
			}
		})
	}
}
