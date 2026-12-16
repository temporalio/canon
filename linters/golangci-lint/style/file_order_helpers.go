package style

import (
	"go/ast"
	"go/token"
	"go/types"
	"iter"

	"golang.org/x/tools/go/analysis"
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

// outsideFunctionReferences records references by type-checked identity.
func outsideFunctionReferences(pass *analysis.Pass) map[*types.Func]token.Pos {
	refs := make(map[*types.Func]token.Pos)
	for _, file := range pass.Files {
		for _, root := range functionReferenceRoots(file) {
			for ref := range referencedFunctions(pass.TypesInfo, root) {
				if pos, exists := refs[ref]; !exists {
					refs[ref] = file.Package
				} else if pos != file.Package {
					refs[ref] = token.NoPos
				}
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

func linkOrderedHelpers(info *types.Info, file *ast.File, decls []*orderedDecl, references map[*types.Func]token.Pos) {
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
		refFile, referenced := references[object]
		shared[decl] = initializers[object] || (referenced && refFile != file.Package)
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
