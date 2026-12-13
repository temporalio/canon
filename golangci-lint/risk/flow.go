package risk

import (
	"cmp"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/canon/internal/syntax"
)

// sinks names functions and methods by package path and name.
type sinks map[string][]string

// has reports whether call calls one of the named functions or methods.
func (s sinks) has(pass *analysis.Pass, call *ast.CallExpr) bool {
	callee, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || callee.Pkg() == nil {
		return false
	}
	for _, name := range s[callee.Pkg().Path()] {
		if callee.Name() == name {
			return true
		}
	}
	return false
}

// flow traces string constants matching a predicate through the local
// variables and constants of a set of files: which constants each
// expression may hold.
type flow struct {
	pass  *analysis.Pass
	match func(string) bool
	// held maps each variable or constant to the matching constants
	// assigned to it.
	held map[types.Object]map[syntax.Text]bool
}

// binding is a value assigned to, or declared as the initial value of, a
// variable or constant.
type testingBinding struct {
	name  *ast.Ident
	value ast.Expr
}

// bindings returns the bindings of plain identifiers in files.
func bindings(files []*ast.File) []testingBinding {
	var found []testingBinding
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			var names, values []ast.Expr
			switch node := node.(type) {
			case *ast.AssignStmt:
				names, values = node.Lhs, node.Rhs
			case *ast.ValueSpec:
				for _, name := range node.Names {
					names = append(names, name)
				}
				values = node.Values
			}
			for i, target := range names {
				if name, ok := target.(*ast.Ident); ok && len(values) == len(names) {
					found = append(found, testingBinding{name, values[i]})
				}
			}
			return true
		})
	}
	return found
}

// newFlow traces the constants matching match through the assignments and
// declarations in files, until no binding adds a constant.
func newFlow(pass *analysis.Pass, files []*ast.File, match func(string) bool) *flow {
	traced := &flow{pass: pass, match: match, held: map[types.Object]map[syntax.Text]bool{}}
	all := bindings(files)
	for changed := true; changed; {
		changed = false
		for _, each := range all {
			changed = traced.bind(pass.TypesInfo.ObjectOf(each.name), each.value) || changed
		}
	}
	return traced
}

// bind records the matching constants value may hold as held by object,
// and reports whether any was new.
func (f *flow) bind(object types.Object, value ast.Expr) bool {
	added := false
	for _, origin := range f.origins(value) {
		if f.held[object] == nil {
			f.held[object] = map[syntax.Text]bool{}
		}
		added = added || !f.held[object][origin]
		f.held[object][origin] = true
	}
	return added
}

// origins returns the matching constants expr may hold: expr itself when it
// is a matching string constant, what a variable or constant was assigned,
// and the start of a concatenation, fmt.Sprintf format or path join.
func (f *flow) origins(expr ast.Expr) []syntax.Text {
	expr = ast.Unparen(expr)
	if value := f.pass.TypesInfo.Types[expr].Value; value != nil && value.Kind() == constant.String {
		if f.match(constant.StringVal(value)) {
			return []syntax.Text{{Pos: expr.Pos(), Value: constant.StringVal(value)}}
		}
		return nil
	}
	switch expr := expr.(type) {
	case *ast.Ident:
		var found []syntax.Text
		for origin := range f.held[f.pass.TypesInfo.ObjectOf(expr)] {
			found = append(found, origin)
		}
		return found
	case *ast.BinaryExpr:
		if expr.Op == token.ADD {
			return f.origins(expr.X)
		}
	case *ast.CallExpr:
		if prefixing().has(f.pass, expr) && len(expr.Args) > 0 {
			return f.origins(expr.Args[0])
		}
	}
	return nil
}

// prefixing returns the functions whose result starts with their first
// argument.
func prefixing() sinks {
	return sinks{
		"fmt":           {"Sprintf"},
		"path":          {"Join"},
		"path/filepath": {"Join"},
	}
}

// reached returns, once each and in source order, the matching constants
// in files that reach an argument of a call to one of calls or one of the
// values fields picks out of a composite literal.
func (f *flow) reached(files []*ast.File, calls sinks, fields func(*ast.CompositeLit) []ast.Expr) []syntax.Text {
	seen := map[syntax.Text]bool{}
	var found []syntax.Text
	add := func(expr ast.Expr) {
		for _, origin := range f.origins(expr) {
			if !seen[origin] {
				seen[origin] = true
				found = append(found, origin)
			}
		}
	}
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.CallExpr:
				if calls.has(f.pass, node) {
					for _, arg := range node.Args {
						add(arg)
					}
				}
			case *ast.CompositeLit:
				for _, value := range fields(node) {
					add(value)
				}
			}
			return true
		})
	}
	slices.SortFunc(found, func(a, b syntax.Text) int { return cmp.Compare(a.Pos, b.Pos) })
	return found
}
