package bug

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// timeSettings configures the time-skipping rules. Each rule
// reads only the fields it needs.
type timeSettings struct {
	// LogicalTypes name the types whose timestamps are logical.
	LogicalTypes []string `json:"logicalTypes"`
	// PhysicalTypes name the types whose timestamps are physical.
	PhysicalTypes []string `json:"physicalTypes"`
	// ToPhysical name the functions and methods that convert a logical
	// timestamp to physical time with the current offset, subtracting it.
	ToPhysical []string `json:"toPhysical"`
	// ToLogical name the functions and methods that convert a physical
	// timestamp to logical time with the current offset, adding it.
	ToLogical []string `json:"toLogical"`
	// Offsets name the fields, functions and methods that hold or return
	// the current offset, the accumulated skipped duration. Each also
	// matches its Get-prefixed getter.
	Offsets []string `json:"offsets"`
	// AddTasks names the task-adding method of the physical types.
	AddTasks string `json:"addTasks"`
	// HistoricalFields name the fields holding historical timestamps.
	HistoricalFields []string `json:"historicalFields"`
	// TasksField names the field of a task-adding request that holds the
	// tasks.
	TasksField string `json:"tasksField"`
	// ImmediateCategories name the task categories whose tasks carry no
	// scheduled time: the shard stamps them when it adds them.
	ImmediateCategories []string `json:"immediateCategories"`
	// ConvertedTasks name the methods of the logical types that return
	// tasks their own task-adding method already converted.
	ConvertedTasks []string `json:"convertedTasks"`
}

// defaultTime returns the time-skipping rules' default settings.
func defaultTime() timeSettings {
	return timeSettings{
		LogicalTypes:     []string{"MutableState"},
		PhysicalTypes:    []string{"ShardContext"},
		ToPhysical:       []string{"ToPhysicalTimeWithCurrentTimeSkippingOffset", "withoutSkippedDuration"},
		ToLogical:        []string{"ToLogicalTimeWithCurrentTimeSkippingOffset"},
		Offsets:          []string{"AccumulatedSkippedDuration", "accumulatedSkippedDuration"},
		AddTasks:         "AddTasks",
		HistoricalFields: []string{"StartTime"},
		TasksField:       "Tasks",
		ImmediateCategories: []string{
			"CategoryTransfer", "CategoryVisibility", "CategoryReplication", "CategoryOutbound",
		},
		ConvertedTasks: []string{"PopTasks"},
	}
}

// isOffset reports whether name names the offset: one of the offsets, or
// the getter protoc generates for it.
func (s timeSettings) isOffset(name string) bool {
	return slices.ContainsFunc(s.Offsets, func(offset string) bool { return name == offset || name == "Get"+offset })
}

// isConversion reports whether node calls one of the conversions, those of
// ToPhysical and of ToLogical.
func (s timeSettings) isConversion(node ast.Node) bool {
	return s.conversionSign(node) != 0
}

// conversionSign returns -1 for a call of one of ToPhysical, which
// subtracts the offset, +1 for one of ToLogical, which adds it, and 0 for
// any other node.
func (s timeSettings) conversionSign(node ast.Node) int {
	call, ok := node.(*ast.CallExpr)
	switch {
	case !ok:
		return 0
	case slices.Contains(s.ToPhysical, syntax.CalleeName(call)):
		return -1
	case slices.Contains(s.ToLogical, syntax.CalleeName(call)):
		return 1
	}
	return 0
}

// domain is the clock a timestamp expression comes from.
type domain int

// The clocks.
const (
	unknownDomain domain = iota
	logicalDomain
	physicalDomain
)

// String names the clock.
func (d domain) String() string {
	return [...]string{"unknown", "logical", "physical"}[d]
}

// domainOf returns the clock an expression's value comes from: the clock
// of the configured types whose fields or methods it uses. An expression
// that calls a conversion, or uses both clocks, is unknown.
func (s timeSettings) domainOf(info *types.Info, expr ast.Expr) domain {
	found := map[domain]bool{}
	converted := false
	ast.Inspect(expr, func(node ast.Node) bool {
		converted = converted || s.isConversion(node)
		if selector, ok := node.(*ast.SelectorExpr); ok {
			name := clockTypeName(info.TypeOf(selector.X))
			found[logicalDomain] = found[logicalDomain] || slices.Contains(s.LogicalTypes, name)
			found[physicalDomain] = found[physicalDomain] || slices.Contains(s.PhysicalTypes, name)
		}
		return true
	})
	if converted || found[logicalDomain] == found[physicalDomain] {
		return unknownDomain
	}
	if found[logicalDomain] {
		return logicalDomain
	}
	return physicalDomain
}

// clockTypeName returns the name of t's named type, looking through one
// pointer, and through a type parameter to the named type that constrains
// it, or "".
func clockTypeName(t types.Type) string {
	if param, ok := types.Unalias(t).(*types.TypeParam); ok {
		t = param.Constraint()
	}
	return typeName(t)
}

// isTime reports whether t is time.Time.
func isTime(t types.Type) bool {
	return syntax.Qualified{Package: "time", Name: "Time"}.Named(t)
}

// comparisonMethods are the time.Time methods that combine two timestamps.
func comparisonMethods() []string {
	return []string{"Sub", "Before", "After", "Equal", "Compare"}
}

// timeDomainsDoc documents time-domain-mixing.
const timeDomainsDoc = "no arithmetic or comparison between logical and physical timestamps\n\n" +
	"An operand is logical when it uses a field or method of one of " +
	"settings.logicalTypes (or of a type parameter they constrain), physical " +
	"when it uses one of settings.physicalTypes, and unknown when it uses both, " +
	"neither, or calls one of settings.toPhysical or settings.toLogical. Flags ==, != and the " +
	"time.Time methods Sub, Before, After, Equal and Compare when both operands " +
	"are time.Time values, one logical and the other physical. Other values, " +
	"such as counters or Unix seconds read beside the timestamps, are not " +
	"timestamps and are not checked. Values first stored in variables are not " +
	"tracked."

// timeDomains flags expressions combining logical and physical timestamps.
func timeDomains(settings timeSettings) *analysis.Analyzer {
	return syntax.SourceAnalyzer(syntax.RuleInfo(catalog(), idTimeDomains), timeDomainsDoc, func(pass *analysis.Pass, file *ast.File) {
		ast.Inspect(file, func(node ast.Node) bool {
			if left, right, ok := combinedTimestamps(node); ok {
				settings.checkDomains(pass, node, left, right)
			}
			return true
		})
	})
}

// combinedTimestamps returns the two operands of a node that may combine
// two timestamps: == or !=, or a time.Time comparison method with one
// argument.
func combinedTimestamps(node ast.Node) (ast.Expr, ast.Expr, bool) {
	switch node := node.(type) {
	case *ast.BinaryExpr:
		return node.X, node.Y, node.Op == token.EQL || node.Op == token.NEQ
	case *ast.CallExpr:
		selector, ok := node.Fun.(*ast.SelectorExpr)
		if !ok || len(node.Args) != 1 || !slices.Contains(comparisonMethods(), selector.Sel.Name) {
			return nil, nil, false
		}
		return selector.X, node.Args[0], true
	}
	return nil, nil, false
}

// checkDomains reports a node whose time.Time operands come from different
// clocks.
func (s timeSettings) checkDomains(pass *analysis.Pass, node ast.Node, left, right ast.Expr) {
	if !isTime(pass.TypesInfo.TypeOf(left)) || !isTime(pass.TypesInfo.TypeOf(right)) {
		return
	}
	first, second := s.domainOf(pass.TypesInfo, left), s.domainOf(pass.TypesInfo, right)
	if first != unknownDomain && second != unknownDomain && first != second {
		pass.Reportf(node.Pos(), "combines a %s timestamp with a %s one without converting", first, second)
	}
}

// mentionsOffset reports whether node, outside function literals, uses
// one of the offsets.
func (s timeSettings) mentionsOffset(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(node ast.Node) bool {
		if _, ok := node.(*ast.FuncLit); ok {
			return false
		}
		ident, ok := node.(*ast.Ident)
		found = found || ok && s.isOffset(ident.Name)
		return !found
	})
	return found
}

// outermostFunctions calls visit with the body of each function
// declaration and of each function literal outside them, as in a
// package-level variable.
func outermostFunctions(file *ast.File, visit func(body *ast.BlockStmt)) {
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncDecl:
			if node.Body != nil {
				visit(node.Body)
			}
			return false
		case *ast.FuncLit:
			visit(node.Body)
			return false
		}
		return true
	})
}

// shardAddTasksDoc documents time-shard-addtasks.
const shardAddTasksDoc = "ShardContext.AddTasks needs an explicit logical-to-physical conversion\n\n" +
	"Flags a call to the settings.addTasks method on a value of one of " +
	"settings.physicalTypes inside a function declaration, or a function " +
	"literal outside one, that uses a field or method of one of " +
	"settings.logicalTypes, the only source of logical timestamps, and neither " +
	"uses one of settings.offsets nor calls one of settings.toPhysical or settings.toLogical; " +
	"function literals inside count as part of the function. " +
	"MutableState.AddTasks converts by itself and is not flagged. A call is not " +
	"flagged when every task argument provably carries no logical time: a map " +
	"literal keyed only by settings.immediateCategories, whose tasks the shard " +
	"stamps itself, or a call to one of settings.convertedTasks on a logical " +
	"type, whose tasks its own task-adding method already converted. A task " +
	"argument is the settings.tasksField of a struct literal argument, or the " +
	"argument itself; a context.Context argument carries no tasks and is not one."

// shardAddTasks flags AddTasks on a physical type in a function that uses
// logical time and never converts it.
func shardAddTasks(settings timeSettings) *analysis.Analyzer {
	return syntax.SourceAnalyzer(syntax.RuleInfo(catalog(), idShardAddTasks), shardAddTasksDoc, func(pass *analysis.Pass, file *ast.File) {
		outermostFunctions(file, func(body *ast.BlockStmt) {
			if settings.mentionsAnywhere(body) || !settings.usesLogical(pass.TypesInfo, body) {
				return
			}
			ast.Inspect(body, func(node ast.Node) bool {
				if call, ok := node.(*ast.CallExpr); ok {
					settings.checkAddTasks(pass, call)
				}
				return true
			})
		})
	})
}

// mentionsAnywhere reports whether node, function literals included, uses
// one of the offsets or calls one of the conversions.
func (s timeSettings) mentionsAnywhere(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		found = found || ok && s.isOffset(ident.Name) || s.isConversion(node)
		return !found
	})
	return found
}

// usesLogical reports whether node uses a field or method of a logical
// type.
func (s timeSettings) usesLogical(info *types.Info, node ast.Node) bool {
	found := false
	ast.Inspect(node, func(node ast.Node) bool {
		if selector, ok := node.(*ast.SelectorExpr); ok && s.isLogical(info, selector.X) {
			found = true
		}
		return !found
	})
	return found
}

// isLogical reports whether expr's type is one of the logical types.
func (s timeSettings) isLogical(info *types.Info, expr ast.Expr) bool {
	return slices.Contains(s.LogicalTypes, clockTypeName(info.TypeOf(expr)))
}

// checkAddTasks reports a call to the task-adding method of a physical type
// whose tasks may carry logical time.
func (s timeSettings) checkAddTasks(pass *analysis.Pass, call *ast.CallExpr) {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != s.AddTasks {
		return
	}
	receiver := typeName(pass.TypesInfo.TypeOf(selector.X))
	if slices.Contains(s.PhysicalTypes, receiver) && !s.carriesNoLogical(pass.TypesInfo, call) {
		pass.Reportf(call.Pos(), "%s on %s needs its task times converted from logical to physical time", s.AddTasks, receiver)
	}
}

// carriesNoLogical reports whether the call has task arguments and each
// provably carries no logical time.
func (s timeSettings) carriesNoLogical(info *types.Info, call *ast.CallExpr) bool {
	tasks := s.taskArguments(info, call.Args)
	return len(tasks) > 0 && !slices.ContainsFunc(tasks, func(expr ast.Expr) bool { return !s.withoutLogical(info, expr) })
}

// taskArguments returns the expressions holding the tasks of a call's
// arguments: the tasks field of a struct literal, or the argument itself.
func (s timeSettings) taskArguments(info *types.Info, args []ast.Expr) []ast.Expr {
	var tasks []ast.Expr
	for _, arg := range args {
		if isContext(info.TypeOf(arg)) {
			continue
		}
		literal, ok := compositeLiteral(arg)
		if !ok {
			tasks = append(tasks, arg)
			continue
		}
		if _, isStruct := info.TypeOf(literal).Underlying().(*types.Struct); !isStruct {
			tasks = append(tasks, arg)
			continue
		}
		for _, element := range literal.Elts {
			if pair, ok := element.(*ast.KeyValueExpr); ok && isIdent(pair.Key, s.TasksField) {
				tasks = append(tasks, pair.Value)
			}
		}
	}
	return tasks
}

// isContext reports whether t is context.Context, which carries no tasks.
func isContext(t types.Type) bool {
	return syntax.Qualified{Package: "context", Name: "Context"}.Named(t)
}

// compositeLiteral returns the composite literal expr is or points to.
func compositeLiteral(expr ast.Expr) (*ast.CompositeLit, bool) {
	expr = ast.Unparen(expr)
	if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		expr = unary.X
	}
	literal, ok := expr.(*ast.CompositeLit)
	return literal, ok
}

// withoutLogical reports whether a task expression provably carries no
// logical time: a map literal keyed only by immediate categories, or a call
// to a converted-tasks method of a logical type.
func (s timeSettings) withoutLogical(info *types.Info, expr ast.Expr) bool {
	if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok {
		selector, isSelector := call.Fun.(*ast.SelectorExpr)
		return isSelector && slices.Contains(s.ConvertedTasks, selector.Sel.Name) && s.isLogical(info, selector.X)
	}
	literal, ok := compositeLiteral(expr)
	if !ok {
		return false
	}
	if _, isMap := info.TypeOf(literal).Underlying().(*types.Map); !isMap {
		return false
	}
	return !slices.ContainsFunc(literal.Elts, func(element ast.Expr) bool {
		pair, ok := element.(*ast.KeyValueExpr)
		return !ok || !slices.Contains(s.ImmediateCategories, lastName(pair.Key))
	})
}

// lastName returns the name an identifier or selector ends in, or "".
func lastName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.SelectorExpr:
		return expr.Sel.Name
	}
	return ""
}

// scopes calls visit with the body of each function declaration and each
// function literal. A function literal is its own scope, apart from the
// function around it.
func scopes(file *ast.File, visit func(body *ast.BlockStmt)) {
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncDecl:
			if node.Body != nil {
				visit(node.Body)
			}
		case *ast.FuncLit:
			visit(node.Body)
		}
		return true
	})
}

// units calls visit with each simple statement and each header expression
// of a compound statement in node, leaving out function literals, which are
// scopes of their own. The header expressions are the conditions of if and
// for statements, the tag of a switch, the operand of a range and the
// expressions of a case.
func units(node ast.Node, visit func(unit ast.Node)) {
	ast.Inspect(node, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt, *ast.ExprStmt, *ast.ReturnStmt, *ast.DeclStmt, *ast.SendStmt,
			*ast.GoStmt, *ast.DeferStmt, *ast.IncDecStmt:
			visit(node)
			return false
		case *ast.IfStmt:
			visit(node.Cond)
		case *ast.ForStmt:
			if node.Cond != nil {
				visit(node.Cond)
			}
		case *ast.RangeStmt:
			visit(node.X)
		case *ast.SwitchStmt:
			if node.Tag != nil {
				visit(node.Tag)
			}
		case *ast.CaseClause:
			for _, expr := range node.List {
				visit(expr)
			}
		}
		return true
	})
}

// application is a place that applies the offset, with its direction: -1
// where it subtracts the offset, +1 where it adds it.
type application struct {
	node ast.Node
	sign int
}

// applicationList holds the applications to one value, in source order.
type applicationList []application

// twice returns the first application that is the second in its
// direction, or nil.
func (l applicationList) twice() ast.Node {
	counts := map[int]int{}
	for _, applied := range l {
		counts[applied.sign]++
		if counts[applied.sign] == 2 {
			return applied.node
		}
	}
	return nil
}

// weight returns the most applications the list has in one direction.
func (l applicationList) weight() int {
	counts := map[int]int{}
	for _, applied := range l {
		counts[applied.sign]++
	}
	return max(counts[-1], counts[1])
}

// net returns the direction the applications move a value in all: -1, +1,
// or 0 when they cancel out.
func (l applicationList) net() int {
	sum := 0
	for _, applied := range l {
		sum += applied.sign
	}
	return cmp.Compare(sum, 0)
}

// applications groups where node applies the offset by value, outside function
// literals: each use of one of the offsets as an operand of +, -, += or
// -=, or negated, and each call of a conversion, each with the direction
// it moves the value. Setting, storing or reading the offset is not
// applying it.
func (s timeSettings) applications(node ast.Node) []applicationList {
	finder := applicationFinder{settings: s}
	finder.walk(node, 1)
	return finder.found
}

// applicationFinder collects the applications of the offset.
type applicationFinder struct {
	settings timeSettings
	found    []applicationList
}

// walk collects the applications in node, whose value moves by sign.
func (f *applicationFinder) walk(node ast.Node, sign int) {
	ast.Inspect(node, func(node ast.Node) bool {
		if _, ok := node.(*ast.FuncLit); ok {
			return false
		}
		if _, ok := f.settings.appliedOperands(node); ok {
			f.found = append(f.found, f.value(node, sign))
			return false
		}
		if call, ok := node.(*ast.CallExpr); ok && len(call.Args) == 1 {
			if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && selector.Sel.Name == "Add" {
				f.walkAdd(selector.X, call.Args[0], sign)
				return false
			}
		}
		return true
	})
}

func (f *applicationFinder) walkAdd(receiver, arg ast.Expr, sign int) {
	var combined applicationList
	for _, expr := range []ast.Expr{receiver, arg} {
		inner := applicationFinder{settings: f.settings}
		inner.walk(expr, sign)
		combined = append(combined, f.takeStrongest(inner.found)...)
	}
	if len(combined) > 0 {
		f.found = append(f.found, combined)
	}
}

func (f *applicationFinder) takeStrongest(values []applicationList) applicationList {
	if len(values) == 0 {
		return nil
	}
	index := strongestApplication(values)
	f.found = append(f.found, values[:index]...)
	f.found = append(f.found, values[index+1:]...)
	return values[index]
}

// value returns the applications of the offset to the one value an
// operation computes, whose value moves by sign. A conversion applies it
// once by itself. An operand that holds an application itself is a value
// the offset was already applied to, and the operation combines such
// values: their applications are not added up, and the operand with the
// most in one direction counts. Any other operand applies the offset as
// often as it names it.
func (f *applicationFinder) value(node ast.Node, sign int) applicationList {
	operands, _ := f.settings.appliedOperands(node)
	if binary, ok := node.(*ast.BinaryExpr); ok {
		operands = appendAdditiveTerms(nil, binary, 1)
	}
	var terms applicationList
	if converted := f.settings.conversionSign(node); converted != 0 {
		terms = append(terms, application{node: calleeNode(node.(*ast.CallExpr)), sign: sign * converted})
	}
	var most applicationList
	for _, operand := range operands {
		if !f.settings.holdsApplication(operand.expr) {
			terms = append(terms, f.uses(operand.expr, sign*operand.sign)...)
			continue
		}
		inner := applicationFinder{settings: f.settings}
		inner.walk(operand.expr, sign*operand.sign)
		if candidate := f.takeStrongest(inner.found); candidate.weight() > most.weight() {
			most = candidate
		}
	}
	found := append(terms, most...)
	slices.SortFunc(found, func(a, b application) int { return cmp.Compare(a.node.Pos(), b.node.Pos()) })
	return found
}

func strongestApplication(values []applicationList) int {
	strongest := 0
	for i := 1; i < len(values); i++ {
		if values[i].weight() > values[strongest].weight() {
			strongest = i
		}
	}
	return strongest
}

func appendAdditiveTerms(terms []operand, expr ast.Expr, sign int) []operand {
	binary, ok := ast.Unparen(expr).(*ast.BinaryExpr)
	if !ok || (binary.Op != token.ADD && binary.Op != token.SUB) {
		return append(terms, operand{expr: expr, sign: sign})
	}
	terms = appendAdditiveTerms(terms, binary.X, sign)
	return appendAdditiveTerms(terms, binary.Y, sign*tokenSign(binary.Op))
}

// calleeNode returns the name a call calls, or its function expression.
func calleeNode(call *ast.CallExpr) ast.Node {
	fun := ast.Unparen(call.Fun)
	if selector, ok := fun.(*ast.SelectorExpr); ok {
		return selector.Sel
	}
	return fun
}

// holdsApplication reports whether node adds, subtracts, negates or
// converts anything, outside function literals.
func (s timeSettings) holdsApplication(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(node ast.Node) bool {
		if _, ok := node.(*ast.FuncLit); ok {
			return false
		}
		_, applies := s.appliedOperands(node)
		found = found || applies
		return !found
	})
	return found
}

// uses returns the uses of the offset in an operand, outside function
// literals, each moving the value by sign.
func (f *applicationFinder) uses(operand ast.Node, sign int) applicationList {
	var found applicationList
	ast.Inspect(operand, func(node ast.Node) bool {
		if _, ok := node.(*ast.FuncLit); ok {
			return false
		}
		if ident, ok := node.(*ast.Ident); ok && f.settings.isOffset(ident.Name) {
			found = append(found, application{node: ident, sign: sign})
		}
		return true
	})
	return found
}

// operand is an operand whose value an operation applies, and the
// direction it moves the result in: -1 when the operation subtracts or
// negates it, +1 otherwise.
type operand struct {
	expr ast.Expr
	sign int
}

// appliedOperands returns the operands whose values node adds, subtracts,
// negates or converts, and reports whether node is such an operation.
func (s timeSettings) appliedOperands(node ast.Node) ([]operand, bool) {
	switch node := node.(type) {
	case *ast.BinaryExpr:
		if node.Op == token.ADD || node.Op == token.SUB {
			return []operand{{expr: node.X, sign: 1}, {expr: node.Y, sign: tokenSign(node.Op)}}, true
		}
	case *ast.UnaryExpr:
		if node.Op == token.SUB {
			return []operand{{expr: node.X, sign: -1}}, true
		}
	case *ast.AssignStmt:
		if node.Tok == token.ADD_ASSIGN || node.Tok == token.SUB_ASSIGN {
			sign := 1
			if node.Tok == token.SUB_ASSIGN {
				sign = -1
			}
			return operands(node.Rhs, sign), true
		}
	case *ast.CallExpr:
		if s.isConversion(node) {
			return operands(node.Args, 1), true
		}
	}
	return nil, false
}

// tokenSign returns -1 for token.SUB and +1 for any other operator.
func tokenSign(op token.Token) int {
	if op == token.SUB {
		return -1
	}
	return 1
}

// operands returns exprs as operands moving the result by sign.
func operands(exprs []ast.Expr, sign int) []operand {
	result := make([]operand, len(exprs))
	for index, expr := range exprs {
		result[index] = operand{expr: expr, sign: sign}
	}
	return result
}

// skippedOnceDoc documents time-skipped-duration-once.
const skippedOnceDoc = "subtract AccumulatedSkippedDuration exactly once per value\n\n" +
	"The offset is subtracted where one of settings.offsets is negated, as in " +
	"t.Add(-offset), or is the right operand of - or -=, and where one of " +
	"settings.toPhysical is called. It is added where one of settings.offsets " +
	"is an operand of + or +=, or the left operand of -, and where one of " +
	"settings.toLogical is called. Within a function, flags a statement or " +
	"header expression (an if or for condition, a switch tag, a range operand " +
	"or a case expression) that subtracts it twice from one value, or adds it " +
	"twice; converting a value one way and back, or taking the difference of " +
	"two offsets, as in cur.Offset() - old.Offset(), is not flagged. Also flags " +
	"an assignment whose new value derives from a variable's old one and " +
	"applies the offset in the same direction as the assignment in the " +
	"function that last adjusted that variable. Assigning a variable a value " +
	"that does not derive from its old one starts it afresh. Setting the " +
	"offset, storing it in a field or reading it is not applying it. Function " +
	"literals are functions of their own. Adjustments through different " +
	"variables are not tracked."

// skippedOnce flags subtracting the offset twice from one value.
func skippedOnce(settings timeSettings) *analysis.Analyzer {
	return syntax.SourceAnalyzer(syntax.RuleInfo(catalog(), idSkippedOnce), skippedOnceDoc, func(pass *analysis.Pass, file *ast.File) {
		scopes(file, func(body *ast.BlockStmt) {
			settings.checkStatements(pass, body.List, map[types.Object]int{})
		})
	})
}

// checkStatements checks the statements in order, with adjusted holding
// the variables already adjusted. The branches of an if, switch or select
// each start from what the statements before them adjusted, as only one of
// them runs, and the statements after them see what any continuing branch adjusted.
func (s timeSettings) checkStatements(pass *analysis.Pass, statements []ast.Stmt, adjusted map[types.Object]int) {
	for _, statement := range statements {
		s.checkStatement(pass, statement, adjusted)
	}
}

// checkStatement checks one statement; see checkStatements.
func (s timeSettings) checkStatement(pass *analysis.Pass, statement ast.Stmt, adjusted map[types.Object]int) {
	switch statement := statement.(type) {
	case *ast.BlockStmt:
		s.checkStatements(pass, statement.List, adjusted)
	case *ast.LabeledStmt:
		s.checkStatement(pass, statement.Stmt, adjusted)
	case *ast.IfStmt:
		s.checkOptional(pass, statement.Init, adjusted)
		s.checkSkipped(pass, statement.Cond, adjusted)
		s.checkBranches(pass, []ast.Stmt{statement.Body, statement.Else}, adjusted)
	case *ast.ForStmt:
		s.checkOptional(pass, statement.Init, adjusted)
		if statement.Cond != nil {
			s.checkSkipped(pass, statement.Cond, adjusted)
		}
		s.checkOptional(pass, statement.Post, adjusted)
		s.checkStatement(pass, statement.Body, adjusted)
	case *ast.RangeStmt:
		s.checkSkipped(pass, statement.X, adjusted)
		s.checkStatement(pass, statement.Body, adjusted)
	case *ast.SwitchStmt:
		s.checkOptional(pass, statement.Init, adjusted)
		if statement.Tag != nil {
			s.checkSkipped(pass, statement.Tag, adjusted)
		}
		s.checkBranches(pass, switchBranches(statement.Body.List), adjusted)
	case *ast.TypeSwitchStmt:
		s.checkOptional(pass, statement.Init, adjusted)
		s.checkStatement(pass, statement.Assign, adjusted)
		s.checkBranches(pass, switchBranches(statement.Body.List), adjusted)
	case *ast.SelectStmt:
		s.checkBranches(pass, statement.Body.List, adjusted)
	case *ast.CaseClause:
		for _, expr := range statement.List {
			s.checkSkipped(pass, expr, adjusted)
		}
		s.checkStatements(pass, statement.Body, adjusted)
	case *ast.CommClause:
		s.checkOptional(pass, statement.Comm, adjusted)
		s.checkStatements(pass, statement.Body, adjusted)
	case *ast.AssignStmt, *ast.ExprStmt, *ast.ReturnStmt, *ast.DeclStmt, *ast.SendStmt,
		*ast.GoStmt, *ast.DeferStmt, *ast.IncDecStmt:
		s.checkSkipped(pass, statement, adjusted)
	}
}

// checkOptional checks a statement that may be missing.
func (s timeSettings) checkOptional(pass *analysis.Pass, statement ast.Stmt, adjusted map[types.Object]int) {
	if statement != nil {
		s.checkStatement(pass, statement, adjusted)
	}
}

// checkBranches checks each branch from a copy of adjusted, then records
// the adjustments that reach the statements after the branches.
func (s timeSettings) checkBranches(pass *analysis.Pass, branches []ast.Stmt, adjusted map[types.Object]int) {
	after := make(map[types.Object]int)
	if slices.Contains(branches, nil) {
		maps.Copy(after, adjusted)
	}
	for _, branch := range branches {
		if branch == nil {
			continue
		}
		own := maps.Clone(adjusted)
		s.checkStatement(pass, branch, own)
		if !endsInReturn(branch) {
			maps.Copy(after, own)
		}
	}
	clear(adjusted)
	maps.Copy(adjusted, after)
}

func switchBranches(cases []ast.Stmt) []ast.Stmt {
	for _, stmt := range cases {
		if len(stmt.(*ast.CaseClause).List) == 0 {
			return cases
		}
	}
	return append(slices.Clone(cases), nil)
}

func endsInReturn(stmt ast.Stmt) bool {
	var statements []ast.Stmt
	switch stmt := stmt.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BlockStmt:
		statements = stmt.List
	case *ast.CaseClause:
		statements = stmt.Body
	case *ast.CommClause:
		statements = stmt.Body
	case *ast.IfStmt:
		return endsInReturn(stmt.Body) && endsInReturn(stmt.Else)
	case *ast.LabeledStmt:
		return endsInReturn(stmt.Stmt)
	}
	return len(statements) > 0 && endsInReturn(statements[len(statements)-1])
}

// checkSkipped reports a unit that applies the offset twice in one
// direction, and an assignment applying it again, in the direction it was
// last applied, to a variable in adjusted, which maps the variables the
// function adjusted to that direction. It records which variables the unit
// adjusts and which it starts afresh.
func (s timeSettings) checkSkipped(pass *analysis.Pass, unit ast.Node, adjusted map[types.Object]int) {
	assign, ok := unit.(*ast.AssignStmt)
	if !ok {
		s.checkApplications(pass, unit)
		return
	}
	compound := assign.Tok == token.ADD_ASSIGN || assign.Tok == token.SUB_ASSIGN
	if compound || len(assign.Lhs) != len(assign.Rhs) {
		direction := s.checkApplications(pass, assign)
		for _, target := range assign.Lhs {
			checkAssignedValue(pass, target, assign.Rhs, direction, compound, adjusted, adjusted)
		}
		return
	}
	for _, target := range assign.Lhs {
		s.checkApplications(pass, target)
	}
	// Each right-hand side reads the state before a parallel assignment.
	before := adjusted
	if len(assign.Lhs) > 1 {
		before = maps.Clone(adjusted)
	}
	for i, lhs := range assign.Lhs {
		direction := s.checkApplications(pass, assign.Rhs[i])
		checkAssignedValue(pass, lhs, assign.Rhs[i:i+1], direction, false, before, adjusted)
	}
}

func (s timeSettings) checkApplications(pass *analysis.Pass, unit ast.Node) int {
	values := s.applications(unit)
	for _, found := range values {
		if twice := found.twice(); twice != nil {
			pass.Reportf(twice.Pos(), "the skipped duration is applied twice in one expression")
		}
	}
	if len(values) == 0 {
		return 0
	}
	return values[strongestApplication(values)].net()
}

func checkAssignedValue(pass *analysis.Pass, target ast.Expr, rhs []ast.Expr, direction int, compound bool, before, adjusted map[types.Object]int) {
	ident, ok := ast.Unparen(target).(*ast.Ident)
	if !ok || isBlank(ident) {
		return
	}
	object := pass.TypesInfo.ObjectOf(ident)
	if object == nil {
		return
	}
	derived := compound || usesObject(pass.TypesInfo, rhs, object)
	switch {
	case direction != 0:
		if derived && before[object] == direction {
			pass.Reportf(ident.Pos(), "%s already had the skipped duration applied", ident.Name)
		}
		adjusted[object] = direction
	case !derived:
		delete(adjusted, object)
	}
}

// usesObject reports whether any of exprs uses object.
func usesObject(info *types.Info, exprs []ast.Expr, object types.Object) bool {
	return slices.ContainsFunc(exprs, func(expr ast.Expr) bool {
		found := false
		ast.Inspect(expr, func(node ast.Node) bool {
			ident, ok := node.(*ast.Ident)
			found = found || ok && info.Uses[ident] == object
			return !found
		})
		return found
	})
}

// historicalOffsetDoc documents time-historical-offset.
const historicalOffsetDoc = "convert a historical timestamp with the offset recorded at that time\n\n" +
	"Flags one of settings.historicalFields (or its Get-prefixed getter) that a " +
	"statement or header expression converts with the current offset: inside an " +
	"argument of one of settings.toPhysical or settings.toLogical, inside the receiver of an Add call " +
	"whose argument uses one of settings.offsets, or inside an operand of +, -, " +
	"+= or -= whose other operand uses one. Reading, comparing or checking the " +
	"field beside the offset is not converting it. Converting with the offset " +
	"recorded when the field was set, as Temporal's CreateTime does with the " +
	"initial skipped duration, is what the rule asks for. The header expressions " +
	"are those of time-skipped-duration-once. Function literals are checked as " +
	"functions of their own."

// historicalOffset flags historical timestamps converted with the current
// offset.
func historicalOffset(settings timeSettings) *analysis.Analyzer {
	return syntax.SourceAnalyzer(syntax.RuleInfo(catalog(), idHistoricalOffset), historicalOffsetDoc, func(pass *analysis.Pass, file *ast.File) {
		scopes(file, func(body *ast.BlockStmt) {
			units(body, func(unit ast.Node) {
				for _, field := range settings.convertedHistorical(unit) {
					pass.Reportf(field.Pos(), "%s is historical; convert it with the offset recorded when it was set, not the current one",
						field.Name)
				}
			})
		})
	})
}

// convertedHistorical returns the historical fields a unit converts with
// the current offset, outside function literals, in source order.
func (s timeSettings) convertedHistorical(unit ast.Node) []*ast.Ident {
	var converted []ast.Expr
	ast.Inspect(unit, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if s.isConversion(node) {
				converted = append(converted, node.Args...)
			} else if selector, ok := node.Fun.(*ast.SelectorExpr); ok && selector.Sel.Name == "Add" &&
				slices.ContainsFunc(node.Args, func(arg ast.Expr) bool { return s.mentionsOffset(arg) }) {
				converted = append(converted, selector.X)
			}
		case *ast.BinaryExpr:
			if node.Op == token.ADD || node.Op == token.SUB {
				converted = append(converted, s.offsetPartners(node.X, node.Y)...)
			}
		case *ast.AssignStmt:
			if (node.Tok == token.ADD_ASSIGN || node.Tok == token.SUB_ASSIGN) &&
				slices.ContainsFunc(node.Rhs, func(rhs ast.Expr) bool { return s.mentionsOffset(rhs) }) {
				converted = append(converted, node.Lhs...)
			}
		}
		return true
	})
	var fields []*ast.Ident
	for _, expr := range converted {
		ast.Inspect(expr, func(node ast.Node) bool {
			if _, ok := node.(*ast.FuncLit); ok {
				return false
			}
			if selector, ok := node.(*ast.SelectorExpr); ok && isHistorical(selector.Sel.Name, s.HistoricalFields) {
				fields = append(fields, selector.Sel)
			}
			return true
		})
	}
	slices.SortFunc(fields, func(a, b *ast.Ident) int { return cmp.Compare(a.Pos(), b.Pos()) })
	return slices.Compact(fields)
}

// offsetPartners returns each of the two operands whose partner uses one
// of the offsets.
func (s timeSettings) offsetPartners(x, y ast.Expr) []ast.Expr {
	var partners []ast.Expr
	if s.mentionsOffset(y) {
		partners = append(partners, x)
	}
	if s.mentionsOffset(x) {
		partners = append(partners, y)
	}
	return partners
}

// isHistorical reports whether name is one of the fields or its getter.
func isHistorical(name string, fields []string) bool {
	return slices.ContainsFunc(fields, func(field string) bool { return name == field || name == "Get"+field })
}
