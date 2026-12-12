package risk

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

const mainName = "main"

const programInitName = "init"

const testMainName = "TestMain"

const examplePrefix = "Example"

const exitName = "Exit"

const fatalPrefix = "Fatal"

// exitSettings configures only-main-exits.
type exitSettings struct {
	// Logging lists import paths and path prefixes of logging packages,
	// including module-relative paths for the module's own packages.
	Logging []string `json:"logging"`
}

// configuredExitCall reports whether fn is os.Exit, syscall.Exit, or a package-level
// Fatal function of a logging package.
func configuredExitCall(pass *analysis.Pass, fn *types.Func, logging []string) bool {
	if fn == nil || fn.Pkg() == nil || fn.Signature().Recv() != nil {
		return false
	}
	path := fn.Pkg().Path()
	if fn.Name() == exitName && (path == "os" || path == "syscall") {
		return true
	}
	if !strings.HasPrefix(fn.Name(), fatalPrefix) {
		return false
	}
	return syntax.MatchesPackage(path, logging) || syntax.MatchesPackage(syntax.RelativePackage(pass, path), logging)
}

// mayExit reports whether a call inside decl is allowed to end the program:
// func main of package main, func init, and, in test files, TestMain and
// examples.
func mayExit(pass *analysis.Pass, file *ast.File, decl *ast.FuncDecl) bool {
	if decl.Recv != nil {
		return false
	}
	name := decl.Name.Name
	switch {
	case name == programInitName:
		return true
	case syntax.IsTest(pass.Fset, file):
		return name == testMainName || isExample(decl)
	}
	return name == mainName && pass.Pkg.Name() == mainName
}

// isExample reports whether decl is a testable example, as go test reads
// one: Example, or Example followed by anything but a lower-case letter,
// with no parameters.
func isExample(decl *ast.FuncDecl) bool {
	rest, ok := strings.CutPrefix(decl.Name.Name, examplePrefix)
	if !ok || decl.Type.Params.NumFields() > 0 {
		return false
	}
	first, _ := utf8.DecodeRuneInString(rest)
	return rest == "" || !unicode.IsLower(first)
}

func newOnlyMainExits() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(onlyMainExitsID),
		Doc: syntax.Cite("only func main shuts the program down\n\n"+
			"Flags calls of os.Exit, syscall.Exit, and package-level functions whose name starts with "+
			"Fatal in packages listed in the \"logging\" setting (as for foundation-no-logging). "+
			"The default list includes the standard log package, so log.Fatal, log.Fatalf, and log.Fatalln are flagged. "+
			"Fatal methods are exempt, including those on *log.Logger. "+
			"Calls inside func main of package main, func init, and, in test files, TestMain and testable "+
			"examples are exempt, including calls in function literals there. "+
			"Kennedy names only main; init, TestMain and "+
			"examples are exempt as revive's deep-exit exempts them, whose suppression comments the rule "+
			"honours: init runs before main as part of starting the program, and go test runs TestMain "+
			"and examples as a program's main. Calls outside function bodies are not checked.", catalog(), onlyMainExitsID),
	}
	configured := setting.Plain(analyzer, exitSettings{Logging: syntax.DefaultLogging()})
	analyzer.Run = setting.Run(configured, func(pass *analysis.Pass, settings exitSettings) {
		for _, file := range syntax.Handwritten(pass.Files) {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if ok && fn.Body != nil && !mayExit(pass, file, fn) {
					reportExits(pass, fn.Body, settings.Logging)
				}
			}
		}
	})
	return analyzer
}

// reportExits reports the calls in body that end the program.
func reportExits(pass *analysis.Pass, body *ast.BlockStmt, logging []string) {
	ast.Inspect(body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		target := syntax.CalleeFunc(pass, call)
		if configuredExitCall(pass, target, logging) {
			pass.Reportf(call.Pos(), "%s shuts the program down; only func main may do that", target.FullName())
		}
		return true
	})
}
