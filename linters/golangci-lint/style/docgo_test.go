package style_test

import (
	"path/filepath"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/temporalio/canon/internal/ruletest"
	"github.com/temporalio/canon/linters/golangci-lint/style"
)

// testConventionStructureCases covers the rule about doc.go files.
func docsTestConventionStructureCases() []ruletest.TaggedCase {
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
	cases := docsTestConventionStructureCases()
	pkgs := ruletest.LoadTagged(t, filepath.Join(analysistest.TestData(), "docs"), "test_dep,integration", cases...)
	for _, c := range cases {
		if c.Name == "" {
			c.Settings = ""
		}
		s.Run(c.ID+" "+c.Name, func(s *testConventionsDocsSuite) {
			t := s.T()
			c.Run(t, style.NewAnalyzers, pkgs)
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
	pkgs := ruletest.LoadTagged(t, filepath.Join(analysistest.TestData(), "docs"), "test_dep,integration", tests...)
	for _, test := range tests {
		s.Run(test.ID, func(s *testConventionsDocsSuite) {
			test.CheckInert(s.T(), style.NewAnalyzers, pkgs)
		})
	}
}
