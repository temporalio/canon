package style

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

const filePlacementSource = "Temporal code organization guidance"

const filePlaceMethodDoc = `A method in a handwritten production file belongs in the file that
declares its receiver's defined type or in a build-constrained sibling.
A sibling adds a GOOS, GOARCH, GOOS_GOARCH, or build tag suffix to the
receiver file's stem. A tag suffix must appear in the sibling's //go:build
expression. This includes pointer, generic, and aliased receivers. Test files
and generated files are exempt on either side. The receiver declaration must be available in the analyzed package.`

func checkFilePlaceMethod(pass *analysis.Pass) {
	files := syntax.Production(pass.Fset, pass.Files)
	production := make(map[*token.File]bool, len(files))
	for _, file := range files {
		production[pass.Fset.File(file.Package)] = true
	}
	for _, file := range files {
		source := pass.Fset.File(file.Package)
		for _, decl := range file.Decls {
			method, ok := decl.(*ast.FuncDecl)
			if !ok || method.Recv == nil {
				continue
			}
			receiver := syntax.NamedOf(syntax.ReceiverType(pass, method))
			if receiver == nil || receiver.Obj().Pkg() != pass.Pkg {
				continue
			}
			target := pass.Fset.File(receiver.Obj().Pos())
			if target == source || !production[target] {
				continue
			}
			targetName := filepath.Base(target.Name())
			if hasPlacementSuffix(file, filepath.Base(source.Name()), strings.TrimSuffix(targetName, ".go")) {
				continue
			}
			pass.Reportf(method.Name.Pos(), "method %s.%s belongs in %s, which declares %s",
				receiver.Obj().Name(), method.Name.Name, targetName, receiver.Obj().Name())
		}
	}
}
