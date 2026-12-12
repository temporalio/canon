package googlestyle

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

const initName = "init"

// mustDoc explains what must-functions flags.
const mustDoc = "Flags a function named Must or Must followed by an upper-case letter (or must...) whose body " +
	"does nothing that stops the program or the test on failure: it calls none of panic, log's Fatal " +
	"and Panic functions, os.Exit, t.Fatal, t.Fatalf, t.FailNow, t.Skip, testify's require or another " +
	"Must function. Test helpers that stop the test follow the convention too. It also flags a call to " +
	"such a function from inside a function declaration in a file that is not test code, unless the caller is init " +
	"or itself a Must function, or the call takes no input: its arguments, and a method's receiver, are built " +
	"from constants alone, as regexp.MustCompile(`^v\\d+$`) or sp.MustRegister(\"op\", NewProcessor(handler{})) " +
	"on sp := NewServiceProcessor(\"svc\") are. Built from constants alone are a constant, nil or a function; a " +
	"composite literal, or its address, whose elements are; a conversion, or a call of a constructor (a function " +
	"or method whose name starts with New or new, which builds its value from its arguments) whose arguments " +
	"and receiver are, while any other call, such as os.Getenv(\"N\"), may read input of its own; and a local variable that its function assigns at least once, only such values, and whose " +
	"address it never takes. Such a call fails, if ever, on every run, as a programmer error testing finds, " +
	"never on \"things like user input\", which the guide keeps Must functions away from; a parameter or a " +
	"package-level variable may hold input. Test code is a _test.go file or a file that imports testing, testify or " +
	"gomock, such as a package of tests' shared suite code. Calls in package-level variable initializers are allowed. Not Must " +
	"functions: a Must-named function with an empty body, which is a marker method sealing an " +
	"interface (mustImplementResult); a chaining builder method that returns its receiver's " +
	"type, such as a query builder's MustNot; and a predicate, whose only result is a bool, such as " +
	"mustBeFresh() bool, which says whether something must happen. The guide's Must functions return the value " +
	"they made, or nothing, so a bool alone is read as an answer, not a made value."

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

// noLibraryPanicDoc explains what no-library-panic flags.
const noLibraryPanicDoc = "Flags a call of the panic builtin, in a function declaration in a file of library code: not a test file " +
	"(a _test.go file, or a file that imports testing, testify or gomock, such as a package of tests' shared " +
	"environment code, which runs only in tests), and not in package main, that reports a failure the code could " +
	"return as an error: its argument uses a local variable, parameter or field whose type implements error, as in " +
	"panic(err) or panic(fmt.Sprintf(\"load: %v\", err)), or it runs in the block of an if that checks such a " +
	"value != nil (alone or joined by &&) or in the else of one that checks == nil. Effective Go reserves panic " +
	"for when \"the program simply cannot continue\" and calls it \"a way to indicate that something impossible " +
	"has happened\", so a panic on an impossible state or on API misuse, such as the default of an exhaustive " +
	"switch or Next called without HasNext, is not flagged. Nor are panics in init, Effective Go's counterexample " +
	"of a library that truly cannot set itself up; panics in functions named Must or must; and a re-panic of a " +
	"value assigned the result of recover, or a type assertion of one, in the same function, which resumes a panic " +
	"already under way after cleaning up. Function literals at package level are not checked."

// noConstructorGoroutineDoc explains what no-constructor-goroutine flags.
const noConstructorGoroutineDoc = "Flags go statements directly in the body of init or of a constructor: a function or method whose name " +
	"starts with New or new and that returns a result. A New function that returns nothing constructs nothing and " +
	"is not flagged. Function literals in the body are not followed, since they may run later. Nor is a goroutine " +
	"that waits for a stop signal a method of the package gives, so its end is evident: the function literal or " +
	"the package's function or method that the go statement runs receives from a struct field (as in <-p.stopCh, a " +
	"select case included) that a method closes with close(p.stopCh). It may also exit after receiving from Done " +
	"on a context derived in the constructor by a context.WithCancel, WithDeadline or WithTimeout call or its " +
	"cause variant. The constructor must store the associated cancel function on the returned instance in a " +
	"field a method calls, as in Stop calling s.stopFn(). The goroutine may receive the context as an argument, " +
	"capture it or read it from the returned instance. The check follows direct constructor stores and returns, " +
	"and examines the receive and exit path in the goroutine's own body, assuming calls there return. " +
	"Nor is a goroutine whose lifetime a " +
	"test cleanup bounds: the go statement uses a local variable declared in the same statement as one that the " +
	"argument of a testing Cleanup call in the body uses, such as a done channel the cleanup waits on, or the " +
	"context whose cancel function the cleanup calls, so the goroutine's end is evident, as the Google guide's " +
	"goroutine lifetimes section asks."

func initializationRules() []entry {
	return []entry{
		{
			info:  rule.Info{ID: "init-only-for-setup", Source: effectiveGo, Class: rule.Style, Family: "idioms", Summary: "use init only for initialization that declarations cannot express"}.Mirroring(rule.Whole("gochecknoinits")),
			doc:   noInitDoc,
			check: checkInit,
		},
		{
			info:  rule.Info{ID: "mutable-globals", Source: googleStyle, Class: rule.Risk, Family: "idioms", Summary: "no mutable package-level variables"}.Mirroring(rule.Whole("gochecknoglobals")),
			doc:   mutableGlobalsDoc,
			check: checkMutableGlobals,
		},
		{
			info:  rule.Info{ID: "must-functions", Source: googleStyle, Class: rule.Bug, Family: "errors", Summary: "a Must function panics on failure and is called only at package initialization or in tests"},
			doc:   mustDoc,
			check: checkMust,
		},
		{
			info:  rule.Info{ID: "no-library-panic", Source: effectiveGo, Class: rule.Risk, Family: "errors", Summary: "keep panic out of library code; return errors"},
			doc:   noLibraryPanicDoc,
			check: checkLibraryPanic,
		},
		{
			info:  rule.Info{ID: "no-constructor-goroutine", Source: googleStyle, Class: rule.Risk, Family: "concurrency", Summary: "do not spawn goroutines in constructors or init"},
			doc:   noConstructorGoroutineDoc,
			check: checkConstructorGoroutine,
		},
	}
}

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

// channelDirectionDoc explains what channel-direction flags.
const channelDirectionDoc = "Flags a bidirectional channel parameter of a function declaration whose body only sends on it (or " +
	"closes it), or only receives from it (including range). A parameter used any other way, such as passed to " +
	"another function, is not flagged. A function whose signature is not its own to choose is skipped: a method " +
	"that implements a method of the same name of an interface declared in the package or a package it imports " +
	"directly (as no-get-prefix decides), and a function or method the package uses as a value rather than " +
	"calling it, such as one returned as a Handler func(out chan string), since a function type fixes its " +
	"parameters."

// unexportedDefaultDoc explains what unexported-default flags.
const unexportedDefaultDoc = "Flags exported package-level names (other than methods) in non-test files of package main, which no " +
	"package can import, and exported functions that are not Test, Benchmark, Fuzz or Example functions in " +
	"_test.go files of package main or of an external test package (package x_test). An in-package test file of " +
	"any other package, such as export_test.go, may export names for its external test package and is not checked."

func languageRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: "format-quote-verb", Source: googleStyle, Class: rule.Style, Family: "idioms", Summary: "use %q for strings that need quoting"},
			doc:  formatQuoteVerbDoc,
			configure: func(analyzer *analysis.Analyzer) {
				analyzer.FactTypes = []analysis.Fact{new(textBuilderFact)}
				analyzer.Run = syntax.Reporting(checkQuoteVerb)
			},
		},
		{
			info:  rule.Info{ID: "channel-direction", Source: googleStyle, Class: rule.Style, Family: "concurrency", Summary: "channel parameters are directional when the function only sends or only receives"},
			doc:   channelDirectionDoc,
			check: checkChannelDirection,
		},
		{
			info:  rule.Info{ID: "unexported-default", Source: googleStyle, Class: rule.Style, Family: "api", Summary: "unexported is the default; export only what other packages use"},
			doc:   unexportedDefaultDoc,
			check: checkUnexportedDefault,
		},
	}
}

func checkQuoteVerb(pass *analysis.Pass) {
	exportTextBuilders(pass)
	eachCall(pass, func(call *ast.CallExpr) {
		if !strings.HasSuffix(syntax.CalleeName(call), "f") {
			return
		}
		builds := buildsText(pass, calleeFunc(pass, call))
		index := formatParameter(pass, call)
		for i, arg := range call.Args {
			if index >= 0 && i != index {
				continue
			}
			value, ok := stringLiteral(arg)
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
	for verb := range formatVerbs(format) {
		if verb.verb != 's' && verb.verb != 'v' || verb.end-verb.start != 2 ||
			verb.start == 0 || verb.end == len(format) || verb.arg >= len(args) {
			continue
		}
		quote := format[verb.start-1]
		if (quote != '\'' && quote != '"') || format[verb.end] != quote {
			continue
		}
		operand, ok := ast.Unparen(args[verb.arg]).(*ast.CallExpr)
		if ok && isPackageFunc(calleeFunc(pass, operand), "strings", "Join") {
			if masked == nil {
				masked = []byte(format)
			}
			masked[verb.start] = ' '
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
	if isPackageFunc(fn, fmtPath, "Sprintf") || isPackageFunc(fn, fmtPath, "Fprintf") || isPackageFunc(fn, fmtPath, "Appendf") {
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
		last, beforeLast := identObject(pass, call.Args[len(call.Args)-1]), identObject(pass, call.Args[len(call.Args)-2])
		found = last == args && beforeLast == format && buildsText(pass, calleeFunc(pass, call))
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

// channelUse is how a function body uses a channel parameter.
type channelUse struct {
	sends    int
	receives int
	escapes  int
}

func checkChannelDirection(pass *analysis.Pass) {
	interfaces := newInterfaceScope(pass.Pkg)
	values := funcValues(pass)
	for _, file := range syntax.Handwritten(pass.Files) {
		for _, decl := range file.Decls {
			fn, _ := decl.(*ast.FuncDecl)
			if fn == nil || fn.Body == nil {
				continue
			}
			object, _ := pass.TypesInfo.Defs[fn.Name].(*types.Func)
			if object == nil || values[object] || interfaces.implements(object) {
				continue
			}
			for _, ident := range bidirectionalChannels(pass, fn.Type.Params) {
				reportDirection(pass, ident, channelUses(pass, ident, fn.Body))
			}
		}
	}
}

// funcValues returns the functions and methods of the package that are used
// as values rather than called, whose signature a function type then fixes.
func funcValues(pass *analysis.Pass) map[*types.Func]bool {
	called := map[*ast.Ident]bool{}
	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			if call, ok := node.(*ast.CallExpr); ok {
				switch fun := ast.Unparen(call.Fun).(type) {
				case *ast.Ident:
					called[fun] = true
				case *ast.SelectorExpr:
					called[fun.Sel] = true
				case *ast.IndexExpr:
					called[calleeIdent(fun.X)] = true
				case *ast.IndexListExpr:
					called[calleeIdent(fun.X)] = true
				}
			}
			return true
		})
	}
	values := map[*types.Func]bool{}
	for ident, object := range pass.TypesInfo.Uses {
		if fn, ok := object.(*types.Func); ok && fn.Pkg() == pass.Pkg && !called[ident] {
			values[fn.Origin()] = true
		}
	}
	return values
}

// calleeIdent returns the identifier naming a called function, if any.
func calleeIdent(fun ast.Expr) *ast.Ident {
	switch fun := ast.Unparen(fun).(type) {
	case *ast.Ident:
		return fun
	case *ast.SelectorExpr:
		return fun.Sel
	}
	return nil
}

func bidirectionalChannels(pass *analysis.Pass, fields *ast.FieldList) []*ast.Ident {
	var channels []*ast.Ident
	for _, field := range fields.List {
		if channel, ok := field.Type.(*ast.ChanType); ok && channel.Dir == ast.SEND|ast.RECV {
			for _, name := range field.Names {
				if pass.TypesInfo.Defs[name] != nil {
					channels = append(channels, name)
				}
			}
		}
	}
	return channels
}

func reportDirection(pass *analysis.Pass, ident *ast.Ident, use channelUse) {
	if use.escapes > 0 {
		return
	}
	switch {
	case use.sends > 0 && use.receives == 0:
		pass.Reportf(ident.Pos(), "%s is only sent on; declare it chan<-", ident.Name)
	case use.receives > 0 && use.sends == 0:
		pass.Reportf(ident.Pos(), "%s is only received from; declare it <-chan", ident.Name)
	}
}

// channelUses classifies every use of the parameter in the body by the node
// that contains it.
func channelUses(pass *analysis.Pass, ident *ast.Ident, body *ast.BlockStmt) channelUse {
	var channel channelUse
	object := pass.TypesInfo.Defs[ident]
	var stack []ast.Node
	ast.Inspect(body, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if found, ok := node.(*ast.Ident); ok && pass.TypesInfo.Uses[found] == object {
			classify(pass, found, stack[len(stack)-1], &channel)
		}
		stack = append(stack, node)
		return true
	})
	return channel
}

func classify(pass *analysis.Pass, ident *ast.Ident, parent ast.Node, use *channelUse) {
	switch parent := parent.(type) {
	case *ast.SendStmt:
		if parent.Chan == ident {
			use.sends++
			return
		}
	case *ast.UnaryExpr:
		if parent.Op == token.ARROW {
			use.receives++
			return
		}
	case *ast.RangeStmt:
		if parent.X == ident {
			use.receives++
			return
		}
	case *ast.CallExpr:
		if isBuiltinCall(pass, parent, "close") {
			use.sends++
			return
		}
		if isBuiltinCall(pass, parent, "len") || isBuiltinCall(pass, parent, "cap") {
			return
		}
	}
	use.escapes++
}

func identObject(pass *analysis.Pass, expr ast.Expr) types.Object {
	ident, _ := expr.(*ast.Ident)
	if ident == nil {
		return nil
	}
	if object := pass.TypesInfo.Defs[ident]; object != nil {
		return object
	}
	return pass.TypesInfo.Uses[ident]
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
			for _, name := range specNames(gen) {
				if object := pass.TypesInfo.Defs[name]; object != nil {
					globals[object] = name
				}
			}
		}
	}
	reported := map[types.Object]bool{}
	report := func(expr ast.Expr) {
		object := identObject(pass, rootOf(expr))
		if name, ok := globals[object]; ok && !reported[object] {
			reported[object] = true
			pass.Reportf(name.Pos(), "package-level variable %s is modified at run time", name.Name)
		}
	}
	for _, file := range pass.Files {
		eachFunctionBody(file, func(body *ast.BlockStmt) { modifiedTargets(body, report) })
	}
}

// modifiedTargets calls visit for each expression the body assigns to,
// increments, decrements or takes the address of.
func modifiedTargets(body *ast.BlockStmt, visit func(target ast.Expr)) {
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			for _, target := range node.Lhs {
				visit(target)
			}
		case *ast.IncDecStmt:
			visit(node.X)
		case *ast.UnaryExpr:
			if node.Op == token.AND {
				visit(node.X)
			}
		}
		return true
	})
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

// rootOf strips field selections, indexing, dereferences and parentheses to
// find the variable an expression modifies.
func rootOf(expr ast.Expr) ast.Expr {
	for {
		switch inner := expr.(type) {
		case *ast.SelectorExpr:
			expr = inner.X
		case *ast.IndexExpr:
			expr = inner.X
		case *ast.StarExpr:
			expr = inner.X
		case *ast.ParenExpr:
			expr = inner.X
		default:
			return expr
		}
	}
}

func checkLibraryPanic(pass *analysis.Pass) {
	if pass.Pkg.Name() == mainPackage {
		return
	}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		if isTestCode(pass, file) {
			continue
		}
		for _, decl := range file.Decls {
			fn, _ := decl.(*ast.FuncDecl)
			if fn == nil || fn.Body == nil || isMustName(fn.Name.Name) || fn.Recv == nil && fn.Name.Name == initName {
				continue
			}
			reportErrorPanics(pass, fn.Body)
		}
	}
}

// reportErrorPanics reports the panics in the body that report an error:
// with an argument that carries one (see carriesError), or in a branch that
// runs when one is not nil (see failureBranch). Re-panics of recovered
// values are left alone.
func reportErrorPanics(pass *analysis.Pass, body *ast.BlockStmt) {
	recovered := recoveredValues(pass, body)
	var failures []ast.Node
	inFailure := func(pos token.Pos) bool {
		return slices.ContainsFunc(failures, func(branch ast.Node) bool { return within(pos, branch) })
	}
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.IfStmt:
			if branch := failureBranch(pass, node); branch != nil {
				failures = append(failures, branch)
			}
		case *ast.CallExpr:
			if isBuiltinCall(pass, node, panicBuiltin) && !recovered[identObject(pass, node.Args[0])] &&
				(carriesError(pass, node.Args[0]) || inFailure(node.Pos())) {
				pass.Reportf(node.Pos(), "library code returns an error instead of panicking")
			}
		}
		return true
	})
}

// failureBranch returns the branch of the if that runs when an error value
// is not nil: the block of if err != nil (alone or joined by &&), or the
// else of if err == nil. It returns nil for any other if.
func failureBranch(pass *analysis.Pass, check *ast.IfStmt) ast.Node {
	if comparesError(pass, check.Cond, token.NEQ) {
		return check.Body
	}
	if check.Else != nil && comparesError(pass, check.Cond, token.EQL) {
		return check.Else
	}
	return nil
}

// comparesError reports whether cond compares a value whose type implements
// error with nil using op; with token.NEQ, either side of && may.
func comparesError(pass *analysis.Pass, cond ast.Expr, op token.Token) bool {
	binary, _ := ast.Unparen(cond).(*ast.BinaryExpr)
	if binary == nil {
		return false
	}
	if binary.Op == token.LAND && op == token.NEQ {
		return comparesError(pass, binary.X, op) || comparesError(pass, binary.Y, op)
	}
	return binary.Op == op && (isNil(pass, binary.Y) && implementsError(pass.TypesInfo.TypeOf(binary.X)) ||
		isNil(pass, binary.X) && implementsError(pass.TypesInfo.TypeOf(binary.Y)))
}

// carriesError reports whether the expression uses a local variable,
// parameter or field whose type implements error: the panic reports a
// failure the function was handed, as in panic(err) or
// panic(fmt.Sprintf("load: %v", err)). Package-level error variables are
// values the package defines, not failures it received.
func carriesError(pass *analysis.Pass, expr ast.Expr) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok {
			v, _ := pass.TypesInfo.Uses[ident].(*types.Var)
			found = found || v != nil && v.Parent() != v.Pkg().Scope() && implementsError(v.Type())
		}
		return !found
	})
	return found
}

// implementsError reports whether values of the type are errors.
func implementsError(t types.Type) bool {
	errorInterface, _ := errorType().Underlying().(*types.Interface)
	return t != nil && types.Implements(t, errorInterface)
}

// recoveredValues returns the variables the body assigns the result of
// recover to, or a type assertion of one of them, as in
// err, ok := r.(error). Panicking with one of them resumes a panic that was
// already under way, after cleaning up, and starts none.
func recoveredValues(pass *analysis.Pass, body *ast.BlockStmt) map[types.Object]bool {
	recovered := map[types.Object]bool{}
	ast.Inspect(body, func(node ast.Node) bool {
		if assign, ok := node.(*ast.AssignStmt); ok && len(assign.Rhs) == 1 && fromRecover(pass, recovered, assign.Rhs[0]) {
			recovered[identObject(pass, assign.Lhs[0])] = true
		}
		return true
	})
	delete(recovered, nil)
	return recovered
}

// fromRecover reports whether the value is a call of recover or a type
// assertion of a recovered variable.
func fromRecover(pass *analysis.Pass, recovered map[types.Object]bool, value ast.Expr) bool {
	switch value := ast.Unparen(value).(type) {
	case *ast.CallExpr:
		return isBuiltinCall(pass, value, "recover")
	case *ast.TypeAssertExpr:
		return recovered[identObject(pass, value.X)]
	}
	return false
}

func checkUnexportedDefault(pass *analysis.Pass) {
	// An in-package test file of a library may export names for the external
	// test package, as export_test.go files do. Nothing imports package main
	// or an external test package.
	if pass.Pkg.Name() != mainPackage && !strings.HasSuffix(pass.Pkg.Name(), testSuffix) {
		return
	}
	for _, file := range syntax.Handwritten(pass.Files) {
		test := syntax.IsTest(pass.Fset, file)
		for _, name := range topLevelNames(file) {
			if !ast.IsExported(name.Name) || test && (isTestEntry(name.Name) || !isFuncName(pass, name)) {
				continue
			}
			pass.Reportf(name.Pos(), "nothing outside the package uses %s; unexport it", name.Name)
		}
	}
}

func isFuncName(pass *analysis.Pass, ident *ast.Ident) bool {
	_, ok := pass.TypesInfo.Defs[ident].(*types.Func)
	return ok
}

// localDeclarations maps each variable declared in the body to the
// statement declaring it. Variables declared together, such as the context
// and cancel function of ctx, cancel := context.WithCancel(parent), belong
// together.
func localDeclarations(pass *analysis.Pass, body ast.Node) map[types.Object]ast.Node {
	declarations := map[types.Object]ast.Node{}
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			for _, target := range node.Lhs {
				declarations[pass.TypesInfo.Defs[identOf(target)]] = node
			}
		case *ast.ValueSpec:
			for _, name := range node.Names {
				declarations[pass.TypesInfo.Defs[name]] = node
			}
		}
		return true
	})
	delete(declarations, nil)
	return declarations
}

func identOf(expr ast.Expr) *ast.Ident {
	ident, _ := expr.(*ast.Ident)
	return ident
}

// cleanupDeclarations returns the declarations of the local variables that
// the arguments of the body's calls to the testing package's Cleanup use.
func cleanupDeclarations(pass *analysis.Pass, body *ast.BlockStmt, declarations map[types.Object]ast.Node) map[ast.Node]bool {
	found := map[ast.Node]bool{}
	inspectShallow(body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok && isTestingCleanup(calleeFunc(pass, call)) {
			for _, arg := range call.Args {
				maps.Copy(found, mentionedDeclarations(pass, arg, declarations))
			}
		}
		return true
	})
	return found
}

// isTestingCleanup reports whether fn is the Cleanup method of the testing
// package's T, B, F or TB.
func isTestingCleanup(fn *types.Func) bool {
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == testingPath && fn.Name() == "Cleanup"
}

// mentionedDeclarations returns the declarations of the local variables the
// node uses, function literals included.
func mentionedDeclarations(pass *analysis.Pass, node ast.Node, declarations map[types.Object]ast.Node) map[ast.Node]bool {
	found := map[ast.Node]bool{}
	ast.Inspect(node, func(inner ast.Node) bool {
		if ident, ok := inner.(*ast.Ident); ok {
			if declaration, local := declarations[pass.TypesInfo.Uses[ident]]; local {
				found[declaration] = true
			}
		}
		return true
	})
	return found
}

// sharesDeclaration reports whether the goroutine uses a variable declared
// with one that a test cleanup uses, such as a done channel the cleanup
// waits on or the cancel function of the goroutine's context: the cleanup
// then bounds the goroutine's lifetime by the test's.
func sharesDeclaration(goroutine, cleanups map[ast.Node]bool) bool {
	for declaration := range goroutine {
		if cleanups[declaration] {
			return true
		}
	}
	return false
}

func isConstructor(fn *ast.FuncDecl) bool {
	name := fn.Name.Name
	if fn.Recv == nil && name == initName {
		return true
	}
	return isConstructorName(name) && fn.Type.Results != nil
}

// within reports whether the position lies inside the node.
func within(pos token.Pos, node ast.Node) bool {
	return node.Pos() <= pos && pos < node.End()
}
