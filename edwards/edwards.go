package edwards

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/mirrors"
	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

// The rule IDs.
const (
	serverTimeoutsID = "server-timeouts"
	listenAndServeID = "no-listen-and-serve"
	clientTimeoutID  = "client-timeout"
	defaultMuxID     = "no-default-mux"
	unknownFieldsID  = "disallow-unknown-fields"
	trailingDataID   = "trailing-json"
	dbContextID      = "db-context"
	errorHelperID    = "server-error-helper"
	globalDepsID     = "no-global-dependencies"
)

// The books the rules come from.
const (
	letsGo        = `Alex Edwards, "Let's Go"`
	letsGoFurther = `Alex Edwards, "Let's Go Further"`
)

// The import paths the rules recognize.
const (
	netHTTP     = "net/http"
	sqlPath     = "database/sql"
	jsonPath    = "encoding/json"
	contextPath = "context"
	flagPath    = "flag"
	fxPath      = "go.uber.org/fx"
)

// errorName is the name of http.Error.
const errorName = "Error"

// blankName is the blank identifier.
const blankName = "_"

// httpScope and allScope describe which files a rule checks.
const (
	httpScope = "Applies to packages that import net/http; test files are not checked. "
	allScope  = "Applies to every file that is not generated, including tests. "
)

// entry is one rule: its catalog entry, the detail its analyzer documents,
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
	return slices.Concat(serverRules(), requestRules(), resourceRules(), applicationRules())
}

// serverRules are the rules about configuring HTTP servers and clients.
func serverRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: serverTimeoutsID, Source: letsGo, Class: rule.Risk, Family: "http", Summary: "every http.Server sets ReadTimeout, ReadHeaderTimeout, WriteTimeout and IdleTimeout"}.
				Mirroring(rule.Check("gosec", "G112")),
			doc: httpScope + "Flags an http.Server composite literal with keyed fields that leaves out any of the " +
				"timeouts (configurable with the \"fields\" setting), and new(http.Server). Not flagged: a server built in a test helper, a function " +
				"(or a function literal inside one) with a parameter of type *testing.T, *testing.B, *testing.F or testing.TB, which only tests can call: " +
				"the timeouts defend a server against slow or malicious clients, and a test server has none.",
			configure: func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, timeoutSettings{Fields: defaultTimeouts()}, nil)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, timeouts timeoutSettings) { checkServerTimeouts(pass, timeouts.Fields) })
			},
		},
		{
			info:  rule.Info{ID: listenAndServeID, Source: letsGo, Class: rule.Risk, Family: "http", Summary: "no http.ListenAndServe or http.ListenAndServeTLS package functions"},
			doc:   httpScope + "Flags calls to the package functions, not the http.Server methods of the same names.",
			check: checkListenAndServe,
		},
		{
			info: rule.Info{ID: clientTimeoutID, Source: letsGo, Class: rule.Risk, Family: "http", Summary: "no http.Get, http.Post or http.DefaultClient; use a client with a timeout"},
			doc: httpScope + "Flags references to http.Get, http.Head, http.Post, http.PostForm and " +
				"http.DefaultClient, an http.Client composite literal with keyed fields that does not set " +
				"Timeout, and new(http.Client).",
			check: checkClientTimeout,
		},
		{
			info:  rule.Info{ID: defaultMuxID, Source: letsGo, Class: rule.Risk, Family: "http", Summary: "no http.Handle or http.HandleFunc on DefaultServeMux; use your own mux"},
			doc:   httpScope + "Flags references to http.Handle, http.HandleFunc and http.DefaultServeMux.",
			check: checkDefaultMux,
		},
	}
}

// requestRules are the rules about reading request bodies.
func requestRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: unknownFieldsID, Source: letsGoFurther, Class: rule.Risk, Family: "http", Summary: "JSON decoders of request bodies call DisallowUnknownFields()"},
			doc: httpScope + "A request body decoder is json.NewDecoder applied to an *http.Request's Body, to a " +
				"call of http.MaxBytesReader, or to a variable assigned from either. Flags such a decoder that " +
				"is not held in a variable, or whose variable never has DisallowUnknownFields called on it.",
			check: checkUnknownFields,
		},
		{
			info: rule.Info{ID: trailingDataID, Source: letsGoFurther, Class: rule.Risk, Family: "http", Summary: "after decoding, check for trailing data (a second Decode returns io.EOF)"},
			doc: httpScope + "Flags a request body decoder, as defined for " + unknownFieldsID + ", that is not " +
				"held in a variable, or whose variable has Decode called on it fewer than two times and More " +
				"never called on it.",
			check: checkTrailingData,
		},
	}
}

// resourceRules are the rules about releasing responses, rows and contexts.
func resourceRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: dbContextID, Source: letsGo, Class: rule.Risk, Family: "context", Summary: "database calls use the *Context variants with a deadline"}.Mirroring(rule.Whole("noctx")),
			doc: allScope + "Flags calls to database/sql methods that have a variant with a Context suffix, " +
				"and calls to a Context variant whose context argument is context.Background() or " +
				"context.TODO(). Whether another context has a deadline cannot be checked.",
			check: checkDBContext,
		},
	}
}

// globalDependenciesDoc documents no-global-dependencies.
const globalDependenciesDoc = httpScope + "Flags package-level variables whose type is a pointer, interface, channel or " +
	"function, or a map or slice whose elements are (recursively) of such a type, except blank " +
	"variables, errors, and variables initialized by a direct call to one of the immutableInitializers " +
	"(setting, \"importpath.Func\" names, default regexp.MustCompile, regexp.MustCompilePOSIX, " +
	"text/template.Must, html/template.Must and the go.uber.org/fx option constructors Options, Module, " +
	"Provide, Invoke, Supply, Decorate, Replace and WithLogger). A map or slice of plain values, such as " +
	"a lookup table, is data like a struct, not a dependency; so is a variable initialized with a composite literal " +
	"built only of literals and constants (such as []Sorter{SortByDoc{}}), a reflect.Type, which describes a " +
	"type, and a protocol buffer message (a type with the method ProtoReflect() protoreflect.Message), which is data " +
	"however it is held. Nor is a variable initialized with a value whose static type is a zero-size struct or a " +
	"pointer to one, such as a " +
	"null object (var Noop Handler = &noopHandler{}): it holds no state, no resource and nothing configured, so there is nothing to " +
	"inject. A value whose static type is an interface cannot be seen through and is still flagged. A compiled regexp or parsed template " +
	"is effectively a constant that Go cannot declare with const, not a dependency; " +
	"`var re = regexp.MustCompile(...)` at package level is the idiomatic form in the standard library and the " +
	"Google Go style guide. An fx option declares how the injector wires dependencies; it is not one."

// applicationRules are the rules about application structure.
func applicationRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: errorHelperID, Source: letsGo, Class: rule.Risk, Family: "http", Summary: "server errors go through one central helper that logs details and hides them from the client"},
			doc: httpScope + "Flags http.Error calls whose message contains a value of error type, and, when more " +
				"than one function writes a 500 response with http.Error or WriteHeader, every such call outside the central helper. " +
				"The central helper is the only one of those functions that takes both an http.ResponseWriter and an error, " +
				"the shape of Edwards' serverError(w, r, err): its own writes, including the bare 500 it falls back to when it cannot build " +
				"a response, are the ones the other functions should go through. With no such function, or more than one, every call is flagged.",
			check: checkErrorHelper,
		},
		{
			info: rule.Info{ID: globalDepsID, Source: letsGo, Class: rule.Design, Family: "http", Summary: "dependencies live on an application struct, injected rather than global"},
			doc:  globalDependenciesDoc,
			configure: func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, dependencySettings{ImmutableInitializers: defaultImmutableInitializers()}, nil)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, dependencies dependencySettings) {
					checkGlobalDependencies(pass, dependencies.ImmutableInitializers)
				})
			},
		},
	}
}

// defaultTimeouts are the http.Server fields server-timeouts requires.
func defaultTimeouts() []string {
	return []string{"ReadTimeout", "ReadHeaderTimeout", "WriteTimeout", "IdleTimeout"}
}

// timeoutSettings configures server-timeouts.
type timeoutSettings struct {
	Fields []string `json:"fields"`
}

// dependencySettings configures no-global-dependencies.
type dependencySettings struct {
	// ImmutableInitializers lists, as "importpath.Func", the functions whose
	// result is effectively a constant rather than a dependency.
	ImmutableInitializers []string `json:"immutableInitializers"`
}

// defaultImmutableInitializers are the constructors whose results Go cannot
// spell as constants: compiled regular expressions, parsed templates, and
// fx options, which declare how the injector wires dependencies rather
// than being dependencies themselves.
func defaultImmutableInitializers() []string {
	return []string{
		"regexp.MustCompile", "regexp.MustCompilePOSIX", "text/template.Must", "html/template.Must",
		fxPath + ".Options", fxPath + ".Module", fxPath + ".Provide", fxPath + ".Invoke", fxPath + ".Supply",
		fxPath + ".Decorate", fxPath + ".Replace", fxPath + ".WithLogger",
	}
}

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.WithFiles(mirrors.HonourAll(buildAnalyzers(), ruleInfos()))
}

// ruleInfos describes the package's rules.
func ruleInfos() []rule.Info {
	all := rules()
	infos := make([]rule.Info, 0, len(all))
	for _, r := range all {
		infos = append(infos, r.info)
	}
	return infos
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

func errorType() types.Type {
	return types.Universe.Lookup("error").Type()
}

// methodCalls counts the calls of each method on the variable obj.
func methodCalls(pass *analysis.Pass, files []*ast.File, obj types.Object) map[string]int {
	counts := map[string]int{}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if receiver, ok := selector.X.(*ast.Ident); ok && pass.TypesInfo.ObjectOf(receiver) == obj {
				counts[selector.Sel.Name]++
			}
			return true
		})
	}
	return counts
}
