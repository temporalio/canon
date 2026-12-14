package style

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

const funcHelperFollowsCallerDoc = `Keep an unexported function or method after its sole caller in the
same handwritten production file. Any reference counts, including method
values and references in function literals and variable initializers.
Several references in one declaration count as one caller. References in
other files and recursive references to the declaration itself are ignored.
Helpers with no caller or several callers in the file can stay where they are.

When a declaration uses several helpers, put them in order of first
reference. Put each helper's own helpers immediately after it, before
the next helper of the original caller. Move declarations with their
attached comments. The rule reports the outermost misplaced helper in
each chain and leaves mutually recursive helpers in place.`

type helperOrderDecl struct {
	node            ast.Decl
	previous        *helperOrderDecl
	references      []*helperOrderDecl
	caller          *helperOrderDecl
	multipleCallers bool
}

func checkFuncHelperFollowsCaller(pass *analysis.Pass) {
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		checkFileHelperOrder(pass, file)
	}
}

func checkFileHelperOrder(pass *analysis.Pass, file *ast.File) {
	decls, helpers := indexHelperOrderDecls(pass.TypesInfo, file)
	if len(helpers) == 0 {
		return
	}
	for _, decl := range decls {
		decl.recordReferences(pass.TypesInfo, helpers)
	}
	exemptRecursiveHelpers(decls)
	for _, decl := range decls {
		if decl.caller == nil {
			reportHelperOrder(pass, decl, true)
		}
	}
}

func indexHelperOrderDecls(info *types.Info, file *ast.File) ([]*helperOrderDecl, map[*types.Func]*helperOrderDecl) {
	decls := make([]*helperOrderDecl, 0, len(file.Decls))
	helpers := make(map[*types.Func]*helperOrderDecl)
	var previous *helperOrderDecl
	for _, node := range file.Decls {
		decl := &helperOrderDecl{node: node, previous: previous}
		decls = append(decls, decl)
		previous = decl
		if fn, ok := node.(*ast.FuncDecl); ok && !fn.Name.IsExported() {
			helpers[info.Defs[fn.Name].(*types.Func)] = decl
		}
	}
	return decls, helpers
}

func (decl *helperOrderDecl) recordReferences(info *types.Info, helpers map[*types.Func]*helperOrderDecl) {
	seen := make(map[*helperOrderDecl]bool)
	for node := range ast.Preorder(decl.node) {
		id, ok := node.(*ast.Ident)
		if !ok {
			continue
		}
		fn, ok := info.Uses[id].(*types.Func)
		if !ok {
			continue
		}
		helper := helpers[fn.Origin()]
		if helper == nil || helper == decl || seen[helper] {
			continue
		}
		seen[helper] = true
		decl.references = append(decl.references, helper)
		helper.addCaller(decl)
	}
}

func (helper *helperOrderDecl) addCaller(caller *helperOrderDecl) {
	switch {
	case helper.multipleCallers:
	case helper.caller == nil:
		helper.caller = caller
	default:
		helper.caller = nil
		helper.multipleCallers = true
	}
}

func exemptRecursiveHelpers(decls []*helperOrderDecl) {
	for _, decl := range decls {
		// A direct pair is mutual even if one member has other callers.
		if decl.caller != nil && slices.Contains(decl.references, decl.caller) {
			decl.caller = nil
		}
	}

	// Following sole callers can also lead to a longer cycle. Clear the
	// links in each cycle so its members can still have helpers of their own.
	visited := make(map[*helperOrderDecl]*helperOrderDecl)
	for _, decl := range decls {
		current := decl
		for current != nil && visited[current] == nil {
			visited[current] = decl
			current = current.caller
		}
		if current != nil && visited[current] == decl {
			for current.caller != nil {
				next := current.caller
				current.caller = nil
				current = next
			}
		}
	}
}

func reportHelperOrder(pass *analysis.Pass, caller *helperOrderDecl, report bool) *helperOrderDecl {
	previous := caller
	for _, helper := range caller.references {
		if helper.caller != caller {
			continue
		}
		misplaced := helper.previous != previous
		if report && misplaced {
			pass.Reportf(helper.node.Pos(), "helper %s is used only by %s; place it directly after %s",
				topLevelDeclName(helper.node), topLevelDeclName(caller.node), topLevelDeclName(previous.node))
		}
		previous = reportHelperOrder(pass, helper, report && !misplaced)
	}
	return previous
}
