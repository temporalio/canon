package http

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// The rule IDs.
const serverTimeoutsID = "server-timeouts"

const listenAndServeID = "no-listen-and-serve"

const clientTimeoutID = "client-timeout"

const defaultMuxID = "no-default-mux"

const unknownFieldsID = "disallow-unknown-fields"

const trailingDataID = "trailing-json"

const errorHelperID = "server-error-helper"

const globalDepsID = "no-global-dependencies"

// The books the rules come from.
const letsGo = `Alex Edwards, "Let's Go"`

const letsGoFurther = `Alex Edwards, "Let's Go Further"`

// The import paths the rules recognize.
const netHTTPPath = "net/http"

const encodingJSON = "encoding/json"

const fxPath = "go.uber.org/fx"

// errorName is the name of http.Error.
const errorName = "Error"

// blankName is the blank identifier.
const blankName = "_"

// httpScope and allScope describe which files a rule checks.
const httpScope = "Applies to packages that import net/http; test files are not checked. "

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
