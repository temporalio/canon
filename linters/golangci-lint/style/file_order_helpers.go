package style

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"iter"
	"os"
	"path/filepath"
)

func referencedFunctions(info *types.Info, root ast.Node) iter.Seq[*types.Func] {
	return func(yield func(*types.Func) bool) {
		for node := range ast.Preorder(root) {
			id, ok := node.(*ast.Ident)
			if !ok {
				continue
			}
			if fn, ok := info.Uses[id].(*types.Func); ok && !yield(fn.Origin()) {
				return
			}
		}
	}
}

// siblingReferences indexes function and method names used in each source file.
// Read the directory so files excluded by the current build count too.
type siblingReferences map[string]map[functionName]bool

type functionName struct {
	name   string
	method bool
}

func readSiblingReferences(dir, pkg string) siblingReferences {
	refs := make(siblingReferences)
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if !visibleGoFile(entry.Name()) || entry.IsDir() {
			continue
		}
		name := filepath.Join(dir, entry.Name())
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err == nil && file.Name.Name == pkg {
			refs[entry.Name()] = syntacticFunctionReferences(file)
		}
	}
	return refs
}

func (refs siblingReferences) usedElsewhere(file string, object *types.Func) bool {
	name := functionName{object.Name(), object.Signature().Recv() != nil}
	for sibling, names := range refs {
		if sibling != file && names[name] {
			return true
		}
	}
	return false
}

func syntacticFunctionReferences(file *ast.File) map[functionName]bool {
	// The parser resolves local bindings. A bare name from a sibling file
	// remains unresolved. A selector's receiver type is unavailable here.
	unresolved := make(map[*ast.Ident]bool, len(file.Unresolved))
	for _, id := range file.Unresolved {
		unresolved[id] = true
	}
	refs := make(map[functionName]bool)
	for _, root := range functionReferenceRoots(file) {
		for node := range ast.Preorder(root) {
			switch node := node.(type) {
			case *ast.Ident:
				if unresolved[node] {
					refs[functionName{name: node.Name}] = true
				}
			case *ast.SelectorExpr:
				refs[functionName{name: node.Sel.Name, method: true}] = true
			default:
			}
		}
	}
	return refs
}

func functionReferenceRoots(file *ast.File) []ast.Node {
	var roots []ast.Node
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			if decl.Body != nil {
				roots = append(roots, decl.Body)
			}
		case *ast.GenDecl:
			if decl.Tok != token.VAR && decl.Tok != token.CONST {
				continue
			}
			for _, spec := range decl.Specs {
				for _, expr := range spec.(*ast.ValueSpec).Values {
					roots = append(roots, expr)
				}
			}
		default:
		}
	}
	return roots
}

func initializedFunctionReferences(info *types.Info, file *ast.File) map[*types.Func]bool {
	refs := make(map[*types.Func]bool)
	for _, root := range functionReferenceRoots(file) {
		if _, ok := root.(ast.Expr); ok {
			for ref := range referencedFunctions(info, root) {
				refs[ref] = true
			}
		}
	}
	return refs
}

func linkOrderedHelpers(info *types.Info, file *ast.File, decls []*orderedDecl, filename string, references siblingReferences) {
	candidates := make(map[*types.Func]*orderedDecl)
	shared := make(map[*orderedDecl]bool)
	initializers := initializedFunctionReferences(info, file)
	for _, decl := range decls {
		fn, ok := decl.node.(*ast.FuncDecl)
		if !ok || fn.Name.IsExported() || (decl.kind != orderShared && decl.kind != orderMethod) {
			continue
		}
		object := info.Defs[fn.Name].(*types.Func)
		candidates[object] = decl
		shared[decl] = initializers[object] || references.usedElsewhere(filename, object)
	}
	graph, callers := orderedHelperGraph(info, decls, candidates)
	for _, caller := range decls {
		for _, helper := range graph[caller] {
			if shared[helper] || callers[helper] != caller {
				continue
			}
			if reachesOrderedCaller(graph, helper, caller, make(map[*orderedDecl]bool)) {
				continue
			}
			helper.caller = caller
		}
	}
	for _, caller := range decls {
		for _, helper := range graph[caller] {
			if helper.caller == caller && orderedHelperBlock(helper, caller) {
				caller.helpers = append(caller.helpers, helper)
			}
		}
	}
}

func orderedHelperBlock(helper, caller *orderedDecl) bool {
	if helper.kind != orderMethod {
		return true
	}
	for caller.block == nil && caller.caller != nil {
		caller = caller.caller
	}
	if helper.block != caller.block {
		helper.caller = nil
		return false
	}
	return true
}

func orderedHelperGraph(info *types.Info, decls []*orderedDecl, candidates map[*types.Func]*orderedDecl) (
	map[*orderedDecl][]*orderedDecl, map[*orderedDecl]*orderedDecl,
) {
	graph := make(map[*orderedDecl][]*orderedDecl)
	callers := make(map[*orderedDecl]*orderedDecl)
	for _, caller := range decls {
		fn, ok := caller.node.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		seen := make(map[*orderedDecl]bool)
		for ref := range referencedFunctions(info, fn.Body) {
			helper := candidates[ref]
			if helper == nil || caller == helper || seen[helper] {
				continue
			}
			seen[helper] = true
			graph[caller] = append(graph[caller], helper)
			if _, seen := callers[helper]; seen {
				callers[helper] = nil
			} else {
				callers[helper] = caller
			}
		}
	}
	return graph, callers
}

func reachesOrderedCaller(graph map[*orderedDecl][]*orderedDecl, from, target *orderedDecl, seen map[*orderedDecl]bool) bool {
	if from == target {
		return true
	}
	if seen[from] {
		return false
	}
	seen[from] = true
	for _, helper := range graph[from] {
		if reachesOrderedCaller(graph, helper, target, seen) {
			return true
		}
	}
	return false
}
