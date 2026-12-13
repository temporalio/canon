package risk

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

// timeUsage is what the package's code shows about the numbers that hold
// time: spans, instants, and the boundaries where a span enters or leaves
// time.Duration.
type timeUsage struct {
	pass *analysis.Pass
	// spans hold a span of time: converted to time.Duration, computed from
	// one, or compared with, added to or assigned another span.
	spans map[types.Object]bool
	// instants hold a point in time: passed to time.Unix or time.Date,
	// computed by time.Time's Unix methods, or compared with or assigned
	// another instant.
	instants map[types.Object]bool
	// converted are converted to a time.Duration.
	converted map[types.Object]bool
	// relations are the pairs of expressions that hold the same quantity.
	relations []relation
	// sums are the operands of additions and subtractions.
	sums []comparisonOperands
	// stores are the values assigned to each variable or field.
	stores map[types.Object][]ast.Expr
	// fromOutside are the local variables given the result of another
	// package's function declared to return a plain number, or whose
	// address is passed to another package's function to fill.
	fromOutside map[types.Object]bool
}

// comparisonOperands are the two sides of an addition or subtraction.
type comparisonOperands struct{ left, right ast.Expr }

// relation is a pair of expressions, or an expression and a parameter, that
// hold the same quantity: compared, assigned, or passed.
type relation struct {
	left, right ast.Expr
	// param is the parameter right is passed to, when right is nil.
	param types.Object
}

// newTimeUsage reads the package's code.
func newTimeUsage(pass *analysis.Pass) *timeUsage {
	usage := &timeUsage{
		pass:        pass,
		spans:       map[types.Object]bool{},
		instants:    unixInstants(pass),
		converted:   convertedToDuration(pass),
		stores:      map[types.Object][]ast.Expr{},
		fromOutside: map[types.Object]bool{},
	}
	for obj := range usage.converted {
		usage.spans[obj] = true
	}
	eachAssignment(pass, func(target, value ast.Expr) {
		usage.relations = append(usage.relations, relation{left: target, right: value})
		if obj := usage.objectOf(target); obj != nil {
			usage.stores[obj] = append(usage.stores[obj], value)
		}
	})
	syntax.EachCall(pass, usage.call)
	usage.read()
	usage.spread()
	return usage
}

// objectOf returns the variable or field an expression names, looking
// through conversions, or nil.
func (u *timeUsage) objectOf(expr ast.Expr) types.Object {
	switch expr := convertedOperand(u.pass, expr).(type) {
	case *ast.Ident:
		return syntax.IdentObject(u.pass, expr)
	case *ast.SelectorExpr:
		return u.pass.TypesInfo.Uses[expr.Sel]
	}
	return nil
}

// call records what a call shows: the parameters of the package's own
// functions its arguments are passed to, testify's comparisons, the
// instants time.Date takes, and the variables other packages fill.
func (u *timeUsage) call(call *ast.CallExpr) {
	fn := syntax.CalleeFunc(u.pass, call)
	switch {
	case fn == nil:
		return
	case syntax.IsPackageFunc(fn, timeTimePath, "Date"):
		for _, arg := range call.Args[:len(call.Args)-1] {
			u.mark(u.instants, arg)
		}
	case fn.Pkg() == u.pass.Pkg:
		params := fn.Origin().Signature().Params()
		for index, arg := range call.Args[:min(len(call.Args), params.Len())] {
			u.relations = append(u.relations, relation{left: arg, param: params.At(index)})
		}
	case isTestifyComparison(fn):
		first := 0
		if fn.Signature().Recv() == nil {
			first = 1
		}
		if len(call.Args)-first >= 2 {
			u.relations = append(u.relations, relation{left: call.Args[first], right: call.Args[first+1]})
		}
	default:
		for _, arg := range call.Args {
			if unary, ok := ast.Unparen(arg).(*ast.UnaryExpr); ok && unary.Op == token.AND {
				u.markLocal(u.fromOutside, unary.X)
			}
		}
	}
}

// isTestifyComparison reports whether fn is one of testify's assertions
// that compare two values, as assert.Equal(t, want, got) or
// s.Less(a, b) do.
func isTestifyComparison(fn *types.Func) bool {
	switch fn.Name() {
	case "Equal", "EqualValues", "NotEqual", "Greater", "GreaterOrEqual", "Less", "LessOrEqual":
		return fn.Pkg() != nil && (fn.Pkg().Path() == assertPath || fn.Pkg().Path() == requirePath)
	}
	return false
}

// read records the comparisons, additions and subtractions of the code,
// and the local variables given another package's plain number.
func (u *timeUsage) read() {
	for _, file := range syntax.Handwritten(u.pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.BinaryExpr:
				if slices.Contains([]token.Token{token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ}, node.Op) {
					u.relations = append(u.relations, relation{left: node.X, right: node.Y})
				}
				if node.Op == token.ADD || node.Op == token.SUB {
					u.sums = append(u.sums, comparisonOperands{left: node.X, right: node.Y})
				}
			case *ast.AssignStmt:
				u.assignment(node)
			case *ast.KeyValueExpr:
				if field := u.objectOf(node.Key); field != nil {
					u.stores[field] = append(u.stores[field], node.Value)
				}
			}
			return true
		})
	}
}

// assignment records an addition or subtraction assignment as a sum, and
// the local variables an assignment gives another package's plain number.
func (u *timeUsage) assignment(assign *ast.AssignStmt) {
	if assign.Tok == token.ADD_ASSIGN || assign.Tok == token.SUB_ASSIGN {
		u.sums = append(u.sums, comparisonOperands{left: assign.Lhs[0], right: assign.Rhs[0]})
		return
	}
	if len(assign.Rhs) != 1 {
		return
	}
	call, ok := ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
	if !ok {
		return
	}
	fn := syntax.CalleeFunc(u.pass, call)
	if fn == nil || fn.Pkg() == u.pass.Pkg {
		return
	}
	results := fn.Origin().Signature().Results()
	for index, target := range assign.Lhs[:min(len(assign.Lhs), results.Len())] {
		if basic, ok := results.At(index).Type().(*types.Basic); ok && basic.Info()&types.IsNumeric != 0 {
			u.markLocal(u.fromOutside, target)
		}
	}
}

// mark adds the variable or field an expression names to set.
func (u *timeUsage) mark(set map[types.Object]bool, expr ast.Expr) bool {
	obj := u.objectOf(expr)
	if obj == nil || set[obj] {
		return false
	}
	set[obj] = true
	return true
}

// markLocal adds the local variable an expression names to set.
func (u *timeUsage) markLocal(set map[types.Object]bool, expr ast.Expr) {
	if v, ok := u.objectOf(expr).(*types.Var); ok && v.Parent() != u.pass.Pkg.Scope() && !v.IsField() {
		set[v] = true
	}
}

// isSpan reports whether an expression holds a span: it is computed from a
// time.Duration, names a variable that holds a span, or subtracts one
// instant from another.
func (u *timeUsage) isSpan(expr ast.Expr) bool {
	if sum, ok := convertedOperand(u.pass, expr).(*ast.BinaryExpr); ok && sum.Op == token.SUB && u.isInstant(sum.X) && u.isInstant(sum.Y) {
		return true
	}
	return convertsDuration(u.pass, expr) || u.spans[u.objectOf(expr)]
}

// isInstant reports whether an expression holds an instant: it calls one
// of time.Time's Unix methods, names a variable that holds an instant, or
// moves an instant by something that is not one.
func (u *timeUsage) isInstant(expr ast.Expr) bool {
	if sum, ok := convertedOperand(u.pass, expr).(*ast.BinaryExpr); ok && (sum.Op == token.ADD || sum.Op == token.SUB) {
		return u.isInstant(sum.X) != u.isInstant(sum.Y) && (sum.Op == token.ADD || u.isInstant(sum.X))
	}
	return callsUnixMethod(u.pass, expr) || u.instants[u.objectOf(expr)]
}

// callsUnixMethod reports whether an expression calls one of time.Time's
// methods that count its distance from the Unix epoch, such as Unix.
func callsUnixMethod(pass *analysis.Pass, expr ast.Expr) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			fn := syntax.CalleeFunc(pass, call)
			found = found || fn != nil && isTimeMethod(fn) && slices.Contains([]string{"Unix", "UnixMilli", "UnixMicro", "UnixNano"}, fn.Name())
		}
		return !found
	})
	return found
}

// isTimeMethod reports whether fn is a method of time.Time.
func isTimeMethod(fn *types.Func) bool {
	recv := fn.Signature().Recv()
	if recv == nil {
		return false
	}
	named, _ := recv.Type().(*types.Named)
	return named != nil && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == timeTimePath && named.Obj().Name() == "Time"
}

// spread follows spans and instants through the relations until nothing
// changes: what holds the same quantity as a span is a span, and likewise
// for instants. A span added to, or subtracted from, something that is not
// an instant makes it a span.
func (u *timeUsage) spread() {
	for changed := true; changed; {
		changed = false
		for _, rel := range u.relations {
			for _, set := range []struct {
				objects map[types.Object]bool
				holds   func(ast.Expr) bool
			}{{u.spans, u.isSpan}, {u.instants, u.isInstant}} {
				changed = u.relate(rel, set.objects, set.holds) || changed
			}
		}
		for _, sum := range u.sums {
			for _, pair := range []comparisonOperands{sum, {left: sum.right, right: sum.left}} {
				if u.isSpan(pair.left) && !u.isInstant(pair.right) {
					changed = u.mark(u.spans, pair.right) || changed
				}
			}
		}
	}
}

// relate adds to set the side of a relation that the other side's quantity
// makes one of set's, and reports whether set changed.
func (u *timeUsage) relate(rel relation, set map[types.Object]bool, holds func(ast.Expr) bool) bool {
	if rel.right == nil {
		if set[rel.param] {
			return u.mark(set, rel.left)
		}
		if holds(rel.left) {
			set[rel.param] = true
			return true
		}
		return false
	}
	changed := false
	if holds(rel.left) {
		changed = u.mark(set, rel.right)
	}
	if holds(rel.right) {
		changed = u.mark(set, rel.left) || changed
	}
	return changed
}

// compound reports whether a variable is given a product of a span and a
// number that is neither a span nor a constant, such as a size, or such a
// number divided by a span, and never a span: it holds a quantity like
// byte-seconds or bytes per second, not a span. A span divided by a count,
// such as an average, is still a span.
func (u *timeUsage) compound(obj types.Object) bool {
	values := u.stores[obj]
	return !slices.ContainsFunc(values, u.isSpan) && slices.ContainsFunc(values, func(value ast.Expr) bool {
		binary, ok := convertedOperand(u.pass, value).(*ast.BinaryExpr)
		return ok && (binary.Op == token.MUL && u.scales(binary.X, binary.Y) || u.scales(binary.Y, binary.X) &&
			(binary.Op == token.MUL || binary.Op == token.QUO))
	})
}

// scales reports whether span is a span and other a number that is neither
// a span nor a constant.
func (u *timeUsage) scales(span, other ast.Expr) bool {
	return u.isSpan(span) && !u.isSpan(other) && u.pass.TypesInfo.Types[other].Value == nil
}

// boundary reports whether a local variable holds a span only on its way
// into or out of a time.Duration: assigned a value computed from one, as in
// ttl := int64(time.Until(expiry).Seconds()), for an outside interface
// that takes the number; or given an outside interface's number, by its
// result or by filling the variable, that the code converts to one, as in
// n, err := strconv.Atoi(s) before time.Duration(n) * time.Second.
func (u *timeUsage) boundary(v *types.Var) bool {
	if v.Parent() == u.pass.Pkg.Scope() || v.IsField() {
		return false
	}
	return slices.ContainsFunc(u.stores[v], func(value ast.Expr) bool { return convertsDuration(u.pass, value) }) ||
		u.fromOutside[v] && u.converted[v]
}

// wireTags are the struct tag keys of encodings that fix a field's type.
func wireTags() []string {
	return []string{"json", "yaml", "toml", "xml", "protobuf", "mapstructure", "bson", "msgpack"}
}

// encodingPackages are the import paths of packages that encode and decode
// values, whose fields' types the format then fixes.
func encodingPackages() []string {
	return []string{
		"encoding/json", "encoding/xml", "encoding/gob",
		"gopkg.in/yaml.v2", "gopkg.in/yaml.v3", "go.yaml.in/yaml/v2", "go.yaml.in/yaml/v3", "sigs.k8s.io/yaml",
		"github.com/BurntSushi/toml", "github.com/pelletier/go-toml", "github.com/pelletier/go-toml/v2",
	}
}

// wireFields returns the fields of the package whose type a wire format
// fixes: those with an encoding's struct tag, and those of struct types,
// and of struct types nested in their fields, that the package passes, or
// whose address it passes, to an encoding package.
func wireFields(pass *analysis.Pass) map[*types.Var]bool {
	wire := map[*types.Var]bool{}
	var encoded func(t types.Type)
	seen := map[types.Type]bool{}
	encoded = func(t types.Type) {
		for {
			switch inner := t.(type) {
			case *types.Pointer:
				t = inner.Elem()
				continue
			case *types.Slice:
				t = inner.Elem()
				continue
			case *types.Array:
				t = inner.Elem()
				continue
			case *types.Map:
				t = inner.Elem()
				continue
			}
			break
		}
		if seen[t] {
			return
		}
		seen[t] = true
		structure, ok := t.Underlying().(*types.Struct)
		if !ok {
			return
		}
		for field := range structure.Fields() {
			wire[field] = true
			encoded(field.Type())
		}
	}
	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.StructType:
				structure, ok := pass.TypesInfo.TypeOf(node).(*types.Struct)
				if !ok {
					return true
				}
				for i := range structure.NumFields() {
					tag := reflect.StructTag(structure.Tag(i))
					if slices.ContainsFunc(wireTags(), func(key string) bool {
						value, ok := tag.Lookup(key)
						return ok && value != "-"
					}) {
						wire[structure.Field(i)] = true
					}
				}
			case *ast.CallExpr:
				fn := syntax.CalleeFunc(pass, node)
				if fn != nil && fn.Pkg() != nil && slices.Contains(encodingPackages(), fn.Pkg().Path()) {
					for _, arg := range node.Args {
						encoded(pass.TypesInfo.TypeOf(arg))
					}
				}
			}
			return true
		})
	}
	return wire
}
