package design

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/buildsyntax"
	"github.com/temporalio/lintx/internal/syntax"
)

// dockerSettings configures the Docker test rule.
type dockerSettings struct {
	// Tag is the build tag the rule is about.
	Tag string `json:"tag"`
	// Imports are import paths, matched with everything below them, that
	// mark a file as needing the tag.
	Imports []string `json:"imports"`
}

// dockerTestsDoc explains what idDockerTestsTagged flags.
const dockerTestsDoc = "Flags every _test.go file of the package that imports a package at or below one of " +
	"the imports (setting imports, default github.com/testcontainers/testcontainers-go, github.com/ory/dockertest, " +
	"github.com/docker/docker and github.com/fsouza/go-dockerclient) and whose build constraint can be satisfied " +
	"without the tag (setting tag, default integration), at its package clause. Files the build excludes are checked " +
	"too, in a package that has other files; golangci-lint loads no directory whose files the build excludes all, " +
	"so those are not checked. Files that do not parse are skipped. " + testingBuildConstraintDoc

// buildConstraintDoc says which lines make a file's build constraint.
const testingBuildConstraintDoc = "A file's build constraint is the one the go command applies: its //go:build line, or " +
	"without one its // +build lines ANDed together, counting only those a blank line separates from the package clause."

// dockerTestsTagged returns the Docker test rule's analyzer.
func dockerTestsTagged() *analysis.Analyzer {
	defaults := dockerSettings{Tag: testingIntegrationTag, Imports: []string{
		"github.com/testcontainers/testcontainers-go", "github.com/ory/dockertest",
		"github.com/docker/docker", "github.com/fsouza/go-dockerclient",
	}}
	return buildsyntax.FileAnalyzer(syntax.RuleInfo(catalog(), idDockerTestsTagged), dockerTestsDoc, defaults,
		func(file buildsyntax.Parsed, settings dockerSettings) string {
			if !buildsyntax.IsGoTestFile(file) {
				return ""
			}
			imported := file.ImportsAny(settings.Imports)
			if imported == "" || constraintRequiresTag(file.BuildConstraint(), settings.Tag) {
				return ""
			}
			return "this test imports " + imported + ", so it needs Docker and must build only with //go:build " + settings.Tag
		})
}
