package style

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

func classifyOrderedValue(info *types.Info, node *ast.GenDecl, blocks map[*types.TypeName]*orderedType) *orderedDecl {
	decl := &orderedDecl{node: node, kind: orderConst}
	if node.Tok == token.VAR {
		decl.kind = orderVar
		if embedsFile(node) {
			return decl
		}
	}
	name := commonValueType(info, node, true)
	if block := blocks[name]; block != nil {
		decl.block = block
		decl.kind = orderMemberConst
		if node.Tok == token.VAR {
			decl.kind = orderMemberVar
		}
	}
	return decl
}

func embedsFile(node *ast.GenDecl) bool {
	if hasEmbedDirective(node.Doc) {
		return true
	}
	for _, spec := range node.Specs {
		if hasEmbedDirective(spec.(*ast.ValueSpec).Doc) {
			return true
		}
	}
	return false
}

func hasEmbedDirective(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, comment := range doc.List {
		if strings.HasPrefix(comment.Text, "//go:embed ") || strings.HasPrefix(comment.Text, "//go:embed\t") {
			return true
		}
	}
	return false
}

func commonValueType(info *types.Info, decl *ast.GenDecl, includeAssertions bool) *types.TypeName {
	var common *types.TypeName
	for _, item := range decl.Specs {
		spec := item.(*ast.ValueSpec)
		if includeAssertions && decl.Tok == token.VAR {
			if name := assertionReceiver(info, spec); name != nil {
				if common != nil && common != name {
					return nil
				}
				common = name
				continue
			}
		}
		for _, id := range spec.Names {
			named, _ := types.Unalias(info.Defs[id].Type()).(*types.Named)
			name := namedTypeObject(named)
			if name == nil || (common != nil && common != name) {
				return nil
			}
			common = name
		}
	}
	return common
}

func assertionReceiver(info *types.Info, spec *ast.ValueSpec) *types.TypeName {
	if len(spec.Names) != 1 || spec.Names[0].Name != "_" || len(spec.Values) != 1 || spec.Type == nil {
		return nil
	}
	if _, ok := info.TypeOf(spec.Type).Underlying().(*types.Interface); !ok {
		return nil
	}
	return namedTypeObject(syntax.NamedOf(info.TypeOf(spec.Values[0])))
}

func classifyOrderedFunc(pass *analysis.Pass, fn *ast.FuncDecl, blocks map[*types.TypeName]*orderedType, test bool) *orderedDecl {
	decl := &orderedDecl{node: fn, kind: orderShared}
	name := fn.Name.Name
	switch {
	case fn.Recv != nil:
		decl.kind = orderMethod
		decl.block = blocks[namedTypeObject(syntax.NamedOf(syntax.ReceiverType(pass, fn)))]
	case name == "init", test && name == "TestMain", name == "main" && pass.Pkg.Name() == mainPackageName:
		decl.kind = orderEntry
	case test && isNamedTest(name):
		decl.block = orderedTestBlock(pass.TypesInfo, fn, blocks)
		decl.kind = orderExported
		if decl.block != nil {
			decl.kind = orderTest
		}
	default:
		decl.block = orderedConstructor(pass.TypesInfo, fn, blocks)
		switch {
		case decl.block != nil:
			decl.kind = orderConstructor
		case fn.Name.IsExported():
			decl.kind = orderExported
		default:
		}
	}
	return decl
}

func isNamedTest(name string) bool {
	suffix, ok := strings.CutPrefix(name, "Test")
	first, _ := utf8.DecodeRuneInString(suffix)
	return ok && !unicode.IsLower(first)
}

func orderedConstructor(info *types.Info, fn *ast.FuncDecl, blocks map[*types.TypeName]*orderedType) *orderedType {
	results := info.Defs[fn.Name].Type().(*types.Signature).Results()
	if results.Len() == 0 {
		return nil
	}
	first := results.At(0).Type()
	if _, ok := first.Underlying().(*types.Interface); ok && fn.Name.IsExported() {
		if block, matched := interfaceConstructor(fn.Name.Name, blocks); matched {
			return block
		}
	}
	block := blocks[namedTypeObject(syntax.NamedOf(first))]
	if block != nil && (fn.Name.IsExported() || constructorNameMatches(fn.Name.Name, block.name.Name())) {
		return block
	}
	return nil
}

func constructorNameMatches(function, typeName string) bool {
	return strings.EqualFold(function, "new"+typeName) || strings.EqualFold(function, "must"+typeName)
}

func interfaceConstructor(function string, blocks map[*types.TypeName]*orderedType) (*orderedType, bool) {
	var match *orderedType
	count := 0
	for name, block := range blocks {
		if name == nil || name.IsAlias() || !constructorNameMatches(function, name.Name()) {
			continue
		}
		if strings.HasSuffix(function, name.Name()) {
			return block, true
		}
		match = block
		count++
	}
	if count == 1 {
		return match, true
	}
	return nil, count > 1
}

func orderedTestBlock(info *types.Info, fn *ast.FuncDecl, blocks map[*types.TypeName]*orderedType) *orderedType {
	var first *orderedType
	for node := range ast.Preorder(fn) {
		id, ok := node.(*ast.Ident)
		if !ok {
			continue
		}
		name, _ := info.Uses[id].(*types.TypeName)
		block := blocks[name]
		if block == nil || !block.declaration.IsValid() {
			continue
		}
		if block.hasMethods {
			return block
		}
		if first == nil {
			first = block
		}
	}
	return first
}

func valueDeclType(info *types.Info, decl *ast.GenDecl) *types.TypeName {
	return commonValueType(info, decl, false)
}

func namedTypeObject(named *types.Named) *types.TypeName {
	if named == nil {
		return nil
	}
	return named.Origin().Obj()
}

func topLevelDeclName(decl ast.Decl) string {
	switch decl := decl.(type) {
	case *ast.FuncDecl:
		return decl.Name.Name
	case *ast.GenDecl:
		if len(decl.Specs) == 0 {
			return decl.Tok.String()
		}
		switch spec := decl.Specs[0].(type) {
		case *ast.TypeSpec:
			return spec.Name.Name
		case *ast.ValueSpec:
			return spec.Names[0].Name
		default:
			return decl.Tok.String()
		}
	default:
		return ""
	}
}
