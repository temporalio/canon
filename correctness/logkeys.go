package correctness

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
)

// The rule IDs whose analyzers need settings or shared code.
const (
	logKeyStyleID = "log-key-style"
	slogPath      = "log/slog"
	zapPath       = "go.uber.org/zap"
)

// keyStyle is a naming style for structured log keys.
type keyStyle string

// The key styles.
const (
	autoStyle  keyStyle = "auto"
	snakeStyle keyStyle = "snake"
	camelStyle keyStyle = "camel"
	kebabStyle keyStyle = "kebab"
	// neutralStyle keys, such as "id", fit every style.
	neutralStyle keyStyle = "neutral"
	// noStyle keys, such as "Bad-Key", fit none.
	noStyle keyStyle = "none"
)

// The positions of the first key-value argument of logging calls.
const (
	afterMessage = 1
	afterContext = 2
	afterLevel   = 3
)

func defaultKeyStyle() keyStyle { return autoStyle }

// keyStyleSettings configures the key style rule.
type keyStyleSettings struct {
	Style keyStyle `json:"style"`
}

// checkKeyStyleSettings rejects a style other than auto, snake, camel and
// kebab.
func checkKeyStyleSettings(value keyStyleSettings) error {
	if !slices.Contains([]keyStyle{autoStyle, snakeStyle, camelStyle, kebabStyle}, value.Style) {
		return setting.Invalid("style", fmt.Errorf("style %q is not auto, snake, camel or kebab", value.Style))
	}
	return nil
}

func classifyKey(key string) keyStyle {
	if len(key) == 0 || key[0] < 'a' || key[0] > 'z' || strings.HasSuffix(key, "_") || strings.HasSuffix(key, "-") ||
		strings.Contains(key, "__") || strings.Contains(key, "--") {
		return noStyle
	}
	var marks []keyStyle
	for _, char := range key {
		switch {
		case char >= 'A' && char <= 'Z':
			marks = append(marks, camelStyle)
		case char == '_':
			marks = append(marks, snakeStyle)
		case char == '-':
			marks = append(marks, kebabStyle)
		case (char < 'a' || char > 'z') && (char < '0' || char > '9'):
			return noStyle
		}
	}
	slices.Sort(marks)
	switch marks = slices.Compact(marks); len(marks) {
	case 0:
		return neutralStyle
	case 1:
		return marks[0]
	}
	return noStyle
}

func logSpecs() []spec {
	return []spec{
		newSpec("log-key-value", rule.Bug, "logging", "structured log calls use key-value pairs with constant keys",
			"For log/slog's Debug, Info, Warn, Error, their Context variants, Log, With and Group (functions and "+
				"*slog.Logger methods) and zap's SugaredLogger Debugw, Infow, Warnw, Errorw, DPanicw, Panicw, Fatalw "+
				"and With, walks the arguments after the message: slog.Attr and zap.Field values stand alone, every "+
				"other argument is a key that must be a constant string followed by a value. Also flags non-constant "+
				"keys given to slog's and zap's attribute and field constructors. Calls that spread a slice with ... "+
				"are skipped. A key forwarded from elsewhere is not flagged, since it is checked where it is chosen: "+
				"a parameter of an enclosing function (a wrapper such as NewStringTag(key, value string)), the "+
				"Key field of a slog.Attr or zap.Field (an adapter between the two), and x.Key or x.Key() "+
				"followed by x.Value or x.Value() as its value (an adapter from another key-value type, such as "+
				"zap.Any(t.Key(), t.Value())).").
			mirroring(rule.Whole("sloglint"), rule.Whole("loggercheck")).
			checking(checkLogKeyValue),
		newSpec(logKeyStyleID, rule.Style, "logging", "log keys use one naming style",
			"Classifies every constant key found by log-key-value as snake_case, camelCase, kebab-case, "+
				"any of them (one lowercase word) or none. Flags keys that fit no style, and keys of another style "+
				"than the configured one. Settings: {\"style\": \"auto\" | \"snake\" | \"camel\" | \"kebab\"}; "+
				"with auto, the default, the first key in the package that is not a single word sets the style.").
			mirroring(rule.Whole("sloglint")).
			configuring(func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, keyStyleSettings{Style: defaultKeyStyle()}, checkKeyStyleSettings)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, value keyStyleSettings) { checkLogKeyStyle(pass, value.Style) })
			}),
	}
}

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
func isStandalone(typ types.Type) bool {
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
	return ok && basic.Kind() == types.String && isStandalone(results.At(0).Type())
}

// logKeys calls key for every key argument of structured logging calls,
// with the value that follows it or nil, and dangling for every key that has
// no value.
func logKeys(pass *analysis.Pass, key func(expr, value ast.Expr, stack []ast.Node), dangling func(expr ast.Expr)) {
	starts := keyValueStarts()
	visit(pass, func(node ast.Node, stack []ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok || call.Ellipsis != token.NoPos {
			return
		}
		fn := calledFunc(pass, call)
		if isKeyedConstructor(fn) {
			key(call.Args[0], argAt(call.Args, 1), stack)
			return
		}
		start, ok := starts[funcPath(fn)]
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
			if isStandalone(pass.TypesInfo.TypeOf(arg)) {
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
func constantKey(pass *analysis.Pass, expr ast.Expr) (string, bool) {
	value := pass.TypesInfo.Types[expr].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(value), true
}

// isForwardedKey reports whether a key that is not constant was chosen
// elsewhere, where it is checked: it is a parameter of a function enclosing
// the stack, as in a wrapper such as NewStringTag(key, value string), the
// Key of an attribute or field, as in an adapter from slog to zap, or the
// Key of a key-value pair whose Value is the value, as in an adapter from
// another tag type, zap.Any(t.Key(), t.Value()).
func isForwardedKey(pass *analysis.Pass, stack []ast.Node, expr, value ast.Expr) bool {
	expr = ast.Unparen(expr)
	if holder, ok := memberOf(expr, "Key"); ok {
		other, paired := memberOf(value, "Value")
		return isStandalone(pass.TypesInfo.TypeOf(holder)) || paired && types.ExprString(other) == types.ExprString(holder)
	}
	obj, ok := objectOf(pass, expr)
	if !ok {
		return false
	}
	for _, node := range stack {
		var params *ast.FieldList
		switch fn := node.(type) {
		case *ast.FuncDecl:
			params = fn.Type.Params
		case *ast.FuncLit:
			params = fn.Type.Params
		default:
			continue
		}
		if obj.Pos() >= params.Pos() && obj.Pos() < params.End() {
			return true
		}
	}
	return false
}

// memberOf returns x when expr is x.name or x.name(), and reports whether
// it is.
func memberOf(expr ast.Expr, name string) (ast.Expr, bool) {
	if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok && len(call.Args) == 0 {
		expr = call.Fun
	}
	selector, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != name {
		return nil, false
	}
	return selector.X, true
}

func checkLogKeyValue(pass *analysis.Pass) {
	logKeys(pass, func(expr, value ast.Expr, stack []ast.Node) {
		if _, ok := constantKey(pass, expr); !ok && !isForwardedKey(pass, stack, expr, value) {
			pass.Reportf(expr.Pos(), "log key %s is not a constant string", types.ExprString(expr))
		}
	}, func(expr ast.Expr) {
		pass.Reportf(expr.Pos(), "log key %s has no value", types.ExprString(expr))
	})
}

func checkLogKeyStyle(pass *analysis.Pass, style keyStyle) {
	logKeys(pass, func(expr, _ ast.Expr, _ []ast.Node) {
		key, ok := constantKey(pass, expr)
		if !ok {
			return
		}
		got := classifyKey(key)
		if got == noStyle {
			pass.Reportf(expr.Pos(), "log key %q is not snake_case, camelCase or kebab-case", key)
			return
		}
		if got == neutralStyle {
			return
		}
		if style == autoStyle {
			style = got
		}
		if got != style {
			pass.Reportf(expr.Pos(), "log key %q is %s case but this package uses %s case", key, got, style)
		}
	}, func(ast.Expr) {})
}
