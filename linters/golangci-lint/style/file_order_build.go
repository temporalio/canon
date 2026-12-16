package style

import (
	"go/ast"
	"go/build/constraint"
	"go/scanner"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/buildsyntax"
)

const layoutHeaderLimit = 4 * 1024

type layoutDirectory struct {
	constrained     bool
	testedElsewhere bool
}

func fileOrderDirectories(pass *analysis.Pass) map[string]layoutDirectory {
	filesByDir := make(map[string]map[string]*ast.File)
	hasTests := false
	for _, file := range pass.Files {
		path := pass.Fset.PositionFor(file.Package, false).Filename
		dir, name := filepath.Dir(path), filepath.Base(path)
		if filesByDir[dir] == nil {
			filesByDir[dir] = make(map[string]*ast.File)
		}
		filesByDir[dir][name] = file
		hasTests = hasTests || buildsyntax.IsGoTest(name)
	}
	inactive := make(map[string]bool, len(pass.IgnoredFiles))
	for _, path := range pass.IgnoredFiles {
		inactive[filepath.Clean(path)] = true
	}
	dirs := make(map[string]layoutDirectory, len(filesByDir))
	for dir, files := range filesByDir {
		dirs[dir] = scanLayoutDirectory(dir, pass.Pkg.Name(), files, inactive, hasTests)
	}
	return dirs
}

func scanLayoutDirectory(dir, pkg string, included map[string]*ast.File, inactive map[string]bool, hasTests bool) layoutDirectory {
	var layout layoutDirectory
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		name := entry.Name()
		if !visibleGoFile(name) || !entry.Type().IsRegular() {
			continue
		}
		path := filepath.Join(dir, name)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		file := included[name]
		layout.constrained = layout.constrained || layoutPlatformFile(name) || (file != nil && layoutASTConstraint(file))
		if file != nil {
			continue
		}
		// Check production files once when the same-package test variant is available.
		checkTest := !hasTests && buildsyntax.IsGoTest(name) && !inactive[path]
		if layout.constrained && !checkTest {
			continue
		}
		constrained, packageName := layoutHeader(readLayoutHeader(path))
		layout.constrained = layout.constrained || constrained
		if checkTest && packageName == pkg {
			layout.testedElsewhere = true
			return layout
		}
	}
	return layout
}

func layoutPlatformFile(name string) bool {
	// The Go command ignores everything after the first dot for platform matching.
	stem, _, _ := strings.Cut(name, ".")
	stem = strings.TrimSuffix(stem, "_test")
	i := strings.LastIndexByte(stem, '_')
	return i > 0 && buildsyntax.HasPlatformSuffix(stem[i+1:])
}

func layoutASTConstraint(file *ast.File) bool {
	for _, group := range file.Comments {
		if group.Pos() >= file.Package {
			break
		}
		for _, comment := range group.List {
			if int(comment.End()-file.FileStart) <= layoutHeaderLimit && layoutBuildLine(comment.Text) {
				return true
			}
		}
	}
	return false
}

func readLayoutHeader(path string) []byte {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	header := make([]byte, layoutHeaderLimit)
	n, _ := io.ReadFull(file, header)
	return header[:n]
}

func layoutHeader(header []byte) (constrained bool, packageName string) {
	fset := token.NewFileSet()
	var scan scanner.Scanner
	scan.Init(fset.AddFile("", -1, len(header)), header, nil, scanner.ScanComments)
	for {
		_, tok, literal := scan.Scan()
		switch tok {
		case token.COMMENT:
			constrained = constrained || layoutBuildLine(literal)
		case token.PACKAGE:
			_, tok, name := scan.Scan()
			if tok == token.IDENT {
				packageName = name
			}
			return constrained, packageName
		default:
			return constrained, ""
		}
	}
}

func layoutBuildLine(line string) bool {
	return constraint.IsGoBuild(line) || constraint.IsPlusBuild(line)
}
