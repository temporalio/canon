package bug_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/bug"
)

// testConventionFailpointCases covers the rules about failpoints.
func testConventionFailpointCases() []ruletest.TaggedCase {
	return []ruletest.TaggedCase{
		{
			Name: "with failpoints", ID: "failpoint-handle-released", Packages: []string{"project/failpointhandle"},
			Settings: (`{"failpoint": "example.com/failpoint", "block": ["Hold", "HoldEach"], "wait": ["Wait", "Done"], "disable": ["Disable"]}`),
		},
	}
}

type testConventionsTestingSuite struct {
	parallelsuite.Suite[*testConventionsTestingSuite]
}

func TestTestConventionsTesting(t *testing.T) {
	parallelsuite.Run(t, &testConventionsTestingSuite{})
}

func (s *testConventionsTestingSuite) TestRules() {
	t := s.T()
	cases := testConventionFailpointCases()
	pkgs := ruletest.LoadTagged(t, filepath.Join(analysistest.TestData(), "testing"), "test_dep,integration", cases...)
	for _, c := range cases {
		if c.Name == "" {
			c.Settings = ""
		}
		s.Run(c.ID+" "+c.Name, func(s *testConventionsTestingSuite) {
			t := s.T()
			c.Run(t, bug.NewAnalyzers, pkgs)
		})
	}
}

// TestInertByDefault checks that the rules about packages only a
// configuration can name check nothing without one, and that the rules
// scoped to packages check nothing outside them.
func (s *testConventionsTestingSuite) TestInertByDefault() {
	t := s.T()
	tests := []ruletest.TaggedCase{
		{ID: "failpoint-handle-released", Packages: []string{"project/failpointhandle"}},
	}
	pkgs := ruletest.LoadTagged(t, filepath.Join(analysistest.TestData(), "testing"), "test_dep,integration", tests...)
	for _, test := range tests {
		s.Run(test.ID, func(s *testConventionsTestingSuite) {
			test.CheckInert(s.T(), bug.NewAnalyzers, pkgs)
		})
	}
}
