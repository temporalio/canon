package idioms

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

const initName = "init"

// initializationRules describes the rules about package initialization and package state.
// noInitDoc explains what init-only-for-setup flags.
const noInitDoc = "Flags a package-level init function, in a non-generated file, that only assigns values to package-level " +
	"variables of its package: every statement is an assignment with = whose targets are such variables, so the " +
	"values belong in the variables' declarations. Effective Go names init's uses as initializations that cannot " +
	"be expressed as declarations and verifying or repairing program state, so an init that calls functions as " +
	"statements, such as registering a plugin or a flag, branches, loops, or sets fields or elements is not " +
	"flagged. Nor is an init whose assigned value refers, through the package's functions, methods and " +
	"variables, to the variable it assigns, as a command table whose help command lists the table does: " +
	"declaring the variable with that value is an initialization cycle the compiler rejects."

// mutableGlobalsDoc explains what mutable-globals flags.
const mutableGlobalsDoc = "Flags a package-level variable, declared in a non-generated file, that some function or function " +
	"literal assigns to, increments, decrements or takes the address of, directly or through a field, index or " +
	"dereference. Package initialization runs once and is not a run-time change: package-level initializers, such " +
	"as one that takes a variable's address in another variable's initializer, and the bodies of init functions, " +
	"which the language runs as part of package initialization, are not followed, so a variable that only an init " +
	"function assigns is not flagged. Function literals in an init function are followed, since they may run " +
	"later. Calls of pointer methods are not followed."

// languageRules describes the rules about using the language's types, verbs and statements.
// formatQuoteVerbDoc explains what format-quote-verb flags.
const formatQuoteVerbDoc = "Flags a literal format string containing '%s', '%v', \"%s\" or \"%v\" in a call to a function or " +
	"method whose name ends in f, such as Printf, Errorf or Fatalf. %q is for output meant for people, so text " +
	"built with fmt.Sprintf, fmt.Fprintf or fmt.Appendf, or with a printf wrapper of theirs, in a query language, " +
	"where the quotes delimit string " +
	"literals, is not flagged: a format that compares a quoted verb with =, < or >, as in WorkflowId = '%s', a list of values after IN (, or one of the words " +
	"SELECT, WHERE, BETWEEN, LIKE or STARTS_WITH in any case. Nor is such text made of single-quoted tokens and " +
	"nothing else people read, a format whose every verb is between single quotes and that has no word outside " +
	"them, such as '%s' passed to a SQL parser: %q writes double quotes and Go escapes, not that syntax. Nor is " +
	"such text whose only quoted verbs are JSON strings, a double-quoted %s or %v after a key and colon, as in " +
	"{\"RunId\":\"%s\"}, or before a colon after { or a comma, as in {\"%s\": 1}: Go quoting is not JSON quoting. " +
	"A quoted operand from strings.Join is also exempt. A printf wrapper of those functions, found as vet's printf check finds wrappers, in this package or one it " +
	"imports, is a function or method whose last parameters are a format string and ...any or ...interface{} and " +
	"that passes both, the arguments with ..., to one of those functions or to another such wrapper, as a SQL " +
	"builder's Myprintf passes them to fmt.Appendf. The Google guide leaves how such builders quote to their language."

func checkQuoteVerb(pass *analysis.Pass) {
	exportTextBuilders(pass)
	syntax.EachCall(pass, func(call *ast.CallExpr) {
		if !strings.HasSuffix(syntax.CalleeName(call), "f") {
			return
		}
		builds := buildsText(pass, syntax.CalleeFunc(pass, call))
		index := formatParameter(pass, call)
		for i, arg := range call.Args {
			if index >= 0 && i != index {
				continue
			}
			value, ok := syntax.StringLiteral(arg)
			if !ok || !hasQuotedVerb(value) || builds && (isQuery(value) || isQuotedToken(value)) {
				continue
			}
			if index >= 0 {
				value = withoutQuotedJoins(pass, value, call.Args[index+1:], call.Ellipsis.IsValid())
			}
			if builds {
				value = withoutJSONStrings(value)
			}
			if hasQuotedVerb(value) {
				pass.Reportf(arg.Pos(), "use %%q instead of quoting %%s or %%v by hand")
			}
		}
	})
}

func formatParameter(pass *analysis.Pass, call *ast.CallExpr) int {
	sig, ok := pass.TypesInfo.TypeOf(call.Fun).(*types.Signature)
	if !ok {
		return -1
	}
	params := sig.Params()
	if index := params.Len() - 2; sig.Variadic() && index >= 0 && types.Identical(params.At(index).Type(), types.Typ[types.String]) {
		return index
	}
	return -1
}

func withoutQuotedJoins(pass *analysis.Pass, format string, args []ast.Expr, spread bool) string {
	if spread {
		return format
	}
	var masked []byte
	for verb := range syntax.FormatVerbs(format) {
		if verb.Verb != 's' && verb.Verb != 'v' || verb.End-verb.Start != 2 ||
			verb.Start == 0 || verb.End == len(format) || verb.Arg >= len(args) {
			continue
		}
		quote := format[verb.Start-1]
		if (quote != '\'' && quote != '"') || format[verb.End] != quote {
			continue
		}
		operand, ok := ast.Unparen(args[verb.Arg]).(*ast.CallExpr)
		if ok && syntax.IsPackageFunc(syntax.CalleeFunc(pass, operand), "strings", "Join") {
			if masked == nil {
				masked = []byte(format)
			}
			masked[verb.Start] = ' '
		}
	}
	if masked == nil {
		return format
	}
	return string(masked)
}

// buildsText reports whether fn is fmt.Sprintf, fmt.Fprintf or fmt.Appendf,
// which build text that may be meant for a machine rather than a person, or
// a printf wrapper of them.
func buildsText(pass *analysis.Pass, fn *types.Func) bool {
	if syntax.IsPackageFunc(fn, fmtPath, "Sprintf") || syntax.IsPackageFunc(fn, fmtPath, "Fprintf") || syntax.IsPackageFunc(fn, fmtPath, "Appendf") {
		return true
	}
	return fn != nil && pass.ImportObjectFact(fn.Origin(), new(textBuilderFact))
}

// textBuilderFact marks a printf wrapper of a function that builds text: it
// passes its format and arguments to fmt.Sprintf, fmt.Fprintf, fmt.Appendf
// or another such wrapper.
type textBuilderFact struct{}

// AFact marks textBuilderFact as an analysis fact.
func (*textBuilderFact) AFact() {}

func (*textBuilderFact) String() string { return "builds text" }

// exportTextBuilders finds the package's printf wrappers of functions that
// build text, as vet's printf check finds wrappers, and exports a fact for
// each, until no more are found.
func exportTextBuilders(pass *analysis.Pass) {
	decls := map[*types.Func]*ast.FuncDecl{}
	for _, file := range pass.Files {
		for _, decl := range syntax.FuncDecls([]*ast.File{file}) {
			if fn, ok := pass.TypesInfo.Defs[decl.Name].(*types.Func); ok {
				decls[fn] = decl
			}
		}
	}
	for found := true; found; {
		found = false
		for fn, decl := range decls {
			if !pass.ImportObjectFact(fn, new(textBuilderFact)) && wrapsTextBuilder(pass, fn, decl) {
				pass.ExportObjectFact(fn, new(textBuilderFact))
				found = true
			}
		}
	}
}

// wrapsTextBuilder reports whether fn's last parameters are a format string
// and ...any, and its body passes both to a function that builds text.
func wrapsTextBuilder(pass *analysis.Pass, fn *types.Func, decl *ast.FuncDecl) bool {
	params := fn.Signature().Params()
	if !fn.Signature().Variadic() || params.Len() < 2 {
		return false
	}
	format, args := params.At(params.Len()-2), params.At(params.Len()-1)
	if basic, ok := format.Type().Underlying().(*types.Basic); !ok || basic.Kind() != types.String {
		return false
	}
	if slice, ok := args.Type().(*types.Slice); !ok || !types.IsInterface(slice.Elem()) {
		return false
	}
	found := false
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || found || !call.Ellipsis.IsValid() || len(call.Args) < 2 {
			return !found
		}
		last, beforeLast := syntax.IdentObject(pass, call.Args[len(call.Args)-1]), syntax.IdentObject(pass, call.Args[len(call.Args)-2])
		found = last == args && beforeLast == format && buildsText(pass, syntax.CalleeFunc(pass, call))
		return !found
	})
	return found
}

// queryKeywords are words of SQL and Temporal's visibility query language
// that rarely appear in prose.
func queryKeywords() []string {
	return []string{"select", "where", "between", "like", "starts_with"}
}

// inList matches the IN or NOT IN of a query's list of values, as in
// ScheduleId IN ('%s', '%s').
var inList = regexp.MustCompile(`(?i)\bin\s*\(`)

// comparedVerb matches a quoted verb compared with =, < or >, as in
// WorkflowId = '%s' or StartTime <= "%v".
var comparedVerb = regexp.MustCompile(`[=<>]\s*['"]%[-+# 0-9.*]*[a-zA-Z]['"]`)

// isQuery reports whether a format string is query syntax, in which quotes
// delimit string literals: it compares a quoted verb with =, < or >, lists
// values with IN (...), or uses a query keyword. An = elsewhere, as in
// "use force=true", says nothing about the quotes.
func isQuery(format string) bool {
	if comparedVerb.MatchString(format) || inList.MatchString(format) {
		return true
	}
	fields := strings.FieldsFunc(strings.ToLower(format), func(r rune) bool {
		return !unicode.IsLetter(r) && r != '_'
	})
	return slices.ContainsFunc(fields, func(field string) bool { return slices.Contains(queryKeywords(), field) })
}

// singleQuotedVerb matches a formatting verb, with its flags, width and
// precision, between single quotes.
var singleQuotedVerb = regexp.MustCompile(`'%[-+# 0-9.*]*[a-zA-Z]'`)

// isQuotedToken reports whether a format builds single-quoted tokens and
// nothing else people read: every verb is between single quotes and no word
// is outside them, as in '%s' or ('%s', '%s'), string literals of SQL or a
// shell, which %q, with its double quotes and Go escapes, would not write.
func isQuotedToken(format string) bool {
	rest := strings.ReplaceAll(singleQuotedVerb.ReplaceAllString(format, ""), "%%", "")
	return !strings.ContainsFunc(rest, unicode.IsLetter) && !strings.Contains(rest, "%")
}

// jsonString matches a double-quoted %s or %v that is a JSON string: a
// value after a key and colon, as in {"RunId":"%s"}, or a key before a colon
// after { or a comma.
var jsonString = regexp.MustCompile(`"\s*:\s*"%[sv]"|[{,]\s*"%[sv]"\s*:`)

// withoutJSONStrings removes the JSON strings from a format, in which the
// quotes are JSON's syntax rather than quoting for people.
func withoutJSONStrings(format string) string {
	return jsonString.ReplaceAllString(format, "")
}

func hasQuotedVerb(format string) bool {
	for _, quoted := range []string{`'%s'`, `'%v'`, `"%s"`, `"%v"`} {
		if strings.Contains(format, quoted) {
			return true
		}
	}
	return false
}

func checkInit(pass *analysis.Pass) {
	var definitions map[types.Object][]ast.Node
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == initName && onlyDeclarable(pass, fn.Body.List) {
				if definitions == nil {
					definitions = packageDefinitions(pass)
				}
				if makesCycle(pass, definitions, fn.Body.List) {
					continue
				}
				pass.Reportf(fn.Name.Pos(), "init only assigns package-level variables; initialize them in their declarations")
			}
		}
	}
}

// onlyDeclarable reports whether the statements are one or more plain
// assignments to package-level variables of the package, which declarations
// could express.
// packageDefinitions maps each package-level function, method and variable
// of the package to the syntax that defines it: a function's body, a
// variable's initializer.
func packageDefinitions(pass *analysis.Pass) map[types.Object][]ast.Node {
	definitions := map[types.Object][]ast.Node{}
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if object := pass.TypesInfo.Defs[decl.Name]; object != nil && decl.Body != nil {
					definitions[object] = append(definitions[object], decl.Body)
				}
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					value, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for _, name := range value.Names {
						if object := pass.TypesInfo.Defs[name]; object != nil {
							for _, initializer := range value.Values {
								definitions[object] = append(definitions[object], initializer)
							}
						}
					}
				}
			}
		}
	}
	return definitions
}

// makesCycle reports whether declaring any assigned variable with its value
// would make an initialization cycle: the value refers, through the
// package's functions, methods and variables, to the variable itself.
func makesCycle(pass *analysis.Pass, definitions map[types.Object][]ast.Node, statements []ast.Stmt) bool {
	for _, statement := range statements {
		assign := statement.(*ast.AssignStmt)
		for i, target := range assign.Lhs {
			variable := pass.TypesInfo.Uses[target.(*ast.Ident)]
			values := assign.Rhs
			if len(assign.Lhs) == len(assign.Rhs) {
				values = assign.Rhs[i : i+1]
			}
			if refersTo(pass, definitions, values, variable) {
				return true
			}
		}
	}
	return false
}

// refersTo reports whether the nodes refer to target, directly or through
// the definitions of the package-level objects they refer to.
func refersTo[N ast.Node](pass *analysis.Pass, definitions map[types.Object][]ast.Node, nodes []N, target types.Object) bool {
	seen := map[types.Object]bool{}
	var pending []ast.Node
	for _, node := range nodes {
		pending = append(pending, node)
	}
	for len(pending) > 0 {
		node := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		found := false
		ast.Inspect(node, func(node ast.Node) bool {
			ident, ok := node.(*ast.Ident)
			if !ok || found {
				return !found
			}
			object := pass.TypesInfo.Uses[ident]
			if fn, ok := object.(*types.Func); ok {
				object = fn.Origin()
			}
			if object == target {
				found = true
			} else if object != nil && !seen[object] {
				seen[object] = true
				pending = append(pending, definitions[object]...)
			}
			return true
		})
		if found {
			return true
		}
	}
	return false
}

func onlyDeclarable(pass *analysis.Pass, statements []ast.Stmt) bool {
	for _, statement := range statements {
		assign, _ := statement.(*ast.AssignStmt)
		if assign == nil || assign.Tok != token.ASSIGN {
			return false
		}
		for _, target := range assign.Lhs {
			ident, _ := target.(*ast.Ident)
			if ident == nil || pass.TypesInfo.Uses[ident] == nil || pass.TypesInfo.Uses[ident].Parent() != pass.Pkg.Scope() {
				return false
			}
		}
	}
	return len(statements) > 0
}

func checkMutableGlobals(pass *analysis.Pass) {
	globals := map[types.Object]*ast.Ident{}
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, decl := range file.Decls {
			gen, _ := decl.(*ast.GenDecl)
			if gen == nil || gen.Tok != token.VAR {
				continue
			}
			for _, name := range syntax.SpecNames(gen) {
				if object := pass.TypesInfo.Defs[name]; object != nil {
					globals[object] = name
				}
			}
		}
	}
	reported := map[types.Object]bool{}
	report := func(expr ast.Expr) {
		object := syntax.IdentObject(pass, syntax.RootOf(expr))
		if name, ok := globals[object]; ok && !reported[object] {
			reported[object] = true
			pass.Reportf(name.Pos(), "package-level variable %s is modified at run time", name.Name)
		}
	}
	for _, file := range pass.Files {
		eachFunctionBody(file, func(body *ast.BlockStmt) { syntax.ModifiedTargets(body, report) })
	}
}

// eachFunctionBody calls visit for the body of each outermost function
// declaration or function literal in the file, leaving out package-level
// initializers and the bodies of init functions, which run once at package
// initialization. Function literals in an init function are visited, since
// they may run later.
func eachFunctionBody(file *ast.File, visit func(body *ast.BlockStmt)) {
	ast.Inspect(file, func(node ast.Node) bool {
		switch fn := node.(type) {
		case *ast.FuncDecl:
			if fn.Recv == nil && fn.Name.Name == initName {
				return true
			}
			if fn.Body != nil {
				visit(fn.Body)
			}
			return false
		case *ast.FuncLit:
			visit(fn.Body)
			return false
		}
		return true
	})
}
