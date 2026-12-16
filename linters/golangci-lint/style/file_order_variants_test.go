package style

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"
)

func TestFileOrderBuildVariants(t *testing.T) {
	for _, test := range []struct {
		name, filename, header string
	}{
		{"platform", "other_linux_amd64.go", ""},
		{"tag", "feature.go", "//go:build feature\n\n"},
		{"legacy tag", "feature.go", "// +build feature\n\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			writeOrderTestFile(t, dir, "primary.go", `package example

type Aux int
func (Aux) Use() {}
type Primary int

func helper() {}
func Start() { helper() }

var limit = 1
`)
			writeOrderTestFile(t, dir, test.filename, test.header+"package example\n")
			for _, included := range []bool{false, true} {
				t.Run(fmt.Sprintf("included=%t", included), func(t *testing.T) {
					files := []string{"primary.go"}
					if included {
						files = append(files, test.filename)
					}
					require.Equal(t, []string{
						"type Primary belongs first in the type section",
						"var block belongs at the top of the file, after constants",
					}, orderTestMessages(t, dir, files...))
				})
			}
		})
	}
}

func TestFileOrderVariantPrimaryFallsBackToLocalMembers(t *testing.T) {
	dir := t.TempDir()
	writeOrderTestFile(t, dir, "example.go", `package example

type Remote int

type Local int

func NewLocal() Local { return 0 }

func helper() {}

func init() {}
`)
	writeOrderTestFile(t, dir, "methods_linux.go", "package example\nfunc (Remote) Use() {}\n")
	for _, names := range [][]string{{"example.go"}, {"example.go", "methods_linux.go"}} {
		require.Equal(t, []string{"type declaration Remote belongs after the Local type block"}, orderTestMessages(t, dir, names...))
	}
}

func TestFileOrderUnconstrainedSibling(t *testing.T) {
	dir := t.TempDir()
	writeOrderTestFile(t, dir, "example.go", "package example\nfunc Start() { helper() }\nfunc Pause() {}\nfunc helper() {}\n")
	writeOrderTestFile(t, dir, "ignored.go", "package example\nfunc Outside() { helper() }\n")
	require.Equal(t, []string{"helper helper belongs directly after Start"}, orderTestMessages(t, dir, "example.go"))
}

func TestFileOrderLargePackage(t *testing.T) {
	dir := t.TempDir()
	names := make([]string, 5000)
	for i := range names {
		names[i] = fmt.Sprintf("file%d.go", i)
		content := fmt.Sprintf("package example\nfunc Start%d() { helper%d() }\nfunc helper%d() {}\n", i, i, i)
		writeOrderTestFile(t, dir, names[i], content)
	}
	writeOrderTestFile(t, dir, names[0], "package example\nfunc Start() { helper() }\nfunc Pause() {}\nfunc helper() {}\n")
	writeOrderTestFile(t, dir, "outside_pass.go", "package example\nfunc Outside() { helper() }\n")
	start := time.Now()
	require.Equal(t, []string{"helper helper belongs directly after Start"}, orderTestMessages(t, dir, names...))
	require.Less(t, time.Since(start), 15*time.Second)
}

func TestFileOrderIgnoresHeaderLookalikes(t *testing.T) {
	dir := t.TempDir()
	writeOrderTestFile(t, dir, "example.go", "package example\nfunc Start() { helper() }\nfunc Pause() {}\nfunc helper() {}\n")
	writeOrderTestFile(t, dir, "ignored.go", "/*\n//go:build feature\n*/\npackage example\n")
	writeOrderTestFile(t, dir, "_ignored_linux.go", "package example\n")
	require.Equal(t, []string{"helper helper belongs directly after Start"}, orderTestMessages(t, dir, "example.go"))
}

func TestFileNameCatchAllExactPlatformType(t *testing.T) {
	dir := t.TempDir()
	writeOrderTestFile(t, dir, "util_linux.go", "package example\ntype UtilLinux int\nfunc (UtilLinux) Use() {}\n")
	pass, messages := orderTestPass(t, dir, "util_linux.go")
	checkFileNameCatchAll(pass, catchAllFileSettings{Names: []string{"util"}})
	require.Empty(t, *messages)
}

func orderTestMessages(t *testing.T, dir string, names ...string) []string {
	t.Helper()
	pass, messages := orderTestPass(t, dir, names...)
	checkFileOrder(pass)
	return *messages
}

func orderTestPass(t *testing.T, dir string, names ...string) (*analysis.Pass, *[]string) {
	t.Helper()
	fset := token.NewFileSet()
	files := make([]*ast.File, 0, len(names))
	for _, name := range names {
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ParseComments)
		require.NoError(t, err)
		files = append(files, file)
	}
	info := &types.Info{
		Defs:  make(map[*ast.Ident]types.Object),
		Uses:  make(map[*ast.Ident]types.Object),
		Types: make(map[ast.Expr]types.TypeAndValue),
	}
	var config types.Config
	pkg, err := config.Check("example", fset, files, info)
	require.NoError(t, err)
	var messages []string
	return &analysis.Pass{
		Fset: fset, Files: files, Pkg: pkg, TypesInfo: info,
		Report: func(diagnostic analysis.Diagnostic) { messages = append(messages, diagnostic.Message) },
	}, &messages
}

func writeOrderTestFile(t *testing.T, dir, name, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
}
