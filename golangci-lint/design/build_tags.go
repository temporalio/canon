package design

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/buildsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

// integrationSettings configures the integration-tag rule.
type integrationSettings struct {
	// Tag is the build tag the rule is about.
	Tag string `json:"tag"`
}

// integrationTagDoc explains what idIntegrationTag flags.
const integrationTagDoc = "Flags every Go file of the package that is not a _test.go file and whose build " +
	"constraint mentions the tag (setting tag, default integration), at its package clause. Files the build excludes " +
	"are checked too, in a package that has other files; golangci-lint loads no directory whose files the build excludes " +
	"all, so those are not checked. Files that do not parse are skipped. " + buildBuildConstraintDoc

// integrationTagged returns the integration-tag rule's analyzer.
func integrationTagged() *analysis.Analyzer {
	return buildsyntax.FileAnalyzer(syntax.RuleInfo(catalog(), idIntegrationTag), integrationTagDoc, integrationSettings{Tag: buildIntegrationTag},
		func(file buildsyntax.Parsed, settings integrationSettings) string {
			if buildsyntax.IsGoTestFile(file) || !mentionsTag(file.BuildConstraint(), settings.Tag) {
				return ""
			}
			return "only test files may use the " + settings.Tag + " build tag"
		})
}

// buildConstraintDoc says which lines make a file's build constraint.
const buildBuildConstraintDoc = "A file's build constraint is the one the go command applies: its //go:build line, or " +
	"without one its // +build lines ANDed together, counting only those a blank line separates from the package clause."
