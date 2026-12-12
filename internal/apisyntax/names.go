package apisyntax

import (
	"go/types"
)

// interfaceMethods indexes the package-level, non-generic interfaces a
// package can name, its own and its imports' exported ones, by the names of
// their methods.
func InterfaceMethods(pkg *types.Package) map[string][]*types.Interface {
	index := map[string][]*types.Interface{}
	add := func(scope *types.Scope, exportedOnly bool) {
		for _, name := range scope.Names() {
			typeName, ok := scope.Lookup(name).(*types.TypeName)
			if !ok || exportedOnly && !typeName.Exported() {
				continue
			}
			named, ok := typeName.Type().(*types.Named)
			if !ok || named.TypeParams().Len() > 0 {
				continue
			}
			iface, ok := named.Underlying().(*types.Interface)
			if !ok {
				continue
			}
			for method := range iface.Methods() {
				index[method.Name()] = append(index[method.Name()], iface)
			}
		}
	}
	add(pkg.Scope(), false)
	for _, imported := range pkg.Imports() {
		add(imported.Scope(), true)
	}
	return index
}
