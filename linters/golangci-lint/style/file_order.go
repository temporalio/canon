package style

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"

	"golang.org/x/tools/go/analysis"
)

const fileOrderDoc = `Keep a file's constants and variables at the top, in one const
and one var declaration. Then keep each type with its member values,
constructors and methods, in that order. The type with methods that
matches the filename comes first, or the first type with methods if
none match. Methods of a type declared elsewhere form their own block.
A grouped type declaration can hold types with no members in the file.

Member values share the declared type, including iota continuations
and interface assertions. Keep them in one const and one var declaration
per type. An exported function or a newT or mustT function that first
returns T or *T is a constructor, including for generic T. An exported
NewT or MustT can also return an interface. For an interface result,
match the type name by exact case or by a unique case-insensitive match.
Variables with go:embed directives stay in the file's values section.

After the type blocks, put init, TestMain and the main package's main
before other exported functions. Put shared and unused helpers last.
Put a sole-caller helper directly after its caller, with sibling
helpers in first-reference order. A method stays in its own type
block. A reference from a value initializer or another file makes a
helper shared. Self-references are ignored, and mutually recursive
helpers stay independent.

In test files, type blocks have no primary type. A Test function that
references a local type belongs with that type's constructors.
Generated files and cgo translations are exempt, but their references
in the analysis pass count. If any visible regular Go file in the package
directory has a platform filename suffix or a build directive in its
first 4 KiB, helper placement is skipped on every platform and with any
build tags. The primary type is then the type named by the file, or the
first declared type with members in the file.

The suggested fix moves declarations with their comments and merges
repeated value blocks. It is omitted for position-sensitive directives
within the declarations, for changes that shift a generation directive
using GOLINE, and for changes that can affect package variable initialization
order. Groups with documentation or comments that cannot be preserved
stay intact, as do groups with go:embed directives that would need to split.
The package clause, imports and build header stay in place.`

func checkFileOrder(pass *analysis.Pass) {
	dirs := fileOrderDirectories(pass)
	var references map[*types.Func]token.Pos
	for _, file := range pass.Files {
		dir := filepath.Dir(pass.Fset.PositionFor(file.Package, false).Filename)
		layout := dirs[dir]
		if layout.testedElsewhere {
			continue
		}
		source, ok := readLayoutSource(pass.Fset, file)
		if !ok {
			continue
		}
		if !layout.constrained && references == nil {
			references = outsideFunctionReferences(pass)
		}
		order := modelFileOrder(pass, file, layout.constrained, references)
		reportFileOrder(pass, file, order, source)
	}
}

func reportFileOrder(pass *analysis.Pass, file *ast.File, order fileOrder, source layoutSource) {
	problems := order.problems()
	if len(problems) == 0 {
		return
	}
	fix := suggestFileOrder(pass, file, order, source)
	for i, problem := range problems {
		diagnostic := analysis.Diagnostic{Pos: problem.pos, Message: problem.message}
		if i == 0 && fix != nil {
			diagnostic.SuggestedFixes = []analysis.SuggestedFix{*fix}
		}
		pass.Report(diagnostic)
	}
}

type orderProblem struct {
	pos     token.Pos
	message string
}

func (order fileOrder) problems() []orderProblem {
	moves := order.rootMoves()
	previous := order.helperPredecessors(moves)
	targetPrevious := make(map[*orderedDecl]*orderedDecl)
	var last *orderedDecl
	for _, decl := range order.declarations() {
		targetPrevious[decl] = last
		last = decl
	}
	for _, root := range order.roots {
		if moves[root] == "" {
			checkOrderedChildren(root, previous, targetPrevious, moves)
		}
	}
	var problems []orderProblem
	reported := make(map[ast.Decl]bool)
	for _, decl := range order.source {
		if message := moves[decl]; message != "" && !reported[decl.node] {
			reported[decl.node] = true
			problems = append(problems, orderProblem{decl.node.Pos(), message})
		}
	}
	return problems
}

func (order fileOrder) rootMoves() map[*orderedDecl]string {
	moves := make(map[*orderedDecl]string)
	anchors := order.rootAnchors()
	var state rootOrderState
	state.slots = make(map[*orderedType]orderKind)
	state.values = make(map[valueSlot]bool)
	for _, decl := range order.source {
		if decl.caller != nil {
			continue
		}
		if message := state.misplacement(decl, anchors); message != "" {
			moves[decl] = message
			continue
		}
		state.keep(decl)
	}
	markOutOfOrderRoots(order, moves)
	return moves
}

type orderAnchors struct {
	typePos     token.Pos
	entryPos    token.Pos
	exportedPos token.Pos
}

func (order fileOrder) rootAnchors() orderAnchors {
	var anchors orderAnchors
	for _, decl := range order.roots {
		switch decl.kind {
		case orderType:
			anchors.typePos = max(anchors.typePos, decl.pos())
		case orderEntry:
			anchors.entryPos = max(anchors.entryPos, decl.pos())
		case orderExported:
			anchors.exportedPos = max(anchors.exportedPos, decl.pos())
		default:
		}
	}
	return anchors
}

type valueSlot struct {
	kind  orderKind
	block *orderedType
}

type rootOrderState struct {
	nonConst bool
	nonValue bool
	slots    map[*orderedType]orderKind
	values   map[valueSlot]bool
}

func (state *rootOrderState) misplacement(decl *orderedDecl, anchors orderAnchors) string {
	if decl.valueSpec != nil {
		return "split this var declaration so member values can stay with their types"
	}
	if decl.spec != nil {
		return "split this type declaration so each type can head its own block"
	}
	switch decl.kind {
	case orderConst, orderVar, orderMemberConst, orderMemberVar:
		slot := valueSlot{decl.kind, decl.block}
		if state.values[slot] {
			return decl.mergeMessage()
		}
		state.values[slot] = true
	default:
	}
	switch decl.kind {
	case orderConst:
		if state.nonConst {
			return decl.moveMessage()
		}
	case orderVar:
		if state.nonValue {
			return decl.moveMessage()
		}
	case orderEntry:
		if decl.pos() < anchors.typePos || state.slots[nil] >= orderExported {
			return decl.moveMessage()
		}
	case orderExported:
		if decl.pos() < anchors.typePos {
			return decl.moveMessage()
		}
	case orderShared:
		if decl.pos() < max(anchors.typePos, anchors.entryPos, anchors.exportedPos) {
			return decl.moveMessage()
		}
	default:
		if decl.block != nil && decl.kind != orderType &&
			(decl.pos() < decl.block.declaration || state.slots[decl.block] > orderSlot(decl)) {
			return decl.moveMessage()
		}
	}
	return ""
}

func (state *rootOrderState) keep(decl *orderedDecl) {
	state.nonConst = state.nonConst || decl.kind != orderConst
	state.nonValue = state.nonValue || decl.kind > orderVar
	if decl.kind != orderUnclassified {
		state.slots[decl.block] = max(state.slots[decl.block], orderSlot(decl))
	}
}

// Keep a longest subsequence of the remaining roots. This finds declarations
// that interrupt a block without reporting all the members they interrupt.
func markOutOfOrderRoots(order fileOrder, moves map[*orderedDecl]string) {
	target := order.roots
	ranks := make(map[*orderedDecl]int, len(target))
	for i, decl := range target {
		if decl.kind != orderUnclassified {
			ranks[decl] = i
		}
	}
	var tails []*orderedDecl
	previous := make(map[*orderedDecl]*orderedDecl)
	for _, decl := range order.source {
		rank, root := ranks[decl]
		if !root || moves[decl] != "" {
			continue
		}
		i, _ := slices.BinarySearchFunc(tails, rank, func(tail *orderedDecl, rank int) int {
			return ranks[tail] - rank
		})
		if i > 0 {
			previous[decl] = tails[i-1]
		}
		if i == len(tails) {
			tails = append(tails, decl)
		} else {
			tails[i] = decl
		}
	}
	if len(tails) == 0 {
		return
	}
	kept := make(map[*orderedDecl]bool, len(tails))
	for decl := tails[len(tails)-1]; decl != nil; decl = previous[decl] {
		kept[decl] = true
	}
	var previousType *orderedDecl
	for _, decl := range target {
		if decl.kind != orderUnclassified && !kept[decl] && moves[decl] == "" {
			moves[decl] = decl.moveMessage()
			if decl.kind == orderType {
				moves[decl] = typeMoveMessage(decl, previousType, order.primary)
			}
		}
		if orderSection(decl) == orderType {
			previousType = decl
		}
	}
}

func typeMoveMessage(decl, previous *orderedDecl, primary *orderedType) string {
	switch {
	case decl.block != nil && decl.block == primary:
		return fmt.Sprintf("type %s belongs first in the type section", decl.name())
	case previous != nil && previous.block != nil:
		return fmt.Sprintf("type declaration %s belongs after the %s type block", decl.name(), previous.block.name.Name())
	case previous != nil:
		return fmt.Sprintf("type declaration %s belongs after type declaration %s", decl.name(), previous.name())
	default:
		return decl.moveMessage()
	}
}

func (order fileOrder) helperPredecessors(moves map[*orderedDecl]string) map[*orderedDecl]*orderedDecl {
	previous := make(map[*orderedDecl]*orderedDecl)
	lastHelper := make(map[*orderedDecl]*orderedDecl)
	var lastRoot *orderedDecl
	for _, decl := range order.source {
		if decl.caller == nil {
			if moves[decl] == "" {
				lastRoot = decl
			}
			continue
		}
		root := helperRoot(decl)
		before := lastRoot
		if last := lastHelper[root]; last != nil && (before == nil || last.pos() > before.pos()) {
			before = last
		}
		previous[decl] = before
		lastHelper[root] = decl
	}
	return previous
}

func helperRoot(decl *orderedDecl) *orderedDecl {
	for decl.caller != nil {
		decl = decl.caller
	}
	return decl
}

func checkOrderedChildren(caller *orderedDecl, previous, targetPrevious map[*orderedDecl]*orderedDecl, moves map[*orderedDecl]string) *orderedDecl {
	last := caller
	for _, helper := range caller.helpers {
		before := previous[helper]
		for before != nil && misplacedHelperAncestor(before, moves) {
			before = previous[before]
		}
		if before != last {
			moves[helper] = fmt.Sprintf("helper %s belongs directly after %s", helper.name(), targetPrevious[helper].name())
			continue
		}
		last = checkOrderedChildren(helper, previous, targetPrevious, moves)
	}
	return last
}

func misplacedHelperAncestor(decl *orderedDecl, moves map[*orderedDecl]string) bool {
	for ; decl != nil; decl = decl.caller {
		if moves[decl] != "" {
			return true
		}
	}
	return false
}

func (decl *orderedDecl) mergeMessage() string {
	if decl.block == nil {
		return fmt.Sprintf("%s block belongs in the single %s declaration at the top of the file", decl.keyword(), decl.keyword())
	}
	return fmt.Sprintf("%s block belongs in the single member %s declaration for type %s",
		decl.keyword(), decl.keyword(), decl.block.name.Name())
}

func (decl *orderedDecl) keyword() token.Token {
	return decl.node.(*ast.GenDecl).Tok
}

func (decl *orderedDecl) moveMessage() string {
	switch decl.kind {
	case orderConst:
		return "const block belongs at the top of the file"
	case orderVar:
		return "var block belongs at the top of the file, after constants"
	case orderType:
		return fmt.Sprintf("type declaration %s belongs in the type section", decl.name())
	case orderMemberConst, orderMemberVar:
		return fmt.Sprintf("member %s block belongs after type %s and before its constructors and methods", decl.keyword(), decl.block.name.Name())
	case orderConstructor:
		return fmt.Sprintf("constructor %s belongs after type %s and its member values, before its methods", decl.name(), decl.block.name.Name())
	case orderTest:
		return fmt.Sprintf("test entry %s belongs after type %s and its member values, before its methods", decl.name(), decl.block.name.Name())
	case orderMethod:
		return fmt.Sprintf("method %s belongs in the %s type block, after its constructors", decl.name(), decl.block.name.Name())
	case orderEntry:
		return fmt.Sprintf("entry point %s belongs after the type blocks and before the other functions", decl.name())
	case orderExported:
		return fmt.Sprintf("exported function %s belongs after the type blocks and entry points", decl.name())
	case orderShared:
		return fmt.Sprintf("shared helper %s belongs at the end of the file", decl.name())
	default:
		return ""
	}
}
