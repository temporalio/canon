package design

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/setting"
	"github.com/temporalio/canon/internal/syntax"
	"github.com/temporalio/canon/internal/testsyntax"
)

const coreImportsID = "core-imports"

type coreImportsSettings struct {
	// CoreDirs lists the path segment sequences that mark the core.
	CoreDirs []string `json:"core-dirs"`
	// AllowedImports lists module-relative paths the core may import, including their subpackages.
	AllowedImports []string `json:"core-allowed-imports"`
}

// coreModuleFact records a package's module. A nested module can share its
// parent's import path prefix, so the prefix alone cannot tell them apart.
type coreModuleFact struct {
	Path string
}

func (*coreModuleFact) AFact() {}

func coreImportsRule() syntax.Definition {
	info := rule.Info{
		ID:      coreImportsID,
		Family:  "core",
		Source:  "Functional core, imperative shell",
		Class:   rule.Design,
		Summary: "core packages keep same-module imports inside the core and take side effects through injected ports",
	}
	return syntax.Definition{Info: info, Build: func() *analysis.Analyzer {
		analyzer := syntax.NewAnalyzer(info,
			"Checks production code in packages matching core-dirs (default internal/domain). "+
				"Allows exceptions by module-relative path prefix in core-allowed-imports. "+
				"Also checks calls that use the system clock, process environment, or global random generator.", nil)
		analyzer.FactTypes = []analysis.Fact{new(coreModuleFact)}
		settings := setting.PlainFlags(analyzer, coreImportsSettings{CoreDirs: []string{"internal/domain"}}, nil)
		analyzer.Run = setting.Run(settings, checkCoreImports)
		return analyzer
	}}
}

func (s coreImportsSettings) isCore(relative string) bool {
	path := "/" + relative + "/"
	return slices.ContainsFunc(s.CoreDirs, func(dir string) bool {
		dir = strings.Trim(dir, "/")
		return dir != "" && strings.Contains(path, "/"+dir+"/")
	})
}

func checkCoreImports(pass *analysis.Pass, settings coreImportsSettings) {
	module := syntax.ModulePath(pass)
	if module == "" {
		return
	}
	pass.ExportPackageFact(&coreModuleFact{Path: module})
	pkg := pass.Pkg.Path()
	if !settings.isCore(rule.ImportPath(pkg).Within(module)) {
		return
	}

	for _, file := range pass.Files {
		if syntax.IsTest(pass.Fset, file) {
			continue
		}
		for _, spec := range file.Imports {
			name := pass.TypesInfo.PkgNameOf(spec)
			var fact coreModuleFact
			if name == nil || !pass.ImportPackageFact(name.Imported(), &fact) || fact.Path != module {
				continue
			}
			imported := name.Imported().Path()
			relative := rule.ImportPath(imported).Within(module)
			allowed := slices.ContainsFunc(settings.AllowedImports, func(prefix string) bool {
				return underDir(relative, strings.TrimSuffix(prefix, "/"))
			})
			if !allowed && !settings.isCore(relative) {
				pass.Reportf(spec.Pos(), "core package %s imports %s, which is outside the core; move the logic into the core or pass it in through an interface (core_imports)", pkg, imported)
			}
		}
		testsyntax.ForEachCall(file, func(call *ast.CallExpr) {
			fn := syntax.CalledFunc(pass.TypesInfo, call)
			if isCoreAmbientCall(fn) {
				pass.Reportf(call.Pos(), "core package %s calls %s.%s; pass the dependency in through an interface (core_imports)",
					pkg, fn.Pkg().Path(), fn.Name())
			}
		})
	}
}

func isCoreAmbientCall(fn *types.Func) bool {
	if fn == nil || fn.Pkg() == nil || testsyntax.IsMethod(fn) {
		return false
	}
	switch fn.Pkg().Path() {
	case "time":
		switch fn.Name() {
		case "After", "AfterFunc", "NewTicker", "NewTimer", "Now", "Since", "Sleep", "Tick", "Until":
			return true
		}
	case "os":
		switch fn.Name() {
		case "Clearenv", "Environ", "ExpandEnv", "Getenv", "LookupEnv", "Setenv", "Unsetenv":
			return true
		}
	case "math/rand":
		return fn.Name() != "New" && fn.Name() != "NewSource"
	case "math/rand/v2":
		return fn.Name() != "New" && fn.Name() != "NewChaCha8" && fn.Name() != "NewPCG"
	}
	return false
}
