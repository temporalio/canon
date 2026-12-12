package testconventions

import (
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
)

type docGoSettings struct {
	// File is the name of the file that documents a package.
	File string `json:"file"`
	// Packages are the globs over module-relative package paths the rule
	// checks.
	Packages []rule.Glob `json:"packages"`
}

func docGoRule() entry {
	info := rule.Info{
		ID: "doc-go", Class: rule.Style, Family: "docs",
		Source:  conventionSource,
		Summary: "every package has a doc.go explaining its concepts and terminology",
	}
	doc := `In the packages whose module-relative paths match the "packages" globs
(all by default), flags a package with hand-written non-test files but no "file"
(doc.go by default), and a doc.go with no package comment. External test
packages are not checked. Not flagged: a package with a single hand-written
non-test file that has a package comment. The convention sends a reader to doc.go
first so the package's concepts are found in one known place before its
code; a package whose only file opens with its package comment already puts
them there, and moving the comment to doc.go would tell the reader nothing
new. With two or more files a reader cannot tell which one holds the
comment, so those are flagged. Whether the comment explains the concepts is
left to review.`
	return simpleRule(info, doc, docGoSettings{File: "doc.go", Packages: everyPackage()}, func(config docGoSettings) check {
		return func(pass *analysis.Pass) {
			if inScope(pass, config.Packages) {
				checkDocGo(pass, config.File)
			}
		}
	})
}

// checkDocGo reports a package without a documenting file named file, or
// one whose file has no package comment.
func checkDocGo(pass *analysis.Pass, file string) {
	if strings.HasSuffix(pass.Pkg.Name(), testPackageTail) {
		return
	}
	files := sourceFiles(pass)
	sources := make([]sourceFile, 0, len(files))
	for _, source := range files {
		if source.testFile {
			continue
		}
		if filepath.Base(source.name) == file {
			if source.file.Doc == nil {
				pass.Reportf(source.file.Package, "%s has no package comment explaining the package", file)
			}
			return
		}
		sources = append(sources, source)
	}
	// The only file's own package comment is already the first thing a
	// reader of the package sees.
	if len(sources) == 1 && sources[0].file.Doc != nil {
		return
	}
	if len(sources) > 0 {
		pass.Reportf(sources[0].file.Package, "package %s has no %s explaining its concepts and terminology", pass.Pkg.Name(), file)
	}
}
