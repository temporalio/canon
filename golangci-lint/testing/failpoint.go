package testing

import (
	"fmt"
	"go/ast"
	"go/types"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
	"github.com/temporalio/lintx/internal/testsyntax"
)

type failpointsOverInterfacesSettings struct {
	// Pattern matches the names of fault-injection interfaces.
	Pattern string `json:"pattern"`
	// Failpoint is the failpoint package's import path, which is exempt, as
	// are packages whose name matches Pattern.
	Failpoint string `json:"failpoint"`
}

func failpointsOverInterfacesRule() syntax.Definition {
	info := rule.Info{
		ID: "failpoints-over-interfaces", Class: rule.Design, Family: "testing",
		Source:  conventionSource,
		Summary: "inject faults with failpoints, not ad-hoc test-only interfaces",
	}
	doc := `Flags interface types whose name says they inject faults: by default,
names containing fault (but not as part of default) or chaos, or inject
next to fail, failure, err or error, ignoring case (FaultInjector,
ChaosMonkey, ErrorInjector). Names that merely mention failures
(FailureConverter), defaults (DefaultProvider) or injection of something
else (hookInjector) are not flagged. Interfaces in the failpoint package and
in any package whose name matches the pattern (such as faultinjection) are
not flagged: they are a fault-injection facility, not an ad-hoc seam.
Interfaces that exist to inject faults should be failpoints instead. With no
"failpoint" package set there are no failpoints to use, and it checks
nothing.`
	defaults := failpointsOverInterfacesSettings{
		Pattern: `(?i)((^|[^e]|[^d]e)fault|chaos|(fail(ure)?|err(or)?)_?inject|inject\w*?(fail(ure)?|err(or)?))`,
	}
	return syntax.CompiledRule(info, doc, defaults, func(config failpointsOverInterfacesSettings) (check, error) {
		pattern, err := regexp.Compile(config.Pattern)
		if err != nil {
			return nil, setting.Invalid("pattern", fmt.Errorf("interface name pattern: %w", err))
		}
		return func(pass *analysis.Pass) {
			if config.Failpoint == "" || pass.Pkg.Path() == config.Failpoint || pattern.MatchString(pass.Pkg.Name()) {
				return
			}
			for _, source := range testsyntax.SourceFiles(pass) {
				reportFaultInterfaces(pass, source.File, pattern)
			}
		}, nil
	})
}

// reportFaultInterfaces flags the interfaces in file whose names match
// pattern.
func reportFaultInterfaces(pass *analysis.Pass, file *ast.File, pattern *regexp.Regexp) {
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.TypeSpec)
		if !ok {
			return true
		}
		if _, isInterface := spec.Type.(*ast.InterfaceType); isInterface && pattern.MatchString(spec.Name.Name) {
			pass.Reportf(spec.Pos(), "inject faults with a failpoint instead of interface %s", spec.Name.Name)
		}
		return true
	})
}

type failpointKeySettings struct {
	// Failpoint is the failpoint package's import path.
	Failpoint string `json:"failpoint"`
	// Key is the failpoint key type, written "path.Type".
	Key string `json:"key"`
}

func failpointKeyRule() syntax.Definition {
	info := rule.Info{
		ID: "failpoint-key-enum", Class: rule.Style, Family: "testing",
		Source:  conventionSource,
		Summary: "failpoint keys are constants of the failpoint key enum",
	}
	doc := `Flags a constant argument of the "key" type, written path.Type, passed
to a function or method of the "failpoint" package unless it names a
constant declared in the key type's own package. Literals, conversions
such as Key(3) and constants declared elsewhere are flagged; variables are
not. Until both settings are set, it checks nothing.`
	return syntax.SimpleRule(info, doc, failpointKeySettings{}, func(config failpointKeySettings) check {
		keyPackage := config.Key[:max(strings.LastIndex(config.Key, dot), 0)]
		return func(pass *analysis.Pass) {
			if config.Failpoint == "" || config.Key == "" {
				return
			}
			for _, source := range testsyntax.SourceFiles(pass) {
				testsyntax.ForEachCall(source.File, func(call *ast.CallExpr) {
					if calleePackage(pass.TypesInfo, call) != config.Failpoint {
						return
					}
					for _, arg := range call.Args {
						value := pass.TypesInfo.Types[arg]
						if value.Value != nil && testsyntax.TypeIs(value.Type, config.Key) && !enumConstant(pass.TypesInfo, arg, keyPackage) {
							pass.Reportf(arg.Pos(), "name the failpoint key with a constant of the %s enum", config.Key)
						}
					}
				})
			}
		}
	})
}

// enumConstant reports whether expr names a constant declared in the
// package with the given import path.
func enumConstant(info *types.Info, expr ast.Expr, path string) bool {
	var ident *ast.Ident
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		ident = expr
	case *ast.SelectorExpr:
		ident = expr.Sel
	default:
		return false
	}
	constant, ok := info.Uses[ident].(*types.Const)
	return ok && testsyntax.PackageOf(constant) == path
}

type failpointHandleSettings struct {
	// Failpoint is the failpoint package's import path.
	Failpoint string `json:"failpoint"`
	// Block names the functions that inject a blocking failpoint.
	Block []string `json:"block"`
	// Wait names the handle methods that wait for the failpoint.
	Wait []string `json:"wait"`
	// Disable names the handle methods that disable the failpoint.
	Disable []string `json:"disable"`
}

func failpointHandleRule() syntax.Definition {
	info := rule.Info{
		ID: "failpoint-handle-released", Class: rule.Bug, Family: "testing",
		Source:  conventionSource,
		Summary: "every blocking failpoint's handle is waited on and disabled",
	}
	doc := `Flags a call of a "block" function of the "failpoint" package whose
handle, the last result, is discarded, and a handle assigned to a variable
on which the enclosing function never calls a "wait" method or a "disable"
method. The settings name the package's functions and methods. Handles
stored in fields are not checked. With no "failpoint" package set, it
checks nothing.`
	defaults := failpointHandleSettings{}
	return syntax.SimpleRule(info, doc, defaults, func(config failpointHandleSettings) check {
		return func(pass *analysis.Pass) {
			for _, source := range testsyntax.SourceFiles(pass) {
				for _, decl := range source.File.Decls {
					if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
						config.checkHandles(pass, fn.Body)
					}
				}
			}
		}
	})
}

func (s failpointHandleSettings) blocks(info *types.Info, expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	callee := testsyntax.CalleeOf(info, call)
	return callee != nil && s.Failpoint != "" && testsyntax.PackageOf(callee) == s.Failpoint && slices.Contains(s.Block, callee.Name())
}

func (s failpointHandleSettings) checkHandles(pass *analysis.Pass, body *ast.BlockStmt) {
	ast.Inspect(body, func(node ast.Node) bool {
		switch statement := node.(type) {
		case *ast.ExprStmt:
			if s.blocks(pass.TypesInfo, statement.X) {
				pass.Reportf(statement.Pos(), "keep the failpoint handle so the test can wait on it and disable it")
			}
		case *ast.AssignStmt:
			if len(statement.Rhs) == 1 && s.blocks(pass.TypesInfo, statement.Rhs[0]) {
				s.checkHandle(pass, body, statement.Lhs[len(statement.Lhs)-1])
			}
		}
		return true
	})
}

func (s failpointHandleSettings) checkHandle(pass *analysis.Pass, body *ast.BlockStmt, handle ast.Expr) {
	ident, ok := handle.(*ast.Ident)
	if !ok {
		return
	}
	object := pass.TypesInfo.ObjectOf(ident)
	if object == nil {
		pass.Reportf(ident.Pos(), "keep the failpoint handle so the test can wait on it and disable it")
		return
	}
	if !callsMethod(pass.TypesInfo, body, object, s.Wait) {
		pass.Reportf(ident.Pos(), "the test never waits on failpoint handle %s", ident.Name)
	}
	if !callsMethod(pass.TypesInfo, body, object, s.Disable) {
		pass.Reportf(ident.Pos(), "the test never disables failpoint handle %s", ident.Name)
	}
}

// callsMethod reports whether code under root calls one of the named
// methods on the variable object.
func callsMethod(info *types.Info, root ast.Node, object types.Object, names []string) bool {
	found := false
	testsyntax.ForEachCall(root, func(call *ast.CallExpr) {
		selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || !slices.Contains(names, selector.Sel.Name) {
			return
		}
		receiver, ok := ast.Unparen(selector.X).(*ast.Ident)
		found = found || ok && info.ObjectOf(receiver) == object
	})
	return found
}

type failpointWaitContextSettings struct {
	// Failpoint is the failpoint package's import path.
	Failpoint string `json:"failpoint"`
}

func failpointWaitContextRule() syntax.Definition {
	info := rule.Info{
		ID: "failpoint-wait-context", Class: rule.Risk, Family: "testing",
		Source:  conventionSource,
		Summary: "a failpoint's Wait gets t.Context()",
	}
	doc := `Flags a call of a Wait method of a type in the "failpoint" package
whose first argument is not a call of the Context method of a type in the
testing package, such as t.Context() or s.T().Context(). With no
"failpoint" package set, it checks nothing.`
	return syntax.SimpleRule(info, doc, failpointWaitContextSettings{}, func(config failpointWaitContextSettings) check {
		return func(pass *analysis.Pass) {
			if config.Failpoint == "" {
				return
			}
			for _, source := range testsyntax.SourceFiles(pass) {
				testsyntax.ForEachCall(source.File, func(call *ast.CallExpr) {
					callee := testsyntax.CalleeOf(pass.TypesInfo, call)
					if callee == nil || callee.Name() != "Wait" || !strings.HasPrefix(testsyntax.Qualified(callee), config.Failpoint+dot) || len(call.Args) == 0 {
						return
					}
					if !testContext(pass.TypesInfo, call.Args[0]) {
						pass.Reportf(call.Args[0].Pos(), "pass t.Context() so the wait ends with the test")
					}
				})
			}
		}
	})
}

func testContext(info *types.Info, arg ast.Expr) bool {
	call, ok := ast.Unparen(arg).(*ast.CallExpr)
	if !ok {
		return false
	}
	callee := testsyntax.CalleeOf(info, call)
	return callee != nil && callee.Name() == "Context" && strings.HasPrefix(testsyntax.Qualified(callee), testingPackage+dot)
}
