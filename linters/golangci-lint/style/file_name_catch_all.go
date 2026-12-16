package style

import (
	"go/ast"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/setting"
	"github.com/temporalio/canon/internal/syntax"
)

type catchAllFileSettings struct {
	// Names are the catch-all file stems to flag.
	Names []string `json:"names"`
}

func fileNameCatchAllRule() syntax.Definition {
	return syntax.Definition{
		Info: rule.Info{ID: "file-name-catch-all", Family: "file", Class: rule.Style, Source: filePlacementSource, Summary: "name files after their concern"},
		Details: `Flags Go files with a catch-all name, including test and generated files.
Matching is case-sensitive after removing .go, an optional trailing _test,
and any GOOS, GOARCH, GOOS_GOARCH, or matching build tag suffix. Keep the
full stem when it names a defined type with production methods. If that
type gives the file a catch-all name, rename the type. The "names" setting replaces the defaults
(util, utils, helpers, common, misc, shared). Package names are checked by
package_generic_name.`,
		Configure: func(analyzer *analysis.Analyzer) {
			settings := setting.Plain(analyzer, catchAllFileSettings{
				Names: []string{"util", "utils", "helpers", "common", "misc", "shared"},
			})
			analyzer.Run = setting.Run(settings, checkFileNameCatchAll)
		},
	}
}

func checkFileNameCatchAll(pass *analysis.Pass, config catchAllFileSettings) {
	for _, file := range pass.Files {
		name := filepath.Base(pass.Fset.File(file.Package).Name())
		stem := strings.TrimSuffix(strings.TrimSuffix(name, ".go"), "_test")
		declared := catchAllFileType(pass, file, stem)
		if declared == nil {
			stem = unsuffixedFileStem(file, name)
			declared = catchAllFileType(pass, file, stem)
		}
		if !slices.Contains(config.Names, stem) {
			continue
		}
		if declared != nil {
			pass.Reportf(declared.Pos(), "type %s gives %s a catch-all name. Rename the type after its concern", declared.Name, name)
			continue
		}
		pass.Reportf(file.Package, "file %s is named after a catch-all. Name it after its concern", name)
	}
}

func catchAllFileType(pass *analysis.Pass, file *ast.File, stem string) *ast.Ident {
	for _, declared := range typesWithProductionMethods(pass, file) {
		if typeFileStem(declared.Name) == stem {
			return declared
		}
	}
	return nil
}
