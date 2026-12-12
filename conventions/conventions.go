package conventions

import (
	"github.com/temporalio/lintx/internal/mirrors"
	"go/ast"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

// The sources the rules come from: Temporal's own conventions, written
// down in documents that are not public.
const (
	conventionSource = "Temporal convention"
	pathSeparator    = "/"
	nameSeparator    = "."
	newline          = "\n"
	typesFile        = "types.go"
	builtinPanic     = "panic"
)

// qualified joins a package path and names with dots.
func qualified(parts ...string) string {
	return strings.Join(parts, nameSeparator)
}

// goRule is one rule implemented by an analyzer.
type goRule struct {
	info rule.Info
	// doc explains exactly what the analyzer flags.
	doc string
	// options points at the rule's settings, holding their defaults, or is
	// nil for a rule without settings.
	options any
	// flags, when set, are the json names of the only settings the rule
	// reads; the others get no flag.
	flags []string
	// validate, when set, checks the decoded settings.
	validate func() error
	// check reports the rule's diagnostics for one package.
	check func(pass *analysis.Pass)
}

// goRules returns fresh copies of every analyzer rule, with default
// settings.
func goRules() []goRule {
	return slices.Concat(
		mutexRules(), goroutineRules(), invariantRules(), commentRules(),
		optionRules(), validationRules(), protoRules(), layoutRules(), pebbleRules(),
	)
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
	rules := goRules()
	analyzers := make([]*analysis.Analyzer, 0, len(rules))
	for _, entry := range rules {
		analyzers = append(analyzers, entry.analyzer())
	}
	return analyzers
}

// ruleByID returns a fresh copy of the rule with the ID, with default
// settings.
func ruleByID(id string) goRule {
	for _, entry := range goRules() {
		if entry.info.ID == id {
			return entry
		}
	}
	panic("conventions: no rule " + id)
}

// analyzer returns the rule's analyzer. A rule with settings reads them from
// the analyzer's flags when it first runs, into a fresh copy of the rule,
// and validates them there.
func (r goRule) analyzer() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(r.info.ID),
		Doc:  syntax.AnalyzerDoc(r.info, r.doc),
	}
	if r.options == nil {
		analyzer.Run = syntax.Reporting(r.check)
		return analyzer
	}
	id := r.info.ID
	defaults := reflect.ValueOf(r.options).Elem().Interface()
	settings := setting.BindChecked(analyzer, defaults, func(value any) (func(*analysis.Pass), error) {
		entry := ruleByID(id)
		reflect.ValueOf(entry.options).Elem().Set(reflect.ValueOf(value))
		if entry.validate != nil {
			if err := entry.validate(); err != nil {
				return nil, err
			}
		}
		return entry.check, nil
	}, r.flags...)
	analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, check func(*analysis.Pass)) { check(pass) })
	return analyzer
}

// testSupportImports are the packages only test code imports.
func testSupportImports() []string {
	return []string{"testing", "go.uber.org/mock/gomock", "github.com/golang/mock/gomock", "github.com/stretchr/testify/"}
}

// isTestSupport reports whether the package supports tests rather than
// being production code: one of its non-test files imports a testing
// package, which production code never does.
func isTestSupport(pass *analysis.Pass) bool {
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		for _, spec := range file.Imports {
			imported := importPath(spec)
			if slices.ContainsFunc(testSupportImports(), func(support string) bool {
				return imported == support || strings.HasSuffix(support, pathSeparator) && strings.HasPrefix(imported, support)
			}) {
				return true
			}
		}
	}
	return false
}

// fileName returns the name of the file holding node.
func fileName(pass *analysis.Pass, node ast.Node) string {
	return pass.Fset.Position(node.Pos()).Filename
}

// structOf returns the struct type t refers to, through pointers, aliases
// and names, or nil.
func structOf(t types.Type) *types.Struct {
	if t == nil {
		return nil
	}
	if named := syntax.NamedOf(t); named != nil {
		t = named
	}
	structType, _ := t.Underlying().(*types.Struct)
	return structType
}

// hasField reports whether the struct t refers to has a field called name.
func hasField(t types.Type, name string) bool {
	structType := structOf(t)
	if structType == nil {
		return false
	}
	for field := range structType.Fields() {
		if field.Name() == name {
			return true
		}
	}
	return false
}

// receiverType returns the type of the method's receiver, or nil for a
// function.
func receiverType(pass *analysis.Pass, fn *ast.FuncDecl) types.Type {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return nil
	}
	return pass.TypesInfo.TypeOf(fn.Recv.List[0].Type)
}

// receiverName returns the name of the method's receiver, or "".
func receiverName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 || len(fn.Recv.List[0].Names) == 0 {
		return ""
	}
	return fn.Recv.List[0].Names[0].Name
}

// calleeFunc returns the function or method a call calls, or nil.
func calleeFunc(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	var ident *ast.Ident
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		ident = fun
	case *ast.SelectorExpr:
		ident = fun.Sel
	default:
		return nil
	}
	fn, _ := pass.TypesInfo.Uses[ident].(*types.Func)
	return fn
}

// funcPath returns "package/path.Name" for a function, or
// "package/path.Type.Name" for a method.
func funcPath(fn *types.Func) string {
	if fn.Pkg() == nil {
		return fn.Name()
	}
	signature, _ := fn.Type().(*types.Signature)
	if recv := signature.Recv(); recv != nil {
		if named := syntax.NamedOf(recv.Type()); named != nil {
			return qualified(fn.Pkg().Path(), named.Obj().Name(), fn.Name())
		}
	}
	return qualified(fn.Pkg().Path(), fn.Name())
}

// mentions reports whether any identifier under node satisfies match.
func mentions(node ast.Node, match func(*ast.Ident) bool) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && match(ident) {
			found = true
		}
		return !found
	})
	return found
}

// isNilIdent reports whether expr is the predeclared nil.
func isNilIdent(pass *analysis.Pass, expr ast.Expr) bool {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return false
	}
	_, isNil := pass.TypesInfo.Uses[ident].(*types.Nil)
	return isNil
}

// isErrorType reports whether t is the predeclared error type.
func isErrorType(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}

// results returns the types of a function's results.
func results(pass *analysis.Pass, fn *ast.FuncDecl) []types.Type {
	var list []types.Type
	if fn.Type.Results == nil {
		return nil
	}
	for _, field := range fn.Type.Results.List {
		t := pass.TypesInfo.TypeOf(field.Type)
		for range max(1, len(field.Names)) {
			list = append(list, t)
		}
	}
	return list
}

func ruleInfos() []rule.Info {
	all := goRules()
	infos := make([]rule.Info, 0, len(all))
	for _, entry := range all {
		infos = append(infos, entry.info)
	}
	return infos
}
