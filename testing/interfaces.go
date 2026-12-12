package testing

import (
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// frameworkImports are the import path prefixes of testing frameworks and
// DSLs. testify/suite is not listed: the parallelsuite lint owns its use.
func frameworkImports() []string {
	return []string{
		"github.com/onsi/ginkgo",
		"github.com/onsi/gomega",
		"github.com/smartystreets/goconvey",
		"gopkg.in/check.v1",
		"github.com/franela/goblin",
	}
}

func checkTestFrameworks(pass *analysis.Pass) {
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, spec := range file.Imports {
			importPath := strings.Trim(spec.Path.Value, "`\"")
			if hasPrefixAny(importPath, frameworkImports()...) {
				pass.Reportf(spec.Pos(), "testing framework %s; use the standard testing package", importPath)
			}
		}
	}
}
