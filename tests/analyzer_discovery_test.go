package tests_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const canonModulePath = "github.com/temporalio/canon"

type analyzerExports struct {
	single   bool
	multiple bool
}

type analyzerInfo struct {
	Name  string
	Flags []string
}

type analyzerInventory struct {
	ByPackage map[string][]analyzerInfo
	Versions  map[string]string
}

var discoveredAnalyzers = sync.OnceValues(enumerateAnalyzers)

func enumerateAnalyzers() (inventory analyzerInventory, err error) {
	packages, err := discoverAnalyzerPackages("..")
	if err != nil {
		return inventory, fmt.Errorf("discovering analyzer packages: %w", err)
	}
	packages["fillmore-labs.com/errortype/analyzer"] = analyzerExports{single: true}
	packages["go.temporal.io/sdk/contrib/tools/workflowcheck/analyzer"] = analyzerExports{single: true}
	packages["go.uber.org/nilaway"] = analyzerExports{single: true}

	dir, err := os.MkdirTemp(".", ".analyzer-enumeration-")
	if err != nil {
		return inventory, fmt.Errorf("creating analyzer enumeration directory: %w", err)
	}
	defer func() {
		if cleanupErr := os.RemoveAll(dir); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("removing analyzer enumeration directory: %w", cleanupErr))
		}
	}()

	if err := os.WriteFile(filepath.Join(dir, "main.go"), enumerationProgram(packages), 0o600); err != nil {
		return inventory, fmt.Errorf("writing analyzer enumeration program: %w", err)
	}

	const timeout = 5 * time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "run", "-mod=readonly", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	cmd.WaitDelay = 5 * time.Second
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			err = fmt.Errorf("timed out after %s: %w", timeout, ctx.Err())
		}
		return inventory, fmt.Errorf("enumerating analyzers with go run: %w\nstdout:\n%s\nstderr:\n%s", err, stdout, &stderr)
	}
	if err := json.Unmarshal(stdout, &inventory); err != nil {
		return inventory, fmt.Errorf("decoding analyzer enumeration: %w\nstdout:\n%s\nstderr:\n%s", err, stdout, &stderr)
	}
	return inventory, nil
}

func discoverAnalyzerPackages(root string) (map[string]analyzerExports, error) {
	packages := make(map[string]analyzerExports)
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); file != root &&
				(name == "testdata" || name == "internal" || strings.HasPrefix(name, ".") ||
					file == filepath.Join(root, "tests")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return nil
		}
		parsed, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		dir, err := filepath.Rel(root, filepath.Dir(file))
		if err != nil {
			return err
		}
		pkg := path.Join(canonModulePath, filepath.ToSlash(dir))
		exports := findAnalyzerExports(parsed, packages[pkg])
		if exports.single || exports.multiple {
			packages[pkg] = exports
		}
		return nil
	})
	return packages, err
}

func findAnalyzerExports(file *ast.File, exports analyzerExports) analyzerExports {
	for _, decl := range file.Decls {
		decl, ok := decl.(*ast.GenDecl)
		if !ok || decl.Tok != token.VAR {
			continue
		}
		for _, spec := range decl.Specs {
			for _, name := range spec.(*ast.ValueSpec).Names {
				switch name.Name {
				case "Analyzer":
					exports.single = true
				case "Analyzers":
					exports.multiple = true
				}
			}
		}
	}
	return exports
}

func enumerationProgram(packages map[string]analyzerExports) []byte {
	paths := slices.Sorted(maps.Keys(packages))
	var src strings.Builder
	src.WriteString(`package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
	"runtime/debug"

	"golang.org/x/tools/go/analysis"
`)
	for i, pkg := range paths {
		fmt.Fprintf(&src, "\tpkg%d %q\n", i, pkg)
	}
	src.WriteString(`)

type analyzerInfo struct {
	Name  string
	Flags []string
}

func main() {
	inventory := struct {
		ByPackage map[string][]analyzerInfo
		Versions  map[string]string
	}{
		ByPackage: make(map[string][]analyzerInfo),
		Versions:  make(map[string]string),
	}
	add := func(pkg string, analyzers ...*analysis.Analyzer) {
		entries := inventory.ByPackage[pkg]
		for _, analyzer := range analyzers {
			if analyzer == nil {
				log.Fatalf("%s exports a nil analyzer", pkg)
			}
			info := analyzerInfo{Name: analyzer.Name, Flags: []string{}}
			analyzer.Flags.VisitAll(func(f *flag.Flag) {
				info.Flags = append(info.Flags, f.Name)
			})
			entries = append(entries, info)
		}
		inventory.ByPackage[pkg] = entries
	}
`)
	for i, pkg := range paths {
		if exports := packages[pkg]; exports.multiple {
			fmt.Fprintf(&src, "\tadd(%q, pkg%d.Analyzers...)\n", pkg, i)
		}
		if exports := packages[pkg]; exports.single {
			fmt.Fprintf(&src, "\tadd(%q, pkg%d.Analyzer)\n", pkg, i)
		}
	}
	src.WriteString(`
	if build, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range build.Deps {
			inventory.Versions[dep.Path] = dep.Version
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(inventory); err != nil {
		log.Fatal(err)
	}
}
`)
	return []byte(src.String())
}
