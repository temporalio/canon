package style

import (
	"go/ast"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
)

const genericNameID = "package-generic-name"

const namingTestSuffix = "_test"

// genericConfig holds the settings of the package-generic-name rule.
type genericConfig struct {
	// Names are the package names that say nothing about their contents.
	Names []string `json:"names"`
	// ExemptPaths are globs over package paths, relative to the module, that
	// may keep a generic name.
	ExemptPaths []rule.Glob `json:"exemptPaths"`
}

func defaultGeneric() genericConfig {
	return genericConfig{
		Names: []string{"util", "utils", "common", "helper", "helpers", "misc", "base", "types", "interfaces", "models"},
	}
}

// relativePackage returns the package path relative to its module.
func relativePackage(pass *analysis.Pass) string {
	var modulePath string
	if module := pass.Module; module != nil {
		modulePath = module.Path
	}
	return rule.ImportPath(pass.Pkg.Path()).Within(modulePath)
}

// packageClause returns the package name of the first file, for reporting
// a finding about the whole package once. The first file is a non-test file
// whenever the package has one, so a package and its test variant report at
// the same place. External test packages report nothing.
func packageClause(pass *analysis.Pass) *ast.Ident {
	if strings.HasSuffix(pass.Pkg.Name(), namingTestSuffix) || len(pass.Files) == 0 {
		return nil
	}
	return pass.Files[0].Name
}

// checkGenericSettings rejects a malformed exempt path glob, which would
// silently exempt nothing.
func checkGenericSettings(generic genericConfig) error {
	for _, glob := range generic.ExemptPaths {
		if err := glob.Validate(); err != nil {
			return setting.Invalid("exemptPaths", err)
		}
	}
	return nil
}

func checkGenericName(pass *analysis.Pass, generic genericConfig) {
	clause := packageClause(pass)
	if clause == nil || !slices.Contains(generic.Names, pass.Pkg.Name()) {
		return
	}
	if rule.MatchAny(generic.ExemptPaths, relativePackage(pass)) {
		return
	}
	pass.Reportf(clause.Pos(), "package name %q says nothing about what the package provides", pass.Pkg.Name())
}
