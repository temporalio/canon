package testing

import (
	"go/ast"
	"go/token"
	"go/types"
	"go/version"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/modernize"

	"github.com/temporalio/lintx/internal/syntax"
)

// The packages tests and their helpers come from.
const testingPackagePath = "testing"

const osPath = "os"

const ioutilPath = "io/ioutil"

// Names the test rules share.
// tempDir names the temporary-directory functions of os and ioutil.
const tempDir = "TempDir"

// useTempDir is the advice for a test that makes its own temporary
// files.
const useTempDir = "use t.TempDir()"

// fileTestFunctions is testFunctions for one file.
func fileTestFunctions(pass *analysis.Pass, file *ast.File, prefix, typeName string) []*ast.FuncDecl {
	var functions []*ast.FuncDecl
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if ok && strings.HasPrefix(function.Name.Name, prefix) && function.Recv == nil && takesTesting(pass, function.Type, typeName) {
			functions = append(functions, function)
		}
	}
	return functions
}

// takesTesting reports whether a function's only parameter is a pointer to
// the testing type typeName.
func takesTesting(pass *analysis.Pass, function *ast.FuncType, typeName string) bool {
	params := function.Params.List
	return len(params) == 1 && len(params[0].Names) <= 1 && syntax.HasNamedElementType(pass.TypesInfo.TypeOf(params[0].Type), testingPackagePath, typeName)
}

// testingParam returns the object of a test function's only parameter, or
// nil when the parameter is unnamed.
func testingParam(pass *analysis.Pass, function *ast.FuncType) types.Object {
	names := function.Params.List[0].Names
	if len(names) == 0 {
		return nil
	}
	return pass.TypesInfo.Defs[names[0]]
}

// calls returns the calls in node, not entering function literals other
// than node itself.
func calls(node ast.Node) []*ast.CallExpr {
	var found []*ast.CallExpr
	syntax.InspectFunction(node, func(child ast.Node) bool {
		if call, ok := child.(*ast.CallExpr); ok {
			found = append(found, call)
		}
		return true
	})
	return found
}

// methodCalls returns the calls in node of the method named method on the
// variable object.
func methodCalls(pass *analysis.Pass, node ast.Node, object types.Object, method string) []*ast.CallExpr {
	var found []*ast.CallExpr
	for _, call := range calls(node) {
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || selector.Sel.Name != method {
			continue
		}
		if ident, ok := selector.X.(*ast.Ident); ok && pass.TypesInfo.Uses[ident] == object {
			found = append(found, call)
		}
	}
	return found
}

func blackBoxTests() *analysis.Analyzer {
	return syntax.NewAnalyzer(syntax.RuleInfo(catalog(), blackBoxTestsID), `Flags the package clause of a _test.go file in the package under test (not
an external _test package) that declares no methods and refers to no
unexported identifier, field or method of the package declared outside its
test files: such a file tests only the exported API and belongs in the
external test package. Not flagged either is a file that other test files
of the package under test tie to it: one that a file which must stay
refers to (moving it would hide its declarations from that file), or one
that refers to an unexported identifier, field or method declared in such
a file (which an external package cannot see), applied until nothing
changes. Files tied only to each other are flagged together, as they can
move together. A package made only of test files has no package under
test, so its files are not flagged.`, func(pass *analysis.Pass) (any, error) {
		if !hasNonTestFiles(pass) {
			return nil, nil
		}
		var internal []*ast.File
		for _, file := range syntax.Tests(pass.Fset, pass.Files) {
			if !strings.HasSuffix(file.Name.Name, testTail) {
				internal = append(internal, file)
			}
		}
		staying := stayingTests(pass, internal)
		for _, file := range internal {
			if !staying[file] {
				pass.Reportf(file.Name.Pos(), "test file uses only the exported API; use package %s_test", file.Name.Name)
			}
		}
		return nil, nil
	})
}

// stayingTests returns the test files, of those in the package under test,
// that must stay in it: those that need its internals, and those tied to
// one that stays, because the staying file refers to something they
// declare or they refer to something unexported it declares.
func stayingTests(pass *analysis.Pass, files []*ast.File) map[*ast.File]bool {
	refers, needs := testReferences(pass, files)
	staying := map[*ast.File]bool{}
	for _, file := range files {
		staying[file] = whiteBox(pass, file)
	}
	for changed := true; changed; {
		changed = false
		for _, file := range files {
			if staying[file] {
				continue
			}
			for _, other := range files {
				if staying[other] && (refers[other][file] || needs[file][other]) {
					staying[file], changed = true, true
					break
				}
			}
		}
	}
	return staying
}

// testReferences returns, for test files a and b, whether a refers to
// something b declares (refers[a][b]), and whether that includes something
// unexported (needs[a][b]).
func testReferences(pass *analysis.Pass, files []*ast.File) (refers, needs map[*ast.File]map[*ast.File]bool) {
	byFile := map[*token.File]*ast.File{}
	for _, file := range files {
		byFile[pass.Fset.File(file.Pos())] = file
	}
	refers, needs = map[*ast.File]map[*ast.File]bool{}, map[*ast.File]map[*ast.File]bool{}
	for _, file := range files {
		refers[file], needs[file] = map[*ast.File]bool{}, map[*ast.File]bool{}
		ast.Inspect(file, func(node ast.Node) bool {
			ident, ok := node.(*ast.Ident)
			if !ok {
				return true
			}
			object := pass.TypesInfo.Uses[ident]
			if object == nil {
				return true
			}
			declaring, ok := byFile[pass.Fset.File(object.Pos())]
			if ok && declaring != file {
				refers[file][declaring] = true
				needs[file][declaring] = needs[file][declaring] || !object.Exported()
			}
			return true
		})
	}
	return refers, needs
}

// hasNonTestFiles reports whether the package has a file that is not a
// _test.go file, generated or not: a package under test.
func hasNonTestFiles(pass *analysis.Pass) bool {
	for _, file := range pass.Files {
		if !strings.HasSuffix(fileName(pass, file), testSuffix) {
			return true
		}
	}
	return false
}

// whiteBox reports whether a test file needs to be in the package under
// test.
func whiteBox(pass *analysis.Pass, file *ast.File) bool {
	for _, declaration := range file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok && function.Recv != nil {
			return true
		}
	}
	internal := false
	ast.Inspect(file, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		object := pass.TypesInfo.Uses[ident]
		internal = internal || object != nil && object.Pkg() == pass.Pkg && !object.Exported() &&
			!strings.HasSuffix(pass.Fset.Position(object.Pos()).Filename, testSuffix)
		return true
	})
	return internal
}

// deepCalls returns every call in node, including those in function
// literals.
func deepCalls(node ast.Node) []*ast.CallExpr {
	var found []*ast.CallExpr
	ast.Inspect(node, func(child ast.Node) bool {
		if call, ok := child.(*ast.CallExpr); ok {
			found = append(found, call)
		}
		return true
	})
	return found
}

// testCalls returns the calls in the package's test files.
func testCalls(pass *analysis.Pass) []*ast.CallExpr {
	var found []*ast.CallExpr
	for _, file := range syntax.Tests(pass.Fset, pass.Files) {
		found = append(found, deepCalls(file)...)
	}
	return found
}

// reportCalls reports each call to one of the named functions of a package.
func reportCalls(pass *analysis.Pass, found []*ast.CallExpr, packagePath, advice string, names ...string) {
	for _, call := range found {
		for _, name := range names {
			if calleeIs(pass, call, packagePath, name) {
				pass.Reportf(call.Pos(), "%s.%s in a test; %s", packagePath, name, advice)
			}
		}
	}
}

func testPorts() *analysis.Analyzer {
	return syntax.NewAnalyzer(syntax.RuleInfo(catalog(), testPortsID), `Flags, in test files, a string constant holding an address with a fixed,
non-zero port on a host a test can listen on (localhost, 127.0.0.1,
0.0.0.0, [::1], [::] or no host), such as "localhost:8080" or ":9090", that
the test binds: the constant reaches, directly or through local variables
and constants, an argument of net.Listen, net.ListenPacket, the Listen and
ListenPacket methods of net.ListenConfig, http.ListenAndServe or
http.ListenAndServeTLS, or the Addr field of an http.Server literal. Listen
on port 0 and read the address back. An address that is only stored,
compared, dialed or passed to other code, such as a callback URL, a client
endpoint or a configuration value, binds nothing and is not flagged, and
neither are addresses on other hosts, such as "cluster-b:7233".`, func(pass *analysis.Pass) (any, error) {
		files := syntax.Tests(pass.Fset, pass.Files)
		addresses := newFlow(pass, files, fixedPort.MatchString)
		for _, address := range addresses.reached(files, listeners(), serverAddr(pass)) {
			pass.Reportf(address.Pos, "hardcoded port in %q; listen on port 0 and read the address back", address.Value)
		}
		return nil, nil
	})
}

// listeners returns the functions and methods that bind the address they
// are given.
func listeners() sinks {
	return sinks{
		netPath:  {"Listen", "ListenPacket"},
		httpPath: {"ListenAndServe", "ListenAndServeTLS"},
	}
}

// serverAddr returns the function picking the Addr field out of an
// http.Server composite literal.
func serverAddr(pass *analysis.Pass) func(*ast.CompositeLit) []ast.Expr {
	return func(literal *ast.CompositeLit) []ast.Expr {
		if !syntax.HasNamedElementType(pass.TypesInfo.TypeOf(literal), httpPath, "Server") {
			return nil
		}
		var values []ast.Expr
		for _, element := range literal.Elts {
			if field, ok := element.(*ast.KeyValueExpr); ok && isIdentNamed(field.Key, "Addr") {
				values = append(values, field.Value)
			}
		}
		return values
	}
}

// isIdentNamed reports whether expr is the identifier name.
func isIdentNamed(expr ast.Expr, name string) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == name
}

// filesystem returns the functions and methods that use the path they are
// given on the file system.
func filesystem() sinks {
	return sinks{
		osPath: {
			"Chdir", "Chmod", "Chown", "Chtimes", "CopyFS", "Create", "CreateTemp", "DirFS", "Lchown", "Link",
			"Lstat", "Mkdir", "MkdirAll", "MkdirTemp", "Open", "OpenFile", "OpenInRoot", "OpenRoot", "ReadDir",
			"ReadFile", "Readlink", "Remove", "RemoveAll", "Rename", "Stat", "Symlink", "Truncate", "WriteFile",
		},
		ioutilPath:      {"ReadDir", "ReadFile", tempDir, "TempFile", "WriteFile"},
		"path/filepath": {"EvalSymlinks", "Glob", "Walk", "WalkDir"},
		netPath:         {"Dial", "DialTimeout", "Listen", "ListenPacket"},
	}
}

// isTempPath reports whether path is /tmp, /var/tmp or a path below them.
func isTempPath(path string) bool {
	for _, root := range []string{"/tmp", "/var/tmp"} {
		if path == root || strings.HasPrefix(path, root+"/") {
			return true
		}
	}
	return false
}

// noFields picks no values out of a composite literal.
func noFields(*ast.CompositeLit) []ast.Expr { return nil }

// go126 is the Go version that added testing.T.ArtifactDir.
const go126 = "go1.26"

func testPaths() *analysis.Analyzer {
	return syntax.NewAnalyzer(syntax.RuleInfo(catalog(), testPathsID), `Flags, in test files, a string constant that is /tmp, /var/tmp or a path
below them and that the test uses on the file system: the constant reaches,
directly, through local variables and constants, or as the start of a
concatenation, fmt.Sprintf format or path join, an argument of an os, ioutil
or filepath function that opens, creates, changes, lists or removes files
(os.WriteFile, os.MkdirAll, os.Remove and the like) or of net.Dial or
net.Listen (Unix sockets). A path that is only stored, compared or passed to
other code, such as a configuration value under validation, touches no file
and is not flagged. Also flags calls in test files to os.TempDir,
os.MkdirTemp, os.CreateTemp, ioutil.TempDir and ioutil.TempFile. Use
t.TempDir(), or, in files compiled at Go 1.26 or later, t.ArtifactDir() for
output kept after the test.`, func(pass *analysis.Pass) (any, error) {
		files := syntax.Tests(pass.Fset, pass.Files)
		paths := newFlow(pass, files, isTempPath)
		for _, file := range files {
			advice := useTempDir
			if version.Compare(pass.TypesInfo.FileVersions[file], go126) >= 0 {
				advice = useTempDir + ", or t.ArtifactDir() for output kept after the test"
			}
			for _, path := range paths.reached([]*ast.File{file}, filesystem(), noFields) {
				pass.Reportf(path.Pos, "hardcoded path %q; %s", path.Value, advice)
			}
		}
		found := testCalls(pass)
		reportCalls(pass, found, osPath, useTempDir, tempDir, "MkdirTemp", "CreateTemp")
		reportCalls(pass, found, ioutilPath, useTempDir, tempDir, "TempFile")
		return nil, nil
	})
}

func benchmarkLoop() *analysis.Analyzer {
	analyzer := wrap(benchmarkLoopID, `In files compiled at Go 1.24 or later, delegates to the bloop analyzer
from golang.org/x/tools, which flags benchmark loops over b.N that b.Loop()
replaces. In older files, flags a benchmark whose top-level loop over b.N
follows other statements with no b.ResetTimer() call before the loop.`, modernize.BLoopAnalyzer)
	analyzer.Run = func(pass *analysis.Pass) (any, error) {
		for _, file := range syntax.Tests(pass.Fset, pass.Files) {
			if atLeastGo124(pass, file) {
				continue
			}
			for _, function := range fileTestFunctions(pass, file, "Benchmark", "B") {
				checkBenchmarkTimer(pass, function)
			}
		}
		return modernize.BLoopAnalyzer.Run(pass)
	}
	return analyzer
}

func checkBenchmarkTimer(pass *analysis.Pass, function *ast.FuncDecl) {
	b := testingParam(pass, function.Type)
	if b == nil {
		return
	}
	reset := false
	for i, statement := range function.Body.List {
		if len(methodCalls(pass, statement, b, "ResetTimer")) > 0 {
			reset = true
		}
		loop, ok := statement.(*ast.ForStmt)
		if ok && i > 0 && !reset && usesN(pass, loop, b) {
			pass.Reportf(loop.Pos(), "benchmark loop follows setup without b.ResetTimer()")
		}
	}
}

// usesN reports whether a loop's condition refers to b.N.
func usesN(pass *analysis.Pass, loop *ast.ForStmt, b types.Object) bool {
	if loop.Cond == nil {
		return false
	}
	found := false
	ast.Inspect(loop.Cond, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if ok && selector.Sel.Name == "N" {
			ident, isIdent := selector.X.(*ast.Ident)
			found = found || isIdent && pass.TypesInfo.Uses[ident] == b
		}
		return true
	})
	return found
}
