package risk

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/canon/internal/syntax"
)

const contextSuffix = "Context"

// contextFreeCalls are the context constructors that carry no deadline.
func contextFreeCalls() []syntax.Qualified {
	return []syntax.Qualified{{Package: contextContextPath, Name: "Background"}, {Package: contextContextPath, Name: "TODO"}}
}

func checkDBContext(pass *analysis.Pass) {
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch method := typeutil.Callee(pass.TypesInfo, call).(type) {
			case *types.Func:
				checkSQLCall(pass, call, method)
			}
			return true
		})
	}
}

func checkSQLCall(pass *analysis.Pass, call *ast.CallExpr, method *types.Func) {
	receiver := method.Signature().Recv()
	if receiver == nil || method.Pkg() == nil || method.Pkg().Path() != sqlPath {
		return
	}
	name := method.Name()
	variant, _, _ := types.LookupFieldOrMethod(receiver.Type(), true, method.Pkg(), name+contextSuffix)
	if variant != nil {
		pass.Reportf(call.Pos(), "use %s%s with a context that has a deadline", name, contextSuffix)
		return
	}
	if !strings.HasSuffix(name, contextSuffix) || len(call.Args) == 0 {
		return
	}
	argument, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if !ok {
		return
	}
	for _, free := range contextFreeCalls() {
		if syntax.Called(free, pass, argument) {
			pass.Reportf(argument.Pos(), "pass %s a context with a deadline, not context.%s()", name, free.Name)
		}
	}
}
