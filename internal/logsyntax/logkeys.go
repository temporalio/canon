package logsyntax

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

const slogPath = "log/slog"

const zapPath = "go.uber.org/zap"

// The positions of the first key-value argument of logging calls.
const afterMessage = 1

const afterContext = 2

const afterLevel = 3

// keyValueStarts maps each structured logging function and method to the
// index of its first key-value argument.
func keyValueStarts() map[string]int {
	starts := map[string]int{slogPath + ".Group": afterMessage, slogPath + ".With": 0}
	for _, prefix := range []string{slogPath + dot, slogPath + dot + "Logger" + dot} {
		for _, level := range []string{"Debug", "Info", "Warn", errorMethod} {
			starts[prefix+level] = afterMessage
			starts[prefix+level+"Context"] = afterContext
		}
		starts[prefix+"Log"] = afterLevel
	}
	starts[slogPath+".Logger.With"] = 0
	for _, level := range []string{"Debug", "Info", "Warn", errorMethod, "DPanic", "Panic", "Fatal"} {
		starts[zapPath+".SugaredLogger."+level+"w"] = afterMessage
	}
	starts[zapPath+".SugaredLogger.With"] = 0
	return starts
}

// isStandalone reports whether a logging argument of type typ carries its
// own key.
func IsStandalone(typ types.Type) bool {
	return isNamed(typ, slogPath+".Attr") || isNamed(typ, zapPath+"/zapcore.Field")
}

// isKeyedConstructor reports whether fn builds a slog.Attr or zap.Field from
// a key and a value.
func isKeyedConstructor(fn *types.Func) bool {
	if fn == nil || fn.Pkg() == nil || fn.Signature().Recv() != nil {
		return false
	}
	path := fn.Pkg().Path()
	params, results := fn.Signature().Params(), fn.Signature().Results()
	if path != slogPath && path != zapPath || params.Len() == 0 || results.Len() != 1 {
		return false
	}
	basic, ok := params.At(0).Type().(*types.Basic)
	return ok && basic.Kind() == types.String && IsStandalone(results.At(0).Type())
}

// logKeys calls key for every key argument of structured logging calls,
// with the value that follows it or nil, and dangling for every key that has
// no value.
func LogKeys(pass *analysis.Pass, key func(expr, value ast.Expr, stack []ast.Node), dangling func(expr ast.Expr)) {
	starts := keyValueStarts()
	syntax.Visit(pass, func(node ast.Node, stack []ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok || call.Ellipsis != token.NoPos {
			return
		}
		fn := syntax.CalleeFunc(pass, call)
		if isKeyedConstructor(fn) {
			key(call.Args[0], argAt(call.Args, 1), stack)
			return
		}
		start, ok := starts[syntax.QualifiedFuncPath(fn)]
		if !ok || start > len(call.Args) {
			return
		}
		// Arguments from start alternate key and value, except that an
		// attribute or field stands alone.
		valueNext := false
		rest := call.Args[start:]
		for offset, arg := range rest {
			if valueNext {
				valueNext = false
				continue
			}
			if IsStandalone(pass.TypesInfo.TypeOf(arg)) {
				continue
			}
			key(arg, argAt(rest, offset+1), stack)
			if offset == len(rest)-1 {
				dangling(arg)
			}
			valueNext = true
		}
	})
}

// argAt returns args[index], or nil when there is none.
func argAt(args []ast.Expr, index int) ast.Expr {
	if index < len(args) {
		return args[index]
	}
	return nil
}

// constantKey returns the value of a constant string key.
func ConstantKey(pass *analysis.Pass, expr ast.Expr) (string, bool) {
	value := pass.TypesInfo.Types[expr].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(value), true
}
