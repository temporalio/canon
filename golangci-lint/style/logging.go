package style

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// progressWords are the first words of log messages that only mark
// progress.
func progressWords() []string {
	return []string{
		"entering", "exiting", "entered", "exited", "enter", "exit", "here",
		"start", "starting", "started", "finish", "finishing", "finished", "done",
		"begin", "beginning", "end", "ending", "called", "calling", "inside",
	}
}

// failureWords are words that make a log message report a failure, such as
// "start failed" or "exiting with failure": a serious error is what
// Bourgon says should be logged for humans, not a progress marker.
func failureWords() []string {
	return []string{"fail", "failed", "failing", "failure", "failures", "error", "errors"}
}

// isProgressMessage reports whether a log message only marks progress: its
// first word is a progress word and no word reports a failure.
func isProgressMessage(message string) bool {
	words := strings.FieldsFunc(strings.ToLower(message), func(r rune) bool { return !unicode.IsLetter(r) })
	return len(words) > 0 && slices.Contains(progressWords(), words[0]) &&
		!slices.ContainsFunc(words, func(word string) bool { return slices.Contains(failureWords(), word) })
}

// cliFrameworks are the import paths of command-line frameworks.
func cliFrameworks() []string {
	return []string{
		"github.com/urfave/cli", "github.com/urfave/cli/v2", "github.com/urfave/cli/v3",
		"github.com/spf13/cobra", "github.com/alecthomas/kong",
	}
}

// isCommandLineTool reports whether the package implements a command-line
// tool, whose log output is what the operator who ran it reads, not a
// service's log stream: it handles the process's command line, with a
// command-line framework it imports, by calling flag.Parse, or by reading
// the arguments in os.Args (os.Args[0], the program's name, is not one).
func isCommandLineTool(pass *analysis.Pass) bool {
	if slices.ContainsFunc(cliFrameworks(), func(path string) bool { return syntax.Imports(pass.Pkg, path) }) {
		return true
	}
	found := false
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.IndexExpr:
				if isArgs(pass, node.X) {
					value := pass.TypesInfo.Types[node.Index].Value
					found = found || value == nil || constant.Sign(value) != 0
					return false
				}
			case *ast.SelectorExpr:
				member, ok := member(pass, node)
				found = found || ok && (member == qualified{path: pathOS, name: "Args"} || member == qualified{path: "flag", name: "Parse"})
			}
			return !found
		})
	}
	return found
}

// isArgs reports whether expr is os.Args.
func isArgs(pass *analysis.Pass, expr ast.Expr) bool {
	sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	found, ok := member(pass, sel)
	return ok && found == qualified{path: pathOS, name: "Args"}
}

// constantMessage returns the first argument of a call when it is a
// constant string.
func constantMessage(pass *analysis.Pass, call *ast.CallExpr) (string, bool) {
	if len(call.Args) > 0 {
		if value := pass.TypesInfo.Types[call.Args[0]].Value; value != nil && value.Kind() == constant.String {
			return constant.StringVal(value), true
		}
	}
	return noLevel, false
}

// debugLevel is the level of debug logging, which Bourgon exempts: it is
// "useful during development and problem diagnosis".
const debugLevel = "debug"

func checkActionableLogs(pass *analysis.Pass) {
	if isCommandLineTool(pass) {
		return
	}
	files := withoutTestSupport(pass, syntax.Production(pass.Fset, syntax.Handwritten(pass.Files)))
	inspectCalls(files, func(call *ast.CallExpr) {
		if level := syntax.LogLevel(syntax.CalleeFunc(pass, call)); level == noLevel || level == debugLevel {
			return
		}
		if message, ok := constantMessage(pass, call); ok && isProgressMessage(message) {
			pass.Reportf(call.Pos(), "log message %q only marks progress; log what someone must act on, or log it at debug level", message)
		}
	})
}

// testSupportPaths start the import paths of the packages whose importers
// are test suites and helpers.
func testSupportPaths() []string {
	return []string{"testing", "github.com/stretchr/testify/"}
}

// supportsTests reports whether a file is a test suite or helper, whose
// output is the test's, not a reusable package's: it imports testing or
// testify, or it declares a function that takes a test handle.
func loggingSupportsTests(pass *analysis.Pass, file *ast.File) bool {
	imports := slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool {
		path := strings.Trim(spec.Path.Value, "\"`")
		return slices.ContainsFunc(testSupportPaths(), func(prefix string) bool {
			return path == prefix || strings.HasSuffix(prefix, "/") && strings.HasPrefix(path, prefix)
		})
	})
	return imports || slices.ContainsFunc(file.Decls, func(decl ast.Decl) bool {
		fn, ok := decl.(*ast.FuncDecl)
		return ok && slices.ContainsFunc(fn.Type.Params.List, func(field *ast.Field) bool { return isTestHandle(pass.TypesInfo.TypeOf(field.Type)) })
	})
}

// isTestHandle reports whether values of a type can fail a test: it has the
// methods FailNow() and Errorf(string, ...any) of *testing.T, as
// testing.TB, testify's require.TestingT and zaptest.TestingT do. Code that
// takes one runs inside a test.
func isTestHandle(typ types.Type) bool {
	failNow, ok := methodNamed(typ, "FailNow")
	if !ok || failNow.Signature().Params().Len() != 0 || failNow.Signature().Results().Len() != 0 {
		return false
	}
	errorf, ok := methodNamed(typ, "Errorf")
	if !ok {
		return false
	}
	params := errorf.Signature().Params()
	return errorf.Signature().Variadic() && params.Len() == errorfParams && types.Identical(params.At(0).Type(), types.Typ[types.String])
}

// errorfParams is the number of parameters of Errorf(format string, args ...any).
const errorfParams = 2

// methodNamed returns the method of a type, or of the type it points to,
// with the name.
func methodNamed(typ types.Type, name string) (*types.Func, bool) {
	obj, _, _ := types.LookupFieldOrMethod(typ, true, nil, name)
	fn, ok := obj.(*types.Func)
	return fn, ok
}
