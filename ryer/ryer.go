package ryer

import (
	"github.com/temporalio/lintx/internal/mirrors"
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

// The rule IDs.
const (
	mainCallsRunID    = "main-calls-run"
	noOSGlobalsID     = "no-os-globals"
	notifyContextID   = "signal-notify-context"
	newServerID       = "new-server"
	routesFileID      = "routes-file"
	middlewareShapeID = "middleware-shape"
	jsonHelpersID     = "json-helpers"
	validMethodID     = "valid-method"
	lineOfSightID     = "line-of-sight"
	testThroughRunID  = "test-through-run"
)

// The documents the rules come from.
const (
	serviceSource = `Mat Ryer, "How I write HTTP services in Go after 13 years"`
	sightSource   = `Mat Ryer, "Code: Align the happy path to the left edge"`
)

// The default names the rules look for.
const (
	defaultRun    = "run"
	defaultRoutes = "routes.go"
	mainName      = "main"
)

// The import paths the rules recognize.
const (
	netHTTP     = "net/http"
	contextPath = "context"
	osPath      = "os"
	signalPath  = "os/signal"
	jsonPath    = "encoding/json"
	fmtPath     = "fmt"
	logPath     = "log"
)

// entry is one rule: its catalog information, the detail its analyzer documents,
// and its check.
type entry struct {
	info  rule.Info
	doc   string
	check func(pass *analysis.Pass)
	// configure, in place of check, binds the rule's settings to the
	// analyzer's flags and sets its Run.
	configure func(analyzer *analysis.Analyzer)
}

func rules() []entry {
	return slices.Concat(entryRules(), serverRules(), handlerRules(), requestRules(), conventionRules())
}

// mainCallsRunDoc details what main-calls-run flags.
const mainCallsRunDoc = "In package main, flags a missing run function (named by the analyzer's \"function\" flag; the " +
	"analyzers of " + notifyContextID + " and " + testThroughRunID + " each have a \"function\" flag of their own, " +
	"so a program that names it differently sets all three), a run whose first " +
	"parameter is not a context.Context or whose single result is not an error or an int exit status, " +
	"any call in main other than run, os.Exit, log.Fatal/Fatalf/Fatalln, signal.NotifyContext, " +
	"context.Background, fmt.Fprint/Fprintf/Fprintln and calls of local function values such as stop or cancel " +
	"(a conversion such as int(code) is not a call), and a main that never calls run or never calls os.Exit or " +
	"log.Fatal/Fatalf/Fatalln, which print and exit with status 1. A missing run is not flagged when main hands the " +
	"whole program to another package: main has no function literal and no loop, switch, select, go or defer " +
	"statement, and of its calls besides those above exactly one is a package-level function and the rest are " +
	"methods, all declared outside the standard library and package main and passed nothing but os.Args or an " +
	"index or slice of it. Ryer's run exists so that \"test code can call run to execute your program\"; test " +
	"code can already call that function, and a run in main would only forward to it."

// entryRules are the rules about how a program starts, stops and reads its environment.
func entryRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: mainCallsRunID, Source: serviceSource, Class: rule.Design, Family: "program", Summary: "main only calls run(ctx, args, getenv, stdin, stdout, stderr) and exits non-zero on error"},
			doc:  mainCallsRunDoc,
			configure: func(analyzer *analysis.Analyzer) {
				settings := setting.Plain(analyzer, runSettings{Function: defaultRun})
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, configured runSettings) { checkMainCallsRun(pass, configured.Function) })
			},
		},
		{
			info: rule.Info{ID: noOSGlobalsID, Source: serviceSource, Class: rule.Design, Family: "program", Summary: "outside main, don't touch os.Args, os.Getenv, os.Stdin, os.Stdout or os.Stderr; use the injected values"},
			doc: "Flags every reference to os.Args, os.Getenv, os.Stdin, os.Stdout or os.Stderr " +
				"except inside func main of package main and, in _test.go files, inside the functions go test calls: " +
				"TestMain and Test, Benchmark, Fuzz and Example functions. go test owns main, so those are the test's entry points. " +
				"Helpers they call, and methods, are still flagged.",
			check: checkNoOSGlobals,
		},
		{
			info: rule.Info{ID: notifyContextID, Source: serviceSource, Class: rule.Risk, Family: "program", Summary: "handle termination with signal.NotifyContext in run"},
			doc: "In package main, checks signal.Notify in main, run, and package-local helpers reached by statically resolved calls. " +
				"It accepts manual cancellation when a goroutine receives on the registered channel and cancels a derived " +
				"context that the program waits on or passes as a context argument. When run is defined, main must pass the context to run or wait on it. " +
				"This proof follows straight-line setup and returns from package-local helpers. " +
				"Flags func main when neither main nor run calls signal.NotifyContext and the program lacks equivalent cancellation. " +
				"Calling signal.NotifyContext in main is accepted because main does nothing " +
				"but pass the resulting context to run. func main is not flagged when the package's production files " +
				"have no value of type context.Context and no call that listens or serves (net.Listen, net.ListenPacket, " +
				"and the ListenAndServe, ListenAndServeTLS, Serve and ServeTLS functions and methods of net/http): such a " +
				"program, like a code generator that runs to completion, has nothing for termination to cancel.",
			configure: func(analyzer *analysis.Analyzer) {
				settings := setting.Plain(analyzer, runSettings{Function: defaultRun})
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, configured runSettings) { checkNotifyContext(pass, configured.Function) })
			},
		},
	}
}

// serverRules are the rules about building an HTTP server.
func serverRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: newServerID, Source: serviceSource, Class: rule.Design, Family: "http", Summary: "NewServer takes every dependency as an argument and returns an http.Handler"},
			doc: "In packages that import net/http, flags a NewServer function whose signature or body refers to " +
				"net/http (an HTTP service constructor) when its only result is not an http.Handler, and every " +
				"package-level variable, of its own package or another, it reads instead of taking as an argument. " +
				"Variables of type error, such as http.ErrServerClosed, are sentinel values to compare with, not " +
				"dependencies, and are not flagged. A NewServer with no net/http " +
				"reference builds some other kind of server and is not checked. " +
				"Test files are not checked.",
			check: checkNewServer,
		},
		{
			info: rule.Info{ID: routesFileID, Source: serviceSource, Class: rule.Style, Family: "http", Summary: "all routes are registered in one routes.go file"},
			doc: "In packages that import net/http, flags every call to http.Handle, http.HandleFunc, " +
				"(*http.ServeMux).Handle or (*http.ServeMux).HandleFunc outside the routes file " +
				"(configurable with the \"file\" setting), except on a local variable assigned http.NewServeMux() " +
				"whose every use calls one of its methods: a mux that is never passed, stored, returned or " +
				"assigned is an in-process dispatcher nothing serves, not a service's route table. A package with a " +
				"single registration is not flagged: its whole API surface is already in one place. Test files " +
				"are not checked.",
			configure: func(analyzer *analysis.Analyzer) {
				settings := setting.Plain(analyzer, routesSettings{File: defaultRoutes})
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, configured routesSettings) { checkRoutesFile(pass, configured.File) })
			},
		},
	}
}

// handlerRules are the rules about middleware.
func handlerRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: middlewareShapeID, Source: serviceSource, Class: rule.Style, Family: "http", Summary: "middleware is func(http.Handler) http.Handler; its dependencies go to an outer function that returns it"},
			doc: "In packages that import net/http, flags an unexported function or method that takes an http.Handler or " +
				"http.HandlerFunc and returns one, unless its signature is exactly func(http.Handler) " +
				"http.Handler. Not flagged: a function with a parameter of middleware type (a function from a handler to " +
				"a handler, or a slice or variadic list of them), such as Chain(h, mws...), which applies middleware " +
				"rather than being one; and exported functions and methods, a package's API for wrapping handlers, " +
				"which Ryer's article does not address and where the standard library's own form, as in " +
				"http.TimeoutHandler and http.StripPrefix and in instrumentation libraries, takes options beside the " +
				"handler. Test files are not checked.",
			check: checkMiddlewareShape,
		},
	}
}

// requestRules are the rules about decoding and validating requests.
func requestRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: jsonHelpersID, Source: serviceSource, Class: rule.Style, Family: "http", Summary: "JSON is encoded and decoded through shared generic helpers, not inline in each handler"},
			doc: "In packages that import net/http, flags calls to json.NewDecoder, json.NewEncoder, " +
				"json.Marshal, json.MarshalIndent or json.Unmarshal inside a function or function literal " +
				"with the parameters (http.ResponseWriter, *http.Request) and no results; a function with results is a helper. " +
				"A package whose handlers make only one such call is not flagged: Ryer's helpers are worth having because they are " +
				"one place to change encoding and decoding for every handler, and that one call already is. Test files are not checked.",
			check: checkJSONHelpers,
		},
		{
			info: rule.Info{ID: validMethodID, Source: serviceSource, Class: rule.Design, Family: "http", Summary: "a Valid method is Valid(ctx) map[string]string, and request types decoded from JSON have one"},
			doc: "In packages that import net/http, flags a type whose method Valid does not have the " +
				"signature Valid(context.Context) map[string]string, unless the type or a pointer to it implements an " +
				"exported interface with a method Valid declared in a package the package imports, directly or " +
				"not, such as a token library's Claims with Valid() error: that Valid's signature is fixed by a " +
				"package its author cannot change. It also flags a struct type whose name ends in " +
				"Request that has no Valid method and that the package decodes from JSON (json.Unmarshal or " +
				"(*json.Decoder).Decode). A tagged request also needs Valid unless the package only encodes it " +
				"(json.Marshal, json.MarshalIndent or (*json.Encoder).Encode). Encoding and decoding follow pointers, " +
				"container elements and the struct fields selected by encoding/json. An applicable custom JSON or " +
				"text codec stops default field traversal. Local generic helpers contribute only type arguments used " +
				"in a JSON operation. For an imported generic helper given an *http.Request, decode targets are " +
				"inferred from its concrete type arguments. Test files are not checked.",
			check: checkValidMethod,
		},
	}
}

// conventionRules are the rules about the shape of code and how it is tested.
func conventionRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: lineOfSightID, Source: sightSource, Class: rule.Style, Family: "idioms", Summary: "line of sight: the happy path stays at the left margin"},
			doc: "Flags two shapes. First, a function returning an error whose last statement returns a " +
				"visible failure right after an if statement without else whose body has statements besides the " +
				"return it ends with, a nil error: the happy path's logic is indented and the failure is at the margin, " +
				"what Ryer means by \"Don't hide happy path logic inside a nest of indented braces\". An if whose body is " +
				"a lone return is not flagged: it hides no logic, and inverting it only swaps two one-line returns, which " +
				"for a chain of lookups each returning on a hit breaks the chain's parallel shape, and for a compound " +
				"condition needs its negation. A visible failure lists " +
				"every result and its error is a variable other than nil, a field or package member, a " +
				"composite literal, or a call of fmt.Errorf, of a package named errors, or of a function " +
				"named New*. A final return that delegates to another call (return f(x), return nil, f(x)) " +
				"is the main path, and the if before it is a guard clause. Nor is an if whose condition uses " +
				"the error variable the final return propagates without testing it for success with err == nil, " +
				"as errors.Is(err, ErrX) and err != nil && ctx.Err() != nil do: it handles one kind of failure early. Second, an if statement " +
				"whose else block ends with a return and is shorter than the if body, whether or not the body " +
				"returns too: Ryer's \"Avoid else returns; consider flipping the if statement\". An if and else of " +
				"equal length are not flagged: neither is the happy path to keep at the margin. An else-if arm is not flagged: its else is the last of a chain of " +
				"alternatives, which a guard clause would not make clearer.",
			check: checkLineOfSight,
		},
		{
			info: rule.Info{ID: testThroughRunID, Source: serviceSource, Class: rule.Design, Family: "testing", Summary: "tests drive the program through run() end to end"},
			doc: "In package main with a run function, flags run when the package has no test file in package main, " +
				"and flags the first test file when no test in package main calls run. Tests in an external package " +
				"main_test do not count: package main cannot be imported, so they cannot call run. Test files the build " +
				"excludes, such as integration tests behind a build tag, count when they are in package main and " +
				"mention run. The rule decides from the files of the package variant it analyzes, as golangci-lint " +
				"and go vet give them: the package together with its in-package tests when it has some, the package " +
				"alone when it has none. A driver that also analyzes the package alone when it has in-package tests " +
				"reports run as untested in that variant.",
			configure: func(analyzer *analysis.Analyzer) {
				settings := setting.Plain(analyzer, runSettings{Function: defaultRun})
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, configured runSettings) { checkTestThroughRun(pass, configured.Function) })
			},
		},
	}
}

// runSettings configures the name of the run function.
type runSettings struct {
	Function string `json:"function"`
}

// routesSettings configures the name of the routes file.
type routesSettings struct {
	File string `json:"file"`
}

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.WithFiles(mirrors.HonourAll(buildAnalyzers(), ruleInfos()))
}

// buildAnalyzers builds the package's analyzers.
func buildAnalyzers() []*analysis.Analyzer {
	all := rules()
	analyzers := make([]*analysis.Analyzer, 0, len(all))
	for _, r := range all {
		analyzer := &analysis.Analyzer{
			Name: rule.AnalyzerName(r.info.ID),
			Doc:  syntax.AnalyzerDoc(r.info, r.doc),
		}
		if r.configure != nil {
			r.configure(analyzer)
		} else {
			analyzer.Run = syntax.Reporting(r.check)
		}
		analyzers = append(analyzers, analyzer)
	}
	return analyzers
}

// qualified names a package-level object or type.
type qualified = syntax.Qualified

// called reports whether the call calls the package-level function q names.
// contextType returns context.Context.
func contextType() qualified { return qualified{Package: contextPath, Name: "Context"} }

func called(q qualified, pass *analysis.Pass, call *ast.CallExpr) bool {
	return q.PackageLevel(typeutil.Callee(pass.TypesInfo, call))
}

// httpFiles returns the application files of a package that imports
// net/http, and nothing for any other package.
func httpFiles(pass *analysis.Pass) []*ast.File {
	if !syntax.Imports(pass.Pkg, netHTTP) {
		return nil
	}
	return syntax.Production(pass.Fset, pass.Files)
}

// findFunc returns the package-level function with the given name.
func findFunc(pass *analysis.Pass, name string) (*ast.FuncDecl, bool) {
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == name {
				return fn, true
			}
		}
	}
	return nil, false
}

// fieldTypes expands a field list into one type per parameter or result.
func fieldTypes(pass *analysis.Pass, list *ast.FieldList) []types.Type {
	if list == nil {
		return nil
	}
	var expanded []types.Type
	for _, field := range list.List {
		count := max(len(field.Names), 1)
		for range count {
			expanded = append(expanded, pass.TypesInfo.TypeOf(field.Type))
		}
	}
	return expanded
}

// callsNotifyContext reports whether any call inside node calls
// signal.NotifyContext.
func callsNotifyContext(pass *analysis.Pass, node ast.Node) bool {
	notifyContext := qualified{Package: signalPath, Name: "NotifyContext"}
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && called(notifyContext, pass, call) {
			found = true
		}
		return !found
	})
	return found
}

func errorType() types.Type {
	return types.Universe.Lookup("error").Type()
}

func ruleInfos() []rule.Info {
	all := rules()
	infos := make([]rule.Info, 0, len(all))
	for _, entry := range all {
		infos = append(infos, entry.info)
	}
	return infos
}
