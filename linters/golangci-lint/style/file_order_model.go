package style

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

type orderKind uint8

const (
	orderConst orderKind = iota
	orderVar
	orderType
	orderMemberConst
	orderMemberVar
	orderConstructor
	orderTest
	orderMethod
	orderEntry
	orderExported
	orderShared
)

type orderedDecl struct {
	node ast.Decl
	// spec is set when a grouped type declaration must be split.
	spec    *ast.TypeSpec
	kind    orderKind
	block   *orderedType
	caller  *orderedDecl
	helpers []*orderedDecl
}

func (decl *orderedDecl) pos() token.Pos {
	if decl.spec != nil {
		return decl.spec.Pos()
	}
	return decl.node.Pos()
}

func (decl *orderedDecl) name() string {
	if decl.spec != nil {
		return decl.spec.Name.Name
	}
	return topLevelDeclName(decl.node)
}

type orderedType struct {
	name         *types.TypeName
	declarations []*orderedDecl
	anchor       token.Pos
	declaration  token.Pos
	hasMethods   bool
}

type fileOrder struct {
	source []*orderedDecl
	// roots are in layout order. Every step-down helper is a child of its caller.
	roots   []*orderedDecl
	primary *orderedType
}

func (order fileOrder) declarations() []*orderedDecl {
	result := make([]*orderedDecl, 0, len(order.source))
	for _, decl := range order.roots {
		result = appendOrderedDecl(result, decl)
	}
	return result
}

func appendOrderedDecl(result []*orderedDecl, decl *orderedDecl) []*orderedDecl {
	result = append(result, decl)
	for _, helper := range decl.helpers {
		result = appendOrderedDecl(result, helper)
	}
	return result
}

func modelFileOrder(pass *analysis.Pass, file *ast.File, references siblingReferences) fileOrder {
	blocks := indexOrderedTypes(pass, file)
	test := syntax.IsTest(pass.Fset, file)
	var order fileOrder
	if !test {
		order.primary = primaryOrderedType(pass, file, blocks)
	}
	order.source = classifyOrderedDecls(pass, file, blocks, order.primary, test)
	filename := filepath.Base(pass.Fset.File(file.Package).Name())
	linkOrderedHelpers(pass.TypesInfo, file, order.source, filename, references)
	order.roots = orderedRoots(order.source, order.primary)
	return order
}

func indexOrderedTypes(pass *analysis.Pass, file *ast.File) map[*types.TypeName]*orderedType {
	blocks := make(map[*types.TypeName]*orderedType)
	for _, decl := range file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, item := range group.Specs {
			spec := item.(*ast.TypeSpec)
			name := pass.TypesInfo.Defs[spec.Name].(*types.TypeName)
			blocks[name] = &orderedType{name: name, anchor: spec.Pos(), declaration: spec.Pos(),
				hasMethods: !name.IsAlias() && hasProductionMethod(pass, spec.Name)}
		}
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil {
			continue
		}
		name := namedTypeObject(syntax.NamedOf(syntax.ReceiverType(pass, fn)))
		if blocks[name] == nil {
			blocks[name] = &orderedType{name: name, anchor: fn.Pos()}
		}
		blocks[name].hasMethods = true
	}
	return blocks
}

func classifyOrderedDecls(pass *analysis.Pass, file *ast.File, blocks map[*types.TypeName]*orderedType, primary *orderedType, test bool) []*orderedDecl {
	var result []*orderedDecl
	var groups []*ast.GenDecl
	for _, node := range file.Decls {
		switch node := node.(type) {
		case *ast.FuncDecl:
			result = append(result, classifyOrderedFunc(pass, node, blocks, test))
		case *ast.GenDecl:
			switch node.Tok {
			case token.CONST, token.VAR:
				result = append(result, classifyOrderedValue(pass.TypesInfo, node, blocks))
			case token.TYPE:
				groups = append(groups, node)
			default:
			}
		default:
		}
	}
	for _, decl := range result {
		if decl.block != nil {
			decl.block.declarations = append(decl.block.declarations, decl)
		}
	}
	for _, group := range groups {
		result = append(result, classifyOrderedTypes(pass.TypesInfo, group, blocks, primary)...)
	}
	slices.SortFunc(result, func(a, b *orderedDecl) int { return comparePosition(a.pos(), b.pos()) })
	return result
}

func comparePosition(a, b token.Pos) int {
	return int(a - b)
}

func classifyOrderedTypes(info *types.Info, group *ast.GenDecl, blocks map[*types.TypeName]*orderedType, primary *orderedType) []*orderedDecl {
	var declarations []*orderedDecl
	hasMembers := false
	var first *orderedType
	for i, item := range group.Specs {
		spec := item.(*ast.TypeSpec)
		block := blocks[info.Defs[spec.Name].(*types.TypeName)]
		if i == 0 {
			first = block
		}
		hasMembers = hasMembers || len(block.declarations) != 0 || (block == primary && i != 0)
		declarations = append(declarations, &orderedDecl{node: group, spec: spec, kind: orderType, block: block})
	}
	switch {
	case group.Lparen.IsValid() && hasMembers:
		return declarations
	case len(declarations) == 1:
		declarations[0].spec = nil
		return declarations
	default:
		return []*orderedDecl{{node: group, kind: orderType, block: first}}
	}
}

func primaryOrderedType(pass *analysis.Pass, file *ast.File, blocks map[*types.TypeName]*orderedType) *orderedType {
	filename := filepath.Base(pass.Fset.File(file.Package).Name())
	var first *orderedType
	var exact, matching *orderedType
	for _, block := range blocks {
		if !block.hasMethods || block.name == nil {
			continue
		}
		if first == nil || block.anchor < first.anchor {
			first = block
		}
		stem := typeFileStem(block.name.Name())
		if filename == stem+".go" && (exact == nil || block.anchor < exact.anchor) {
			exact = block
		}
		if hasPlacementSuffix(file, filename, stem) && (matching == nil || block.anchor < matching.anchor) {
			matching = block
		}
	}
	if exact != nil {
		return exact
	}
	if matching != nil {
		return matching
	}
	return first
}

func orderedRoots(source []*orderedDecl, primary *orderedType) []*orderedDecl {
	var roots []*orderedDecl
	for _, decl := range source {
		if decl.caller == nil {
			roots = append(roots, decl)
		}
	}
	slices.SortStableFunc(roots, func(a, b *orderedDecl) int {
		if orderSection(a) != orderSection(b) {
			return int(orderSection(a)) - int(orderSection(b))
		}
		if orderSection(a) == orderType && a.block != b.block {
			switch {
			case a.block != nil && a.block == primary:
				return -1
			case b.block != nil && b.block == primary:
				return 1
			default:
				return comparePosition(orderAnchor(a), orderAnchor(b))
			}
		}
		// Constructors and test entries share a slot.
		return int(orderSlot(a)) - int(orderSlot(b))
	})
	return roots
}

func orderSection(decl *orderedDecl) orderKind {
	if decl.block != nil {
		return orderType
	}
	return decl.kind
}

func orderSlot(decl *orderedDecl) orderKind {
	if decl.kind == orderTest {
		return orderConstructor
	}
	return decl.kind
}

func orderAnchor(decl *orderedDecl) token.Pos {
	if decl.block != nil {
		return decl.block.anchor
	}
	return decl.pos()
}
