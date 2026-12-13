package design

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/temporalio/lintx/internal/rule"
)

var directoryCyclesInfo = rule.Info{
	ID: "import-directory-cycles", Family: "import", Source: "Go package layout", Summary: "check for cyclic imports between sibling directory trees",
	Class: rule.Design,
}

// Finding is a dependency in a directory cycle and one package import that causes it.
// All paths are relative to the module root and use forward slashes.
type Finding struct {
	From, To           string
	Importer, Imported string
}

// Check finds cycles among sibling directories in the Go module containing dir.
// It uses the active build configuration and omits test imports.
func Check(dir string) ([]Finding, error) {
	return layeringCheck(dir, nil)
}

func layeringCheck(dir string, env []string) ([]Finding, error) {
	output, err := goOutput(dir, env, "env", "GOMOD")
	if err != nil {
		return nil, fmt.Errorf("locating Go module from %s: %w", dir, err)
	}
	goMod := strings.TrimSpace(string(output))
	if goMod == "" || goMod == os.DevNull {
		return nil, fmt.Errorf("no Go module found from %s", dir)
	}

	packages, err := loadModulePackages(dir, filepath.Dir(goMod), env)
	if err != nil {
		return nil, fmt.Errorf("loading packages for %s: %w", goMod, err)
	}

	return cycleFindings(packages), nil
}

func cycleFindings(packages map[string]modulePackage) []Finding {
	edges := make(directoryGraph)
	for _, pkg := range packages {
		for _, imported := range pkg.imports {
			if resolved, ok := pkg.importMap[imported]; ok {
				imported = resolved
			}
			if dependency, ok := packages[imported]; ok {
				edges.addImport(pkg.directory, dependency.directory)
			}
		}
	}
	return edges.siblingCycles()
}

type modulePackage struct {
	directory string
	imports   []string
	importMap map[string]string
}

func loadModulePackages(dir, root string, env []string, flags ...string) (map[string]modulePackage, error) {
	// The absolute pattern selects the whole module without changing how Go resolves relative build flags.
	args := append([]string{"list", "-deps", "-json=ImportPath,Imports,ImportMap,Module"}, flags...)
	output, err := goOutput(dir, env, append(args, filepath.Join(root, "..."))...)
	if err != nil {
		return nil, err
	}
	result := make(map[string]modulePackage)
	decoder := json.NewDecoder(bytes.NewReader(output))
	for {
		var pkg struct {
			ImportPath string
			Imports    []string
			ImportMap  map[string]string
			Module     *struct{ Path, Dir string }
		}
		if err := decoder.Decode(&pkg); err != nil {
			if errors.Is(err, io.EOF) {
				return result, nil
			}
			return nil, fmt.Errorf("decoding go list output: %w", err)
		}
		if pkg.Module == nil || filepath.Clean(pkg.Module.Dir) != root {
			continue
		}
		if relative, ok := strings.CutPrefix(pkg.ImportPath, pkg.Module.Path+"/"); ok {
			result[pkg.ImportPath] = modulePackage{directory: relative, imports: pkg.Imports, importMap: pkg.ImportMap}
		}
	}
}

func goOutput(dir string, env []string, args ...string) ([]byte, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = env
	output, err := cmd.Output()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		if diagnostic := strings.TrimSpace(string(exit.Stderr)); diagnostic != "" {
			return nil, fmt.Errorf("%w: %s", err, diagnostic)
		}
	}
	return output, err
}

type directoryGraph map[string]map[string]Finding

func (g directoryGraph) addImport(importer, imported string) {
	from, to, ok := siblingsOf(importer, imported)
	if !ok {
		return
	}
	if g[from] == nil {
		g[from] = make(map[string]Finding)
	}
	previous, exists := g[from][to]
	if !exists || cmp.Or(cmp.Compare(importer, previous.Importer), cmp.Compare(imported, previous.Imported)) < 0 {
		g[from][to] = Finding{From: from, To: to, Importer: importer, Imported: imported}
	}
}

// siblingsOf returns the full paths of the two children below the nearest common parent.
// A package and its own descendant do not cross a sibling boundary.
func siblingsOf(from, to string) (string, string, bool) {
	fromParts, toParts := strings.Split(from, "/"), strings.Split(to, "/")
	shared := 0
	for shared < len(fromParts) && shared < len(toParts) && fromParts[shared] == toParts[shared] {
		shared++
	}
	if shared == len(fromParts) || shared == len(toParts) {
		return "", "", false
	}
	return strings.Join(fromParts[:shared+1], "/"), strings.Join(toParts[:shared+1], "/"), true
}

// siblingCycles reports one finding per sibling dependency that can reach its source again.
func (g directoryGraph) siblingCycles() []Finding {
	components := g.components()
	var findings []Finding
	for from, edges := range g {
		for to, finding := range edges {
			if components[from] == components[to] {
				findings = append(findings, finding)
			}
		}
	}
	slices.SortFunc(findings, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To))
	})
	return findings
}

// components assigns a strongly connected component to each directory using Tarjan's algorithm.
func (g directoryGraph) components() map[string]int {
	index := make(map[string]int)
	component := make(map[string]int)
	var stack []string
	var nextIndex, nextComponent int
	var visit func(string) int
	visit = func(node string) int {
		nextIndex++
		index[node] = nextIndex
		low := index[node]
		stack = append(stack, node)
		for next := range g[node] {
			if index[next] == 0 {
				low = min(low, visit(next))
			} else if component[next] == 0 {
				low = min(low, index[next])
			}
		}
		if low == index[node] {
			nextComponent++
			for {
				member := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				component[member] = nextComponent
				if member == node {
					break
				}
			}
		}
		return low
	}
	for node := range g {
		if index[node] == 0 {
			visit(node)
		}
	}
	return component
}
