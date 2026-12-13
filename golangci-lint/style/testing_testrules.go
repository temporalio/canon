package style

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

const requirePath = "github.com/stretchr/testify/require"

const assertPath = "github.com/stretchr/testify/assert"

const cmpPath = "github.com/google/go-cmp/cmp"

// tableThreshold is how many statements may repeat the same logic with
// different inputs before a test should be table-driven.
const tableThreshold = 3

// testTableDrivenDoc explains what test-table-driven flags.
const testTableDrivenDoc = "Flags a Test function when three or more of its top-level statements have the same shape, call code " +
	"under test, and differ in their literal inputs: the same logic run on many inputs. A statement's shape is its " +
	"syntax, function literal bodies included, with literal values left out, so subtests that run different code " +
	"have different shapes. Code under test is any function or method other than test helpers declared in _test.go " +
	"files and those of packages that support tests: testing, testify, go-cmp, gomock and protocmp. Statements " +
	"that differ in anything but literals, such as assertions on different fields or calls to different methods, " +
	"have different shapes. Their inputs are the literals in the arguments of their calls of code under test, so a " +
	"literal that only picks which result to look at, such as the key in f[\"phase\"].AsString(), is not an input: " +
	"statements that call it identically and differ only in an expected value, such as assert.Equal(t, 0, " +
	"counter.Load()) and then assert.Equal(t, 1, counter.Load()), observe one thing change rather than run it on " +
	"different inputs. Not counted: statements that set a mock's expectations (they call a method named EXPECT or use a recorder saved from one), " +
	"and statements of a scenario, whose steps depend on the state the previous ones left, so they are not " +
	"independent cases: a statement of another shape between the first and last of them calls a method on, or " +
	"reads, such as require.Len(t, c.Slots, 1) between c.Release calls, a receiver rooted in the same variable " +
	"as theirs, or in a variable derived from it by an assignment such as " +
	"capture := handler.StartCapture(), as Put calls do between Get calls on a cache, or assigns a variable they " +
	"read; the methods counted are those of code under test and of test helpers, such as an assertion method on a " +
	"test suite, and a call of a function variable counts as a call on what it was derived from, as done2(nil) " +
	"does on the tracker of done2 := s.tracker.Track(2) between s.assertMin calls; each calls, on a receiver " +
	"rooted in the same variable, a method of code under test that may change it, and is more than that call, " +
	"as assert.Equal(t, int64(5), c.GetPass(\"one\", 4)) after assert.Equal(t, int64(1), c.GetPass(\"one\", 1)) " +
	"observes a count the first call added to; a method may change its receiver when it has a pointer receiver " +
	"and its body assigns, increments or decrements through the receiver or calls a method on it, or the " +
	"package does not have its body; one of them assigns a variable " +
	"a later one reads, as in data = apply(data, 1) and then data = apply(data, 2); or each is nothing but a call " +
	"of code under test acting on one thing, a method's receiver or an argument that is a variable of a type other " +
	"than a basic one, such as m.Set(1, 1) on m or ContextCounterAdd(ctx, name, 100) on ctx, and a later statement " +
	"calls code under test on it or reads a field that the package-local function body writes through that receiver " +
	"or argument, so they build the state it observes."

// testCompareCmpDoc explains what test-compare-cmp flags.
const testCompareCmpDoc = "In _test.go files, flags reflect.DeepEqual; an if condition that guards a test failure and joins two or more comparisons of the same " +
	"field on two values (a.F != b.F || a.G != b.G); and cmp.Diff or cmp.Equal on protocol buffer messages (values " +
	"with a ProtoReflect method) without a protocmp.Transform option. An option counts as one when it may hold " +
	"protocmp.Transform(): it calls it, or is a variable whose assigned values may, as protoOpts := " +
	"[]cmp.Option{protocmp.Transform()} passed as protoOpts... does, or calls a function of the package that may " +
	"return it; a parameter, a field, another package's variable, or a call of another package's function other " +
	"than go-cmp's own may, since its value is not seen. Field comparisons in a mock argument " +
	"matcher's Matches(x any) bool method are not flagged, since such a matcher exists to match some fields on " +
	"purpose; reflect.DeepEqual there still is. Explicit testing or testify failure calls count directly or through " +
	"statically resolved helpers declared in the package."

func checkTableDriven(pass *analysis.Pass) {
	for _, file := range syntax.Tests(pass.Fset, pass.Files) {
		for _, decl := range file.Decls {
			fn, _ := decl.(*ast.FuncDecl)
			if fn == nil || fn.Body == nil || !strings.HasPrefix(fn.Name.Name, "Test") {
				continue
			}
			if count := repeatedLogic(pass, fn.Body.List); count >= tableThreshold {
				pass.Reportf(fn.Name.Pos(), "%d statements run the same logic on different literal inputs; make the test table-driven", count)
			}
		}
	}
}

// repeatedLogic returns how many of the statements share the most common
// shape among those that call code under test, appear with at least two
// different sets of literal inputs to the code under test, and are not steps
// of one scenario.
func repeatedLogic(pass *analysis.Pass, statements []ast.Stmt) int {
	steps := make([]step, len(statements))
	byShape := map[string][]int{}
	sources := derivedFrom(pass, statements)
	recorders := map[types.Object]bool{}
	bodies := syntax.FunctionBodies(pass.TypesInfo, pass.Files)
	for i, statement := range statements {
		steps[i] = describeStep(pass, sources, bodies, statement)
		if callsCodeUnderTest(pass, statement) && !setsMockExpectation(pass, statement, recorders) {
			byShape[steps[i].shape] = append(byShape[steps[i].shape], i)
		}
		updateMockRecorders(pass, statement, recorders)
	}
	most := 0
	for shape, indexes := range byShape {
		inputs := map[string]bool{}
		for _, i := range indexes {
			inputs[steps[i].inputs] = true
		}
		if len(inputs) > 1 && !interleaved(steps, shape, indexes) && !chained(steps, shape, indexes) && !buildsState(steps, indexes) && !mutatesShared(steps, indexes) {
			most = max(most, len(indexes))
		}
	}
	return most
}

// step describes one statement of a test: its shape; its inputs, the
// literal values in the arguments of its calls of code under test; the
// receivers of the methods of code under test it calls, written as
// expressions; the variables those receivers are rooted in, with the
// variables those were derived from (see derivedFrom); the variables it
// assigns and reads; and, when the statement is nothing but a call of code
// under test, what that call acts on (see actsOn).
type step struct {
	shape, inputs string
	subjects      map[string]bool
	objects       map[types.Object]bool
	writes, reads map[types.Object]bool
	setter        map[string]bool
	fieldReads    map[stateField]bool
	fieldWrites   map[stateField]bool
	setterFields  map[stateField]bool
	// mutated holds the variables the receivers are rooted in of the
	// methods of code under test it calls that may change their receiver
	// (see mayMutate).
	mutated map[types.Object]bool
}

// derivedFrom maps each variable the statements assign to the variables
// that the assigned value uses, as capture := handler.StartCapture() maps
// capture to handler: the new variable observes the same state.
func derivedFrom(pass *analysis.Pass, statements []ast.Stmt) map[types.Object][]types.Object {
	sources := map[types.Object][]types.Object{}
	for _, statement := range statements {
		assign, _ := statement.(*ast.AssignStmt)
		if assign == nil {
			continue
		}
		for _, value := range assign.Rhs {
			ast.Inspect(value, func(node ast.Node) bool {
				ident, _ := node.(*ast.Ident)
				if v, ok := pass.TypesInfo.Uses[ident].(*types.Var); ok {
					for _, target := range assign.Lhs {
						object := syntax.IdentObject(pass, target)
						sources[object] = append(sources[object], v)
					}
				}
				return true
			})
		}
	}
	return sources
}

// addDerived adds the object and, transitively, the objects it was derived
// from to the set.
func addDerived(set map[types.Object]bool, sources map[types.Object][]types.Object, object types.Object) {
	if object == nil || set[object] {
		return
	}
	set[object] = true
	for _, source := range sources[object] {
		addDerived(set, sources, source)
	}
}

func describeStep(pass *analysis.Pass, sources map[types.Object][]types.Object, bodies map[types.Object]*ast.BlockStmt, statement ast.Stmt) step {
	shape, _ := statementShape(statement)
	described := step{
		shape:       shape,
		subjects:    map[string]bool{},
		objects:     map[types.Object]bool{},
		mutated:     map[types.Object]bool{},
		fieldReads:  map[stateField]bool{},
		fieldWrites: map[stateField]bool{},
	}
	fieldTargets := map[ast.Expr]bool{}
	var inputs strings.Builder
	syntax.InspectShallow(statement, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			if node.Tok == token.ASSIGN || node.Tok == token.DEFINE {
				for _, target := range node.Lhs {
					fieldTargets[assignedField(target)] = true
					if field := fieldPath(pass, target); field.root != nil {
						described.fieldWrites[field] = true
					}
				}
			}
		case *ast.SelectorExpr:
			if !fieldTargets[node] {
				if field := fieldPath(pass, node); field.root != nil && field.path != "" {
					described.fieldReads[field] = true
				}
			}
		}
		call, _ := node.(*ast.CallExpr)
		if call == nil {
			return true
		}
		fn := syntax.CalleeFunc(pass, call)
		if fn == nil {
			// A call of a function variable, such as the completion callback
			// that code under test returned, acts on what it was derived from.
			if variable, ok := syntax.IdentObject(pass, call.Fun).(*types.Var); ok {
				addDerived(described.objects, sources, variable)
			}
			return true
		}
		selector, _ := call.Fun.(*ast.SelectorExpr)
		method := selector != nil && fn.Signature().Recv() != nil
		if method && declaredInTest(pass, fn) {
			// A test helper method, such as s.assertMinTaskKey, observes the
			// state its receiver holds.
			addDerived(described.objects, sources, syntax.IdentObject(pass, syntax.RootOf(selector.X)))
		}
		if !isCodeUnderTest(pass, fn) {
			return true
		}
		for _, arg := range call.Args {
			_, literals := statementShape(&ast.ExprStmt{X: arg})
			inputs.WriteString(literals)
		}
		for subject := range actsOn(pass, call, fn) {
			described.subjects[subject] = true
		}
		if method {
			addDerived(described.objects, sources, syntax.IdentObject(pass, syntax.RootOf(selector.X)))
			if root := syntax.IdentObject(pass, syntax.RootOf(selector.X)); root != nil && mayMutate(pass, bodies, fn) {
				described.mutated[root] = true
			}
		}
		return true
	})
	described.inputs = inputs.String()
	described.writes, described.reads = variableUses(pass, statement)
	described.setter, described.setterFields = setterEffects(pass, bodies, statement)
	return described
}

// setterEffects returns what the call of code under test that makes up
// the whole statement acts on (see actsOn) and the fields it writes, or
// nothing when the statement is anything else.
func setterEffects(pass *analysis.Pass, bodies map[types.Object]*ast.BlockStmt, statement ast.Stmt) (map[string]bool, map[stateField]bool) {
	expression, _ := statement.(*ast.ExprStmt)
	if expression == nil {
		return nil, nil
	}
	call, _ := expression.X.(*ast.CallExpr)
	if call == nil {
		return nil, nil
	}
	fn := syntax.CalleeFunc(pass, call)
	if !isCodeUnderTest(pass, fn) {
		return nil, nil
	}
	return actsOn(pass, call, fn), writtenFields(pass, bodies, call, fn.Origin())
}

type stateField struct {
	root types.Object
	path string
}

func fieldPath(pass *analysis.Pass, expr ast.Expr) stateField {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.SelectorExpr:
		if selection := pass.TypesInfo.Selections[expr]; selection != nil && selection.Kind() == types.FieldVal {
			base := fieldPath(pass, expr.X)
			base.path += fieldIndexes(selection.Index())
			return base
		}
	case *ast.StarExpr:
		return fieldPath(pass, expr.X)
	case *ast.Ident:
		return stateField{root: syntax.IdentObject(pass, expr)}
	}
	return stateField{}
}

func fieldIndexes(indexes []int) string {
	var path strings.Builder
	for _, index := range indexes {
		path.WriteByte('.')
		path.WriteString(strconv.Itoa(index))
	}
	return path.String()
}

func assignedField(expr ast.Expr) ast.Expr {
	expr = ast.Unparen(expr)
	for {
		index, ok := expr.(*ast.IndexExpr)
		if !ok {
			return expr
		}
		expr = ast.Unparen(index.X)
	}
}

func writtenFields(pass *analysis.Pass, bodies map[types.Object]*ast.BlockStmt, call *ast.CallExpr, fn *types.Func) map[stateField]bool {
	body := bodies[fn]
	if body == nil {
		return nil
	}
	subjects := map[types.Object]stateField{}
	addSubject := func(formal *types.Var, actual ast.Expr, path string) {
		if _, pointer := formal.Type().(*types.Pointer); pointer {
			if address, ok := ast.Unparen(actual).(*ast.UnaryExpr); ok && address.Op == token.AND {
				actual = address.X
			}
			if subject := fieldPath(pass, actual); subject.root != nil {
				subject.path += path
				subjects[formal] = subject
			}
		}
	}
	args := call.Args
	sig := fn.Signature()
	if receiver := sig.Recv(); receiver != nil {
		selector, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if selector == nil {
			return nil
		}
		selection := pass.TypesInfo.Selections[selector]
		if selection == nil {
			return nil
		}
		indexes := selection.Index()
		embedded := fieldIndexes(indexes[:len(indexes)-1])
		if selection.Kind() == types.MethodExpr {
			addSubject(receiver, args[0], embedded)
			args = args[1:]
		} else {
			addSubject(receiver, selector.X, embedded)
		}
	}
	for i := range min(len(args), sig.Params().Len()) {
		addSubject(sig.Params().At(i), args[i], "")
	}
	if len(subjects) == 0 {
		return nil
	}
	writes := map[stateField]bool{}
	record := func(expr ast.Expr) {
		field := fieldPath(pass, assignedField(expr))
		if subject, ok := subjects[field.root]; ok && field.path != "" {
			subject.path += field.path
			writes[subject] = true
		}
	}
	syntax.InspectShallow(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			for _, target := range node.Lhs {
				record(target)
			}
			for _, target := range node.Lhs {
				delete(subjects, syntax.IdentObject(pass, ast.Unparen(target)))
			}
		case *ast.IncDecStmt:
			record(node.X)
		case *ast.RangeStmt:
			if node.Tok == token.ASSIGN {
				delete(subjects, syntax.IdentObject(pass, node.Key))
				delete(subjects, syntax.IdentObject(pass, node.Value))
			}
		}
		return true
	})
	return writes
}

// actsOn returns what a call of code under test acts on, written as
// expressions: a method's receiver, and each argument that is a variable
// whose type is not a basic one, such as the ctx of
// ContextCounterAdd(ctx, name, 100), which holds state the call can change.
func actsOn(pass *analysis.Pass, call *ast.CallExpr, fn *types.Func) map[string]bool {
	acted := map[string]bool{}
	if selector, _ := call.Fun.(*ast.SelectorExpr); selector != nil && fn.Signature().Recv() != nil {
		acted[types.ExprString(selector.X)] = true
	}
	for _, arg := range call.Args {
		ident, _ := ast.Unparen(arg).(*ast.Ident)
		variable, _ := pass.TypesInfo.Uses[ident].(*types.Var)
		if _, basic := pass.TypesInfo.TypeOf(arg).Underlying().(*types.Basic); variable != nil && !basic {
			acted[ident.Name] = true
		}
	}
	return acted
}

// variableUses returns the variables a statement assigns, by the root
// identifier of each assigned expression, and those it otherwise refers to.
func variableUses(pass *analysis.Pass, statement ast.Stmt) (map[types.Object]bool, map[types.Object]bool) {
	writes, reads := map[types.Object]bool{}, map[types.Object]bool{}
	targets := map[*ast.Ident]bool{}
	ast.Inspect(statement, func(node ast.Node) bool {
		if assign, ok := node.(*ast.AssignStmt); ok {
			for _, target := range assign.Lhs {
				if root, ok := syntax.RootOf(target).(*ast.Ident); ok {
					targets[root] = true
					writes[syntax.IdentObject(pass, root)] = true
				}
			}
		}
		return true
	})
	ast.Inspect(statement, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok && !targets[ident] && pass.TypesInfo.Uses[ident] != nil {
			reads[pass.TypesInfo.Uses[ident]] = true
		}
		return true
	})
	return writes, reads
}

// chained reports whether the statements of the shape depend on each other
// through variables: one of them assigns a variable that a later one reads,
// as in data = apply(data, 1) followed by data = apply(data, 2), or a
// statement of another shape between the first and the last assigns a
// variable that one of them reads. Each step then starts from the state the
// previous ones left, so they are not independent cases.
func chained(steps []step, shape string, indexes []int) bool {
	for position, i := range indexes {
		for _, j := range indexes[position+1:] {
			if overlaps(steps[i].writes, steps[j].reads) {
				return true
			}
		}
	}
	for _, other := range steps[indexes[0]+1 : indexes[len(indexes)-1]] {
		if other.shape == shape {
			continue
		}
		for _, i := range indexes {
			if overlaps(other.writes, steps[i].reads) {
				return true
			}
		}
	}
	return false
}

// overlaps reports whether two sets of variables share one.
func overlaps(a, b map[types.Object]bool) bool {
	for object := range a {
		if b[object] {
			return true
		}
	}
	return false
}

// buildsState reports whether the statements are calls, each a statement of
// its own, of code under test that act on one thing (see actsOn), such as
// m.Set(1, 1) and m.Set(2, 2) on the receiver m, or ContextCounterAdd(ctx,
// name, 100) and ContextCounterAdd(ctx, name, 20) on ctx, and a later
// statement calls code under test that acts on it too or reads one of the
// fields the calls write: they build the state the rest of the test
// observes, not cases to check.
func buildsState(steps []step, indexes []int) bool {
	later := steps[indexes[len(indexes)-1]+1:]
	for shared := range steps[indexes[0]].setter {
		if !slices.ContainsFunc(indexes, func(i int) bool { return !steps[i].setter[shared] }) &&
			slices.ContainsFunc(later, func(step step) bool { return step.subjects[shared] }) {
			return true
		}
	}
	for field := range steps[indexes[0]].setterFields {
		if !slices.ContainsFunc(indexes, func(i int) bool { return !steps[i].setterFields[field] }) &&
			observesWrittenField(later, field) {
			return true
		}
	}
	return false
}

func observesWrittenField(steps []step, field stateField) bool {
	for _, later := range steps {
		if later.fieldReads[field] {
			return true
		}
		for overwrite := range later.fieldWrites {
			if overwrite.root == field.root && (overwrite.path == field.path || strings.HasPrefix(field.path, overwrite.path+".")) {
				return false
			}
		}
	}
	return false
}

// mutatesShared reports whether every one of the statements calls a method
// of code under test that may change its receiver (see mayMutate) on a
// receiver rooted in the same variable, and is more than that call, so it
// observes what the call did, as assert.Equal(t, int64(1), c.GetPass("one",
// 1)) and then assert.Equal(t, int64(5), c.GetPass("one", 4)) add to one
// count: each result depends on the calls before it, so the statements are
// steps of a scenario. Bare calls that change state are left to buildsState.
func mutatesShared(steps []step, indexes []int) bool {
	for shared := range steps[indexes[0]].mutated {
		if !slices.ContainsFunc(indexes, func(i int) bool { return !steps[i].mutated[shared] || steps[i].setter != nil }) {
			return true
		}
	}
	return false
}

// mayMutate reports whether a method may change its receiver: it has a
// pointer receiver and, when the package has its body, the body assigns,
// increments or decrements through the receiver, or calls a method on it.
// A method whose body the package does not have, such as one called from
// an external test package, may when its receiver is a pointer.
func mayMutate(pass *analysis.Pass, bodies map[types.Object]*ast.BlockStmt, fn *types.Func) bool {
	fn = fn.Origin()
	recv := fn.Signature().Recv()
	if recv == nil {
		return false
	}
	if _, pointer := recv.Type().(*types.Pointer); !pointer {
		return false
	}
	body := bodies[fn]
	if body == nil {
		return true
	}
	throughReceiver := func(expr ast.Expr) bool { return syntax.IdentObject(pass, syntax.RootOf(expr)) == recv }
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			found = found || slices.ContainsFunc(node.Lhs, throughReceiver)
		case *ast.IncDecStmt:
			found = found || throughReceiver(node.X)
		case *ast.CallExpr:
			if selector, ok := ast.Unparen(node.Fun).(*ast.SelectorExpr); ok && throughReceiver(selector.X) {
				found = found || pass.TypesInfo.Selections[selector] != nil
			}
		}
		return !found
	})
	return found
}

// interleaved reports whether, between the first and the last statement of
// the shape, a statement of another shape calls a method on a receiver
// rooted in the same variable as one of theirs, or in a variable derived
// from it (see derivedFrom). The methods counted are those of code under
// test and of test helpers, such as an assertion method on a test suite; a
// call of a function value counts as a call on the variables it was derived
// from, as completion2(nil) acts on the tracker that returned completion2. The statements then change or observe one
// object as other steps observe or change it, such as Get calls on a cache
// between Put calls, or Record calls on a handler's counters between
// snapshots of a capture the handler started: a scenario whose steps depend
// on each other, not independent cases for a table.
func interleaved(steps []step, shape string, indexes []int) bool {
	objects := map[types.Object]bool{}
	for _, i := range indexes {
		for object := range steps[i].objects {
			objects[object] = true
		}
	}
	for _, other := range steps[indexes[0]+1 : indexes[len(indexes)-1]] {
		if other.shape != shape && (overlaps(other.objects, objects) || overlaps(other.reads, objects)) {
			return true
		}
	}
	return false
}

// setsMockExpectation reports whether the statement, outside function
// literals, calls a mock's EXPECT method or a method on a saved recorder:
// it sets up a test double rather than running code under test.
func setsMockExpectation(pass *analysis.Pass, statement ast.Stmt, recorders map[types.Object]bool) bool {
	found := false
	syntax.InspectShallow(statement, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			selector, _ := call.Fun.(*ast.SelectorExpr)
			found = found || selector != nil && (len(call.Args) == 0 && selector.Sel.Name == "EXPECT" ||
				recorders[syntax.IdentObject(pass, selector.X)])
		}
		return !found
	})
	return found
}

func isMockRecorder(pass *analysis.Pass, expr ast.Expr, recorders map[types.Object]bool) bool {
	expr = ast.Unparen(expr)
	if recorders[syntax.IdentObject(pass, expr)] {
		return true
	}
	call, _ := expr.(*ast.CallExpr)
	if call == nil {
		return false
	}
	selector, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	return selector != nil && len(call.Args) == 0 && selector.Sel.Name == "EXPECT"
}

func updateMockRecorders(pass *analysis.Pass, statement ast.Stmt, recorders map[types.Object]bool) {
	update := func(targets, values []ast.Expr) {
		next := map[types.Object]bool{}
		for i, target := range targets {
			if variable, ok := syntax.IdentObject(pass, ast.Unparen(target)).(*types.Var); ok && variable.Name() != "_" {
				next[variable] = len(targets) == len(values) && isMockRecorder(pass, values[i], recorders)
			}
		}
		for variable, recorder := range next {
			if recorder {
				recorders[variable] = true
			} else {
				delete(recorders, variable)
			}
		}
	}
	switch statement := statement.(type) {
	case *ast.AssignStmt:
		if statement.Tok == token.ASSIGN || statement.Tok == token.DEFINE {
			update(statement.Lhs, statement.Rhs)
		} else {
			update(statement.Lhs, nil)
		}
	case *ast.DeclStmt:
		if decl, ok := statement.Decl.(*ast.GenDecl); ok && decl.Tok == token.VAR {
			for _, spec := range decl.Specs {
				value := spec.(*ast.ValueSpec)
				targets := make([]ast.Expr, len(value.Names))
				for i, name := range value.Names {
					targets[i] = name
				}
				update(targets, value.Values)
			}
		}
	default:
		syntax.InspectShallow(statement, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.AssignStmt:
				update(node.Lhs, nil)
			case *ast.RangeStmt:
				if node.Tok == token.ASSIGN {
					update([]ast.Expr{node.Key, node.Value}, nil)
				}
			}
			return true
		})
	}
}

// shapeSeparator separates the parts of a statement's shape and inputs.
const shapeSeparator = " "

// statementShape describes a statement's syntax, function literal bodies
// included, with its literal values left out, and separately lists those
// values.
func statementShape(statement ast.Stmt) (string, string) {
	var shape, literals strings.Builder
	ast.Inspect(statement, func(node ast.Node) bool {
		fmt.Fprintf(&shape, "%T"+shapeSeparator, node)
		switch typed := node.(type) {
		case *ast.BasicLit:
			literals.WriteString(typed.Value + shapeSeparator)
		case *ast.Ident:
			shape.WriteString(typed.Name + shapeSeparator)
		case *ast.BinaryExpr:
			shape.WriteString(typed.Op.String() + shapeSeparator)
		case *ast.UnaryExpr:
			shape.WriteString(typed.Op.String() + shapeSeparator)
		case *ast.AssignStmt:
			shape.WriteString(typed.Tok.String() + shapeSeparator)
		}
		return true
	})
	return shape.String(), literals.String()
}

// declaredInTest reports whether fn is declared in a test file, which makes it
// a test helper rather than the code under test.
func declaredInTest(pass *analysis.Pass, fn *types.Func) bool {
	return strings.HasSuffix(pass.Fset.Position(fn.Pos()).Filename, testingTestFileSuffix)
}

// testSupport are the import path prefixes of packages that support tests
// rather than being tested: the testing package and assertion, comparison
// and mocking libraries.
func testSupport() []string {
	return []string{
		testingTestingPath,
		"github.com/stretchr/testify/",
		"github.com/google/go-cmp/",
		"go.uber.org/mock/",
		"github.com/golang/mock/",
		"google.golang.org/protobuf/testing/",
	}
}

// isTestSupport reports whether a package supports tests rather than being
// tested.
func isTestSupport(path string) bool {
	return slices.ContainsFunc(testSupport(), func(prefix string) bool {
		return path == prefix || strings.HasPrefix(path, prefix)
	})
}

// callsCodeUnderTest reports whether the statement, outside function
// literals, calls a function or method that is neither in the testing
// package nor a test helper.
func callsCodeUnderTest(pass *analysis.Pass, statement ast.Stmt) bool {
	found := false
	syntax.InspectShallow(statement, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			found = found || isCodeUnderTest(pass, syntax.CalleeFunc(pass, call))
		}
		return !found
	})
	return found
}

// isCodeUnderTest reports whether fn is a function or method that is neither
// in a package that supports tests nor a test helper.
func isCodeUnderTest(pass *analysis.Pass, fn *types.Func) bool {
	return fn != nil && fn.Pkg() != nil && !isTestSupport(fn.Pkg().Path()) && !declaredInTest(pass, fn)
}

func checkCompareCmp(pass *analysis.Pass) {
	bodies := syntax.FunctionBodies(pass.TypesInfo, pass.Files)
	for _, file := range syntax.Tests(pass.Fset, pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.FuncDecl:
				if isMatcherMethod(pass, node) {
					reportCompareCalls(pass, node.Body)
					return false
				}
			case *ast.CallExpr:
				checkCompareCall(pass, node)
			case *ast.IfStmt:
				if fieldComparisons(node.Cond) >= minFieldComparisons &&
					(reportsTestFailure(pass, bodies, node.Body) || node.Else != nil && reportsTestFailure(pass, bodies, node.Else)) {
					pass.Reportf(node.Cond.Pos(), "compare the whole values with cmp.Diff instead of field by field")
				}
			}
			return true
		})
	}
}

func reportsTestFailure(pass *analysis.Pass, bodies map[types.Object]*ast.BlockStmt, branch ast.Stmt) bool {
	seen := map[*types.Func]bool{}
	failure := false
	var visit func(ast.Node) bool
	visit = func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if failure || !ok {
			return !failure
		}
		fn := syntax.CalleeFunc(pass, call)
		if isTestFailure(pass, call, fn) {
			failure = true
			return false
		}
		if fn != nil {
			fn = fn.Origin()
			if body := bodies[fn]; body != nil && !seen[fn] {
				seen[fn] = true
				syntax.InspectShallow(body, visit)
			}
		}

		return !failure
	}
	syntax.InspectShallow(branch, visit)
	return failure
}

func isTestFailure(pass *analysis.Pass, call *ast.CallExpr, fn *types.Func) bool {
	switch syntax.TestingMethodCall(pass, call) {
	case "Error", "Errorf", "Fail", "FailNow", "Fatal", "Fatalf":
		return true
	}
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != requirePath && fn.Pkg().Path() != assertPath {
		return false
	}
	switch fn.Name() {
	case "Fail", "Failf", "FailNow", "FailNowf":
		return true
	}
	return false
}

// isMatcherMethod reports whether the declaration is a Matches(x any) bool
// method, which implements a mock argument matcher such as gomock.Matcher.
// A matcher exists to match some of a value's fields, so the field
// comparisons in it are its purpose rather than a hand-written equality.
func isMatcherMethod(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	sig := syntax.Signature(pass.TypesInfo.TypeOf(fn.Name))
	if fn.Recv == nil || fn.Name.Name != "Matches" || sig.Params().Len() != 1 || sig.Results().Len() != 1 {
		return false
	}
	param, _ := sig.Params().At(0).Type().Underlying().(*types.Interface)
	return param != nil && param.Empty() && types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool])
}

// reportCompareCalls checks the comparison calls in a matcher's body.
func reportCompareCalls(pass *analysis.Pass, body *ast.BlockStmt) {
	ast.Inspect(body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			checkCompareCall(pass, call)
		}
		return true
	})
}

// minFieldComparisons is how many field comparisons make a hand-written
// struct comparison.
const minFieldComparisons = 2

func checkCompareCall(pass *analysis.Pass, call *ast.CallExpr) {
	fn := syntax.CalleeFunc(pass, call)
	if syntax.IsPackageFunc(fn, "reflect", "DeepEqual") {
		pass.Reportf(call.Pos(), "compare with cmp.Equal or cmp.Diff; reflect.DeepEqual depends on unexported fields and other implementation details")
		return
	}
	if !syntax.IsPackageFunc(fn, cmpPath, "Diff") && !syntax.IsPackageFunc(fn, cmpPath, "Equal") {
		return
	}
	protos := false
	for i, arg := range call.Args {
		if i >= 2 && mayTransform(pass, arg, map[types.Object]bool{}) {
			return
		}
		protos = protos || isProto(pass.TypesInfo.TypeOf(arg))
	}
	if protos {
		pass.Reportf(call.Pos(), "compare protocol buffer messages with protocmp.Transform()")
	}
}

// protocmpPath is the import path of protocmp.
const protocmpPath = "google.golang.org/protobuf/testing/protocmp"

// mayTransform reports whether an option passed to cmp.Diff or cmp.Equal
// may hold protocmp.Transform(): the expression calls it, or refers to a
// variable of the package whose assigned values may, as
// opts := cmp.Options{protocmp.Transform()} does, or calls a function of
// the package whose body may return it. An option the package cannot see
// into, a parameter or a call of another package's function, other than
// go-cmp's own, may hold it too.
func mayTransform(pass *analysis.Pass, expr ast.Expr, seen map[types.Object]bool) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.CallExpr:
			fn := syntax.CalleeFunc(pass, node)
			switch {
			case fn == nil:
			case fn.Pkg() != nil && fn.Pkg().Path() == protocmpPath:
				found = fn.Name() == "Transform"
			case fn.Pkg() == pass.Pkg:
				found = !seen[fn] && funcMayTransform(pass, fn, seen)
			case fn.Pkg() != nil && !strings.HasPrefix(fn.Pkg().Path(), "github.com/google/go-cmp/"):
				found = true
			}
		case *ast.Ident:
			if variable, ok := pass.TypesInfo.Uses[node].(*types.Var); ok && !seen[variable] {
				found = variableMayTransform(pass, variable, seen)
			}
		}
		return !found
	})
	return found
}

// funcMayTransform reports whether a function of the package may return
// protocmp.Transform(): one of its return statements may hold it.
func funcMayTransform(pass *analysis.Pass, fn *types.Func, seen map[types.Object]bool) bool {
	seen[fn] = true
	for _, file := range pass.Files {
		for _, decl := range syntax.FuncDecls([]*ast.File{file}) {
			if pass.TypesInfo.Defs[decl.Name] != fn {
				continue
			}
			found := false
			ast.Inspect(decl.Body, func(node ast.Node) bool {
				if ret, ok := node.(*ast.ReturnStmt); ok {
					found = found || slices.ContainsFunc(ret.Results, func(result ast.Expr) bool { return mayTransform(pass, result, seen) })
				}
				return !found
			})
			return found
		}
	}
	return true
}

// variableMayTransform reports whether a variable may hold
// protocmp.Transform(): a value the package assigns it may, or it is a
// parameter or a variable of another package, whose values are not seen.
func variableMayTransform(pass *analysis.Pass, variable *types.Var, seen map[types.Object]bool) bool {
	seen[variable] = true
	if variable.Pkg() != pass.Pkg || variable.IsField() {
		return true
	}
	assigned := false
	for _, file := range pass.Files {
		for _, value := range syntax.AssignedValues(pass, file, variable) {
			if value == nil || mayTransform(pass, value, seen) {
				return true
			}
			assigned = true
		}
		if syntax.AddressTaken(pass, file, variable) {
			return true
		}
	}
	return !assigned
}

func isProto(t types.Type) bool {
	method, _, _ := types.LookupFieldOrMethod(t, true, nil, "ProtoReflect")
	return method != nil
}

// fieldComparisons counts the comparisons a.F == b.F or a.F != b.F joined by
// && and || in the condition.
func fieldComparisons(expr ast.Expr) int {
	binary, _ := ast.Unparen(expr).(*ast.BinaryExpr)
	if binary == nil {
		return 0
	}
	switch binary.Op {
	case token.LOR, token.LAND:
		return fieldComparisons(binary.X) + fieldComparisons(binary.Y)
	case token.EQL, token.NEQ:
		return sameFieldComparison(binary)
	default:
		return 0
	}
}

// sameFieldComparison returns 1 when the comparison is a.F against b.F, and
// 0 otherwise.
func sameFieldComparison(binary *ast.BinaryExpr) int {
	left, _ := binary.X.(*ast.SelectorExpr)
	right, _ := binary.Y.(*ast.SelectorExpr)
	if left != nil && right != nil && left.Sel.Name == right.Sel.Name {
		return 1
	}
	return 0
}
