package design

import (
	"fmt"
	"go/build"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/runcache"
	"github.com/temporalio/lintx/internal/syntax"
)

func newDirCycles() *analysis.Analyzer {
	cache := runcache.New(func() *dirCycleRun { return new(dirCycleRun) })
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(directoryCyclesInfo.ID),
		Doc:  syntax.AnalyzerDoc(directoryCyclesInfo, "Reports imports that contribute to cycles between sibling directory trees in the main module."),
		Run: func(pass *analysis.Pass) (any, error) {
			if len(pass.Files) == 0 || pass.Module == nil || pass.Module.Dir == "" || !pass.Module.Main {
				return nil, nil
			}
			index, err := cache.Get(pass.Fset).index(pass.Module)
			if err != nil {
				return nil, err
			}
			index.report(pass)
			return nil, nil
		},
	}
}

type dirCycleRun struct {
	modules sync.Map // module directory to func() (*dirCycleIndex, error)
}

func (r *dirCycleRun) index(module *analysis.Module) (*dirCycleIndex, error) {
	root := filepath.Clean(module.Dir)
	load, _ := r.modules.LoadOrStore(root, sync.OnceValues(func() (*dirCycleIndex, error) {
		return loadDirCycleIndex(root, module.Path)
	}))
	return load.(func() (*dirCycleIndex, error))()
}

type dirCycleIndex struct {
	imports map[string]map[string]Finding
}

// moduleListDir keeps relative build flags rooted at the invocation directory
// when it is in the module or in a workspace that contains the module.
func moduleListDir(root string) string {
	wd, err := os.Getwd()
	if err != nil {
		return root
	}
	if relative, err := filepath.Rel(root, wd); err == nil && filepath.IsLocal(relative) {
		return wd
	}
	output, err := goOutput(wd, nil, "env", "GOWORK")
	workspace := strings.TrimSpace(string(output))
	if err == nil && filepath.IsAbs(workspace) {
		if relative, err := filepath.Rel(filepath.Dir(workspace), root); err == nil && filepath.IsLocal(relative) {
			return wd
		}
	}
	return root
}

func loadDirCycleIndex(root, prefix string) (*dirCycleIndex, error) {
	var flags []string
	if tags := build.Default.BuildTags; len(tags) != 0 {
		flags = append(flags, "-tags="+strings.Join(tags, ","))
	}
	packages, err := loadModulePackages(moduleListDir(root), root, nil, flags...)
	if err != nil {
		return nil, fmt.Errorf("loading packages for %s: %w", root, err)
	}

	index := &dirCycleIndex{imports: make(map[string]map[string]Finding)}
	for _, finding := range cycleFindings(packages) {
		importer, imported := prefix+"/"+finding.Importer, prefix+"/"+finding.Imported
		if index.imports[importer] == nil {
			index.imports[importer] = make(map[string]Finding)
		}
		index.imports[importer][imported] = finding
		for path, resolved := range packages[importer].importMap {
			if resolved == imported {
				index.imports[importer][path] = finding
			}
		}
	}
	return index, nil
}

func (i *dirCycleIndex) report(pass *analysis.Pass) {
	imports := i.imports[pass.Pkg.Path()]
	if len(imports) == 0 {
		return
	}
	reported := make(map[Finding]bool)
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
			continue
		}
		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				continue
			}
			finding, ok := imports[path]
			if !ok || reported[finding] {
				continue
			}
			reported[finding] = true
			pass.ReportRangef(spec.Path, "directory cycle: %s depends on %s", finding.From, finding.To)
		}
	}
}
