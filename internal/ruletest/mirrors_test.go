package ruletest

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
)

func (s *ruletestSuite) TestCheckMirrorsTable() {
	t := s.T()
	build := func() []*analysis.Analyzer { return nil }
	rules := []rule.Info{
		{ID: "a"},
		{ID: "a"},
		rule.Info{ID: "b"}.Mirroring(rule.Mirror{Check: "x"}),
		rule.Info{ID: "c"}.Mirroring(rule.Whole(rule.Revive)),
	}
	got := record(func(r Reporter) { checkMirrorsTable(r, rules) })
	if missing := contains(got.errors, "rule a is listed twice", "rule b has an incomplete mirror", "rule c has an incomplete mirror"); len(missing) > 0 {
		t.Errorf("errors %q lack %q", got.errors, missing)
	}
	CheckMirrors(t, build, []rule.Info{{ID: "a"}})
}
