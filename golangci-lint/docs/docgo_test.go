package docs_test

import (
	"testing"

	"go.temporal.io/testx/parallelsuite"

	"github.com/temporalio/lintx/golangci-lint/docs"
	"github.com/temporalio/lintx/internal/ruletest"
)

// testConventionStructureCases covers the rule about doc.go files.
func testConventionStructureCases() []ruletest.TaggedCase {
	return []ruletest.TaggedCase{
		{ID: "doc-go", Packages: []string{
			"project/docgo/missing",
			"project/docgo/nocomment",
			"project/docgo/good",
			"project/docgo/testsonly",
			"project/docgo/generated",
			"project/docgo/single",
			"project/docgo/singlebare",
			"project/docgo/twocommented",
		}},
	}
}

type testConventionsDocsSuite struct {
	parallelsuite.Suite[*testConventionsDocsSuite]
}

func TestTestConventionsDocs(t *testing.T) {
	parallelsuite.Run(t, &testConventionsDocsSuite{})
}

func (s *testConventionsDocsSuite) TestRules() {
	t := s.T()
	cases := testConventionStructureCases()
	pkgs := ruletest.LoadTagged(t, "test_dep,integration", cases...)
	for _, c := range cases {
		if c.Name == "" {
			c.Settings = ""
		}
		s.Run(c.ID+" "+c.Name, func(s *testConventionsDocsSuite) {
			t := s.T()
			c.Run(t, docs.NewAnalyzers, pkgs)
		})
	}
}

// TestInertByDefault checks that the rules about packages only a
// configuration can name check nothing without one, and that the rules
// scoped to packages check nothing outside them.
func (s *testConventionsDocsSuite) TestInertByDefault() {
	t := s.T()
	tests := []ruletest.TaggedCase{
		{ID: "doc-go", Packages: []string{"project/docgo/missing"}, Settings: `{"packages": ["project/maxwait"]}`},
	}
	pkgs := ruletest.LoadTagged(t, "test_dep,integration", tests...)
	for _, test := range tests {
		s.Run(test.ID, func(s *testConventionsDocsSuite) {
			test.CheckInert(s.T(), docs.NewAnalyzers, pkgs)
		})
	}
}
