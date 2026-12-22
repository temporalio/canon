package design

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/setting"
	"github.com/temporalio/canon/internal/syntax"
)

const coreNoConcurrencyID = "core-no-concurrency"

func coreNoConcurrencyRule() syntax.Definition {
	info := rule.Info{
		ID:      coreNoConcurrencyID,
		Family:  "core",
		Source:  "Functional core, imperative shell",
		Class:   rule.Design,
		Summary: "core packages do not start goroutines or synchronize; the shell owns concurrency",
	}
	return syntax.Definition{Info: info, Build: func() *analysis.Analyzer {
		analyzer := syntax.NewAnalyzer(info,
			"Checks goroutines, channels, select, and synchronization in production code in packages matching core-dirs (default internal/domain). "+
				"Allows sync.Once, sync.OnceFunc, sync.OnceValue, and sync.OnceValues.", nil)
		settings := setting.PlainFlags(analyzer, defaultCoreDirs(), nil)
		analyzer.Run = setting.Run(settings, checkCoreNoConcurrency)
		return analyzer
	}}
}

func checkCoreNoConcurrency(pass *analysis.Pass, settings coreDirs) {
	pkg := pass.Pkg.Path()
	if module := syntax.ModulePath(pass); module == "" || !settings.isCore(rule.ImportPath(pkg).Within(module)) {
		return
	}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		for node := range ast.Preorder(file) {
			if action := coreConcurrencyAction(pass.TypesInfo, node); action != "" {
				pass.Reportf(node.Pos(), "core package %s %s; let the shell run work concurrently and pass the results in (core_no_concurrency)", pkg, action)
			}
		}
	}
}

func coreConcurrencyAction(info *types.Info, node ast.Node) string {
	switch node := node.(type) {
	case *ast.GoStmt:
		return "starts a goroutine"
	case *ast.ChanType:
		return "uses a channel type"
	case *ast.SendStmt:
		return "sends on a channel"
	case *ast.UnaryExpr:
		if node.Op == token.ARROW {
			return "receives from a channel"
		}
	case *ast.RangeStmt:
		if _, ok := info.TypeOf(node.X).Underlying().(*types.Chan); ok {
			return "ranges over a channel"
		}
	case *ast.SelectStmt:
		return "uses select"
	case *ast.Ident:
		if obj := info.Uses[node]; isCoreSynchronization(obj) {
			return "uses " + obj.Pkg().Path() + "." + obj.Name()
		}
	}
	return ""
}

func isCoreSynchronization(obj types.Object) bool {
	if obj == nil || obj.Pkg() == nil {
		return false
	}
	pkg := obj.Pkg().Path()
	if pkg != "sync" {
		return pkg == "sync/atomic" || strings.HasPrefix(pkg, "golang.org/x/sync/")
	}
	switch obj.Name() {
	case "Once", "OnceFunc", "OnceValue", "OnceValues":
		return false
	case "Do":
		if fn, ok := obj.(*types.Func); ok && fn.Signature().Recv() != nil {
			receiver := types.Unalias(fn.Signature().Recv().Type())
			if ptr, ok := receiver.(*types.Pointer); ok {
				receiver = types.Unalias(ptr.Elem())
			}
			recv, ok := receiver.(*types.Named)
			if ok && recv.Obj().Name() == "Once" {
				return false
			}
		}
	}
	return true
}
