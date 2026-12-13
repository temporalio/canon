package bug

import (
	"go/ast"
	"go/constant"
	"go/types"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/protosyntax"
	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/syntax"
)

// timeFieldPattern matches the Go name of a proto field holding a wall-clock
// instant.
var timeFieldPattern = regexp.MustCompile(`(Time|Timestamp|Started|At)$`)

const getPrefix = "Get"

// timeUnixNanosRule describes the rule that proto time fields convert only with time.Unix(0, ns) and t.UnixNano().
func timeUnixNanosRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "proto-time-unix-nanos", Family: "proto", Source: protosyntax.ConventionSource, Class: rule.Bug, Summary: "proto time fields convert only with time.Unix(0, ns) and t.UnixNano()"},
		Details: "A proto time field is an int64 field of a proto message whose name ends in Time, Timestamp, " +
			"Started or At, or its Get method. Flags such a field as time.Unix's seconds, as its nanoseconds " +
			"with non-zero seconds, or as the argument of time.UnixMilli or time.UnixMicro, and flags " +
			"assigning t.Unix(), t.UnixMilli() or t.UnixMicro() to one.",
		Check: checkUnixNanos,
	}
}

// timeFields recognizes proto time fields.
type timeFields struct {
	pass *analysis.Pass
	// name matches the name of a time field.
	name *regexp.Regexp
}

// is reports whether expr is a proto time field or its getter call.
func (f timeFields) is(expr ast.Expr) bool {
	var owner ast.Expr
	var name string
	switch node := ast.Unparen(expr).(type) {
	case *ast.SelectorExpr:
		owner, name = node.X, node.Sel.Name
	case *ast.CallExpr:
		selector, ok := node.Fun.(*ast.SelectorExpr)
		if !ok || !strings.HasPrefix(selector.Sel.Name, getPrefix) {
			return false
		}
		owner, name = selector.X, strings.TrimPrefix(selector.Sel.Name, getPrefix)
	default:
		return false
	}
	return protosyntax.IsProtoMessage(f.pass.TypesInfo.TypeOf(owner)) && f.name.MatchString(name) &&
		types.Identical(f.pass.TypesInfo.TypeOf(expr), types.Typ[types.Int64])
}

func (f timeFields) mentioned(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if expr, ok := n.(ast.Expr); ok && f.is(expr) {
			found = true
		}
		return !found
	})
	return found
}

func isTimeFunc(pass *analysis.Pass, call *ast.CallExpr, names ...string) bool {
	callee := syntax.CallObject(pass, call)
	if callee == nil || callee.Pkg() == nil || callee.Pkg().Path() != "time" {
		return false
	}
	return slices.Contains(names, callee.Name())
}

func checkUnixNanos(pass *analysis.Pass) {
	fields := timeFields{pass: pass, name: timeFieldPattern}
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.CallExpr:
				fields.checkCall(node)
			case *ast.AssignStmt:
				for i, lhs := range node.Lhs {
					if i < len(node.Rhs) && fields.is(lhs) {
						reportSecondsAssignment(pass, node.Rhs[i])
					}
				}
			case *ast.CompositeLit:
				fields.checkLiteral(node)
			}
			return true
		})
	}
}

func (f timeFields) checkCall(call *ast.CallExpr) {
	const (
		message = "proto time fields hold nanoseconds since the epoch; use time.Unix(0, ns)"
		// unixArgs is the number of arguments time.Unix takes.
		unixArgs = 2
	)
	switch {
	case isTimeFunc(f.pass, call, "UnixMilli", "UnixMicro") && len(call.Args) == 1 && f.mentioned(call.Args[0]):
		f.pass.Reportf(call.Pos(), message)
	case !isTimeFunc(f.pass, call, "Unix") || len(call.Args) != unixArgs:
		return
	case f.mentioned(call.Args[0]):
		f.pass.Reportf(call.Pos(), message)
	case f.mentioned(call.Args[1]) && !isNumericZero(f.pass, call.Args[0]):
		f.pass.Reportf(call.Pos(), message)
	}
}

func isNumericZero(pass *analysis.Pass, expr ast.Expr) bool {
	value := pass.TypesInfo.Types[expr].Value
	return value != nil && constant.Sign(value) == 0
}

func reportSecondsAssignment(pass *analysis.Pass, rhs ast.Expr) {
	call, ok := ast.Unparen(rhs).(*ast.CallExpr)
	if !ok {
		return
	}
	callee := syntax.CallObject(pass, call)
	if callee != nil && slices.Contains([]string{"time.Time.Unix", "time.Time.UnixMilli", "time.Time.UnixMicro"}, syntax.FunctionPath(callee)) {
		pass.Reportf(call.Pos(), "proto time fields hold nanoseconds; use t.UnixNano()")
	}
}

func (f timeFields) checkLiteral(literal *ast.CompositeLit) {
	if !protosyntax.IsProtoMessage(f.pass.TypesInfo.TypeOf(literal)) {
		return
	}
	for _, element := range literal.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := pair.Key.(*ast.Ident)
		if ok && f.name.MatchString(key.Name) && types.Identical(f.pass.TypesInfo.TypeOf(pair.Key), types.Typ[types.Int64]) {
			reportSecondsAssignment(f.pass, pair.Value)
		}
	}
}
