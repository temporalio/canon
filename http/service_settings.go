package http

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

const newServerID = "new-server"

const routesFileID = "routes-file"

const middlewareShapeID = "middleware-shape"

const jsonHelpersID = "json-helpers"

const validMethodID = "valid-method"

// The documents the rules come from.
const serviceSource = `Mat Ryer, "How I write HTTP services in Go after 13 years"`

const defaultRoutes = "routes.go"

// The import paths the rules recognize.
const netHTTP = "net/http"

const contextPath = "context"

const jsonPath = "encoding/json"

// routesSettings configures the name of the routes file.
type routesSettings struct {
	File string `json:"file"`
}

// httpFiles returns the application files of a package that imports
// net/http, and nothing for any other package.
func httpFiles(pass *analysis.Pass) []*ast.File {
	if !syntax.Imports(pass.Pkg, netHTTP) {
		return nil
	}
	return syntax.Production(pass.Fset, pass.Files)
}
