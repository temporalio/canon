package rulesurvey

import (
	"slices"

	"github.com/temporalio/canon/linters/golangci-lint/bug"
	"github.com/temporalio/canon/linters/golangci-lint/design"
	"github.com/temporalio/canon/linters/golangci-lint/risk"
	"github.com/temporalio/canon/linters/golangci-lint/style"
	"golang.org/x/tools/go/analysis"
)

var ruleClasses = []struct {
	name      string
	analyzers []*analysis.Analyzer
}{
	{"bug", bug.Analyzers},
	{"design", design.Analyzers},
	{"risk", risk.Analyzers},
	{"style", style.Analyzers},
}

var analyzers = func() []*analysis.Analyzer {
	var all []*analysis.Analyzer
	for _, class := range ruleClasses {
		all = append(all, class.analyzers...)
	}
	return all
}()

func ruleNames() []string {
	names := make([]string, 0, len(analyzers))
	for _, a := range analyzers {
		names = append(names, a.Name)
	}
	slices.Sort(names)
	return names
}
