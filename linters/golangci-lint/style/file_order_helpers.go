package style

import (
	"go/ast"
	"go/types"
	"iter"
)

func referencedFunctions(info *types.Info, decl ast.Decl) iter.Seq[*types.Func] {
	return func(yield func(*types.Func) bool) {
		for node := range ast.Preorder(decl) {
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

// fileOrderReferences records the source of each reference in a function.
// A nil file behind a present key means more than one file uses the function.
func fileOrderReferences(info *types.Info, files []*ast.File) map[*types.Func]*ast.File {
	references := make(map[*types.Func]*ast.File)
	for _, file := range files {
		for _, node := range file.Decls {
			fn, ok := node.(*ast.FuncDecl)
			if !ok {
				continue
			}
			self := info.Defs[fn.Name]
			for ref := range referencedFunctions(info, fn) {
				if ref == self {
					continue
				}
				previous, seen := references[ref]
				switch {
				case !seen:
					references[ref] = file
				case previous != file:
					references[ref] = nil
				default:
				}
			}
		}
	}
	return references
}

func linkOrderedHelpers(info *types.Info, file *ast.File, decls []*orderedDecl, files map[*types.Func]*ast.File) {
	candidates := make(map[*types.Func]*orderedDecl)
	for _, decl := range decls {
		fn, ok := decl.node.(*ast.FuncDecl)
		if !ok || fn.Name.IsExported() || (decl.kind != orderShared && decl.kind != orderMethod) {
			continue
		}
		object := info.Defs[fn.Name].(*types.Func)
		if files[object] == file {
			candidates[object] = decl
		}
	}
	graph, callers := orderedHelperGraph(info, decls, candidates)
	for _, caller := range decls {
		for _, helper := range graph[caller] {
			if callers[helper] != caller {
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
		if !ok {
			continue
		}
		seen := make(map[*orderedDecl]bool)
		for ref := range referencedFunctions(info, fn) {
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
