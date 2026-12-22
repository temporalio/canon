package design

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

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
				"Also checks calls that use the system clock, host time zone, process environment, global random generators, filesystem, or standard I/O. "+
				"Reading time.Local or crypto/rand.Reader also counts as an ambient effect.", nil)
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

	for _, file := range syntax.Production(pass.Fset, pass.Files) {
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
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.CallExpr:
				if name := coreAmbientCallName(typeutil.Callee(pass.TypesInfo, node)); name != "" {
					pass.Reportf(node.Pos(), "core package %s calls %s; pass the value in or inject the dependency (core_imports)", pkg, name)
				}
			case *ast.Ident:
				if name := coreAmbientVarName(pass.TypesInfo.Uses[node]); name != "" {
					pass.Reportf(node.Pos(), "core package %s reads %s; pass the value in or inject the dependency (core_imports)", pkg, name)
				}
			}
			return true
		})
	}
}

func coreAmbientCallName(obj types.Object) string {
	switch obj := obj.(type) {
	case *types.Builtin:
		if obj.Name() == "print" || obj.Name() == "println" {
			return obj.Name()
		}
	case *types.Func:
		if isCoreAmbientCall(obj) {
			return obj.Pkg().Path() + "." + obj.Name()
		}
	}
	return ""
}

func coreAmbientVarName(obj types.Object) string {
	v, ok := obj.(*types.Var)
	if !ok || v.Pkg() == nil || v.Parent() != v.Pkg().Scope() {
		return ""
	}
	name := v.Pkg().Path() + "." + v.Name()
	switch name {
	case "crypto/rand.Reader", "time.Local":
		return name
	}
	return ""
}

func isCoreAmbientCall(fn *types.Func) bool {
	if fn.Pkg() == nil || testsyntax.IsMethod(fn) {
		return false
	}
	switch fn.Pkg().Path() {
	case "time":
		switch fn.Name() {
		case "After", "AfterFunc", "LoadLocation", "NewTicker", "NewTimer", "Now", "Since", "Sleep", "Tick", "Until":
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
	case "crypto/rand":
		switch fn.Name() {
		case "Int", "Prime", "Read", "Text":
			return true
		}
	case "path/filepath":
		switch fn.Name() {
		case "Abs", "EvalSymlinks", "Glob", "Walk", "WalkDir":
			return true
		}
	case "fmt":
		switch fn.Name() {
		case "Print", "Printf", "Println", "Scan", "Scanf", "Scanln":
			return true
		}
	}
	return false
}
