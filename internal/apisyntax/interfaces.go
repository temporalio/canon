package apisyntax

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// declaredType is a non-generic, non-alias type declared at package level in
// a non-generated file.
type declaredType struct {
	Object *types.TypeName
	Pos    token.Pos
	test   bool
}

func (d declaredType) Iface() *types.Interface {
	iface, ok := d.Object.Type().Underlying().(*types.Interface)
	if !ok || iface.NumMethods() == 0 || !iface.IsMethodSet() {
		return nil
	}
	return iface
}

func (d declaredType) implements(iface *types.Interface) bool {
	declared := d.Object.Type()
	return types.Implements(declared, iface) || types.Implements(types.NewPointer(declared), iface)
}

// packageTypes splits the package's declared types into interfaces with
// methods and concrete types. Only a type declared with an interface type
// literal is an interface the package defines: a type defined from another
// interface, as in type FairTaskManager TaskManager, gives an existing
// interface a second name, such as a distinct key for dependency
// injection, and designs no interface of its own.
func packageTypes(pass *analysis.Pass) ([]declaredType, []declaredType) {
	var interfaces, concrete []declaredType
	for _, file := range syntax.Handwritten(pass.Files) {
		test := syntax.IsTest(pass.Fset, file)
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				spec, _ := spec.(*ast.TypeSpec)
				if spec.Assign.IsValid() || spec.TypeParams != nil {
					continue
				}
				object, _ := pass.TypesInfo.Defs[spec.Name].(*types.TypeName)
				declared := declaredType{Object: object, Pos: spec.Name.Pos(), test: test}
				switch {
				case types.IsInterface(object.Type()):
					if _, literal := spec.Type.(*ast.InterfaceType); literal && declared.Iface() != nil {
						interfaces = append(interfaces, declared)
					}
				default:
					concrete = append(concrete, declared)
				}
			}
		}
	}
	return interfaces, concrete
}

// interfaceFacts is what the interface rules need to know about one
// interface.
type interfaceFacts struct {
	declaredType
	Uses            int
	Implementations []declaredType
	TestDoubles     bool
}

func InterfaceReport(pass *analysis.Pass) []interfaceFacts {
	uses := map[types.Object]int{}
	for _, object := range pass.TypesInfo.Uses {
		uses[object]++
	}
	interfaces, concrete := packageTypes(pass)
	facts := make([]interfaceFacts, 0, len(interfaces))
	for _, declared := range interfaces {
		if declared.test {
			continue
		}
		fact := interfaceFacts{declaredType: declared, Uses: uses[declared.Object]}
		for _, candidate := range concrete {
			if !candidate.implements(declared.Iface()) {
				continue
			}
			if candidate.test {
				fact.TestDoubles = true
			} else {
				fact.Implementations = append(fact.Implementations, candidate)
			}
		}
		facts = append(facts, fact)
	}
	return facts
}
