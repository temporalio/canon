package httpsyntax

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

// The documents the rules come from.
const ServiceSource = `Mat Ryer, "How I write HTTP services in Go after 13 years"`

// The import paths the rules recognize.
const NetHTTP = "net/http"

const JsonPath = "encoding/json"

// httpFiles returns the application files of a package that imports
// net/http, and nothing for any other package.
func HttpFiles(pass *analysis.Pass) []*ast.File {
	if !syntax.Imports(pass.Pkg, NetHTTP) {
		return nil
	}
	return syntax.Production(pass.Fset, pass.Files)
}
