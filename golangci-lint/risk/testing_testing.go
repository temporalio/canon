package risk

import (
	"go/ast"
	"go/version"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

const osPath = "os"

const ioutilPath = "io/ioutil"

// Names the test rules share.
// tempDir names the temporary-directory functions of os and ioutil.
const tempDir = "TempDir"

// useTempDir is the advice for a test that makes its own temporary
// files.
const useTempDir = "use t.TempDir()"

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
		testingNetPath:  {"Listen", "ListenPacket"},
		testingHttpPath: {"ListenAndServe", "ListenAndServeTLS"},
	}
}

// serverAddr returns the function picking the Addr field out of an
// http.Server composite literal.
func serverAddr(pass *analysis.Pass) func(*ast.CompositeLit) []ast.Expr {
	return func(literal *ast.CompositeLit) []ast.Expr {
		if !syntax.HasNamedElementType(pass.TypesInfo.TypeOf(literal), testingHttpPath, "Server") {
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
		testingNetPath:  {"Dial", "DialTimeout", "Listen", "ListenPacket"},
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
