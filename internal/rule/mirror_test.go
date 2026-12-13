package rule_test

import (
	"github.com/temporalio/canon/internal/rule"
)

func (s *ruleSuite) TestMirroringDoesNotShareMirrors() {
	t := s.T()
	base := rule.Info{ID: "r", Mirrors: make([]rule.Mirror, 1, 4)}
	a := base.Mirroring(rule.Mirror{Linter: "a"})
	b := base.Mirroring(rule.Mirror{Linter: "b"})
	if a.Mirrors[1].Linter != "a" || b.Mirrors[1].Linter != "b" {
		t.Errorf("Mirroring() shared storage: a = %v, b = %v", a.Mirrors, b.Mirrors)
	}
}

func (s *ruleSuite) TestMirrorConstructors() {
	t := s.T()
	if got, want := rule.Whole("godox"), (rule.Mirror{Linter: "godox"}); got != want {
		t.Errorf("Whole() = %v, want %v", got, want)
	}
	if got, want := rule.Check(rule.Revive, "defer"), (rule.Mirror{Linter: "revive", Check: "defer"}); got != want {
		t.Errorf("Check() = %v, want %v", got, want)
	}
}
