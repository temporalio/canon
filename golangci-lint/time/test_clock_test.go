package time_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	linttime "github.com/temporalio/lintx/golangci-lint/time"
	"github.com/temporalio/lintx/internal/ruletest"
)

// testConventionAssertionCases covers the rule about injected clocks.
func testConventionAssertionCases() []ruletest.TaggedCase {
	return []ruletest.TaggedCase{
		{ID: "clock-injected", Packages: []string{"project/clockinjected", "elsewhere/clockinjected", "project/tagged/clockinjected"}, Extra: []string{
			"project/tagged/clockinjected/now.go:14: take time from the injected clock instead of time.Now",
		}},
	}
}

type testConventionsTimeSuite struct {
	parallelsuite.Suite[*testConventionsTimeSuite]
}

func TestTestConventionsTime(t *testing.T) {
	parallelsuite.Run(t, &testConventionsTimeSuite{})
}

func (s *testConventionsTimeSuite) TestRules() {
	t := s.T()
	cases := testConventionAssertionCases()
	pkgs := ruletest.LoadTagged(t, "test_dep,integration", cases...)
	for _, c := range cases {
		if c.Name == "" {
			c.Settings = ""
		}
		s.Run(c.ID+" "+c.Name, func(s *testConventionsTimeSuite) {
			t := s.T()
			c.Run(t, linttime.NewAnalyzers, pkgs)
		})
	}
}

// TestInertByDefault checks that the rules about packages only a
// configuration can name check nothing without one, and that the rules
// scoped to packages check nothing outside them.
func (s *testConventionsTimeSuite) TestInertByDefault() {
	t := s.T()
	tests := []ruletest.TaggedCase{
		{ID: "clock-injected", Packages: []string{"project/clockinjected"}, Settings: `{"packages": ["project/maxwait"]}`},
	}
	pkgs := ruletest.LoadTagged(t, "test_dep,integration", tests...)
	for _, test := range tests {
		s.Run(test.ID, func(s *testConventionsTimeSuite) {
			test.CheckInert(s.T(), linttime.NewAnalyzers, pkgs)
		})
	}
}
