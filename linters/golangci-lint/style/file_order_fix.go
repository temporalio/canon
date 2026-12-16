package style

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

func readLayoutSource(fset *token.FileSet, file *ast.File) (layoutSource, bool) {
	physical := fset.File(file.Package)
	filename := fset.PositionFor(file.Package, false).Filename
	// cgo can give the translation the original file's positions. Use the
	// physical source for edits and leave translated files alone.
	if ast.IsGenerated(file) {
		return layoutSource{}, false
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		return layoutSource{}, false
	}
	original, err := parser.ParseFile(token.NewFileSet(), filename, data, parser.ImportsOnly|parser.SkipObjectResolution)
	if err != nil {
		return layoutSource{}, false
	}
	for _, spec := range original.Imports {
		if path, _ := strconv.Unquote(spec.Path.Value); path == "C" {
			return layoutSource{}, false
		}
	}
	return layoutSource{file: physical, bytes: data}, true
}

func suggestFileOrder(pass *analysis.Pass, file *ast.File, order fileOrder, text layoutSource) *analysis.SuggestedFix {
	if !text.matchesAST(file) {
		return nil
	}
	target := order.declarations()
	if slices.ContainsFunc(target, func(decl *orderedDecl) bool { return decl.valueSpec != nil }) ||
		!preservesVariableInitialization(pass, order.source, target) {
		return nil
	}
	decls, header := layoutBody(file)
	spans := text.spans(decls, file.Comments, header, file.End(), false)
	start, end := spans[0].start, spans[len(spans)-1].end
	// Moving a leading doc comment onto the package or import line would detach it.
	if text.file.Line(start) == text.file.Line(header) || hasPinnedLayoutComment(file.Comments, start, end) {
		return nil
	}
	fragments, ok := layoutFragments(file, text, decls, spans, target)
	if !ok {
		return nil
	}
	reordered, ok := renderOrderedFile(pass.TypesInfo, file, text, fragments, target)
	if !ok || !text.validReplacement(file, start, end, reordered) {
		return nil
	}
	return &analysis.SuggestedFix{
		Message:   "Reorder file declarations",
		TextEdits: []analysis.TextEdit{{Pos: start, End: end, NewText: reordered}},
	}
}

func layoutBody(file *ast.File) ([]ast.Node, token.Pos) {
	header := file.Name.End()
	var decls []ast.Node
	for _, node := range file.Decls {
		if decl, ok := node.(*ast.GenDecl); ok && decl.Tok == token.IMPORT {
			header = decl.End()
			continue
		}
		decls = append(decls, node)
	}
	return decls, header
}

func hasPinnedLayoutComment(groups []*ast.CommentGroup, start, end token.Pos) bool {
	for _, group := range groups {
		for _, comment := range group.List {
			if comment.Pos() < start || comment.Pos() >= end || pinsGenerateLine(comment.Text) {
				continue
			}
			switch {
			case strings.HasPrefix(comment.Text, "//go:"),
				strings.HasPrefix(comment.Text, "//line "),
				strings.HasPrefix(comment.Text, "/*line "),
				strings.HasPrefix(comment.Text, "//export "),
				strings.HasPrefix(comment.Text, "//extern "):
				return true
			default:
			}
		}
	}
	return false
}

func pinsGenerateLine(comment string) bool {
	return (strings.HasPrefix(comment, "//go:generate ") || strings.HasPrefix(comment, "//go:generate\t")) &&
		(strings.Contains(comment, "$GOLINE") || strings.Contains(comment, "${GOLINE}"))
}

func preservesVariableInitialization(pass *analysis.Pass, source, target []*orderedDecl) bool {
	if slices.Equal(initializedDecls(source), initializedDecls(target)) {
		return true
	}
	// The Go runtime initializes variables in dependency order, using
	// declaration order to choose among ready variables. A call can
	// also observe state through a dependency the Go compiler cannot see.
	for _, initializer := range pass.TypesInfo.InitOrder {
		if pass.TypesInfo.Types[initializer.Rhs].Value == nil {
			return false
		}
	}
	return true
}

func initializedDecls(decls []*orderedDecl) []*orderedDecl {
	var result []*orderedDecl
	for _, decl := range decls {
		if decl.kind != orderVar && decl.kind != orderMemberVar {
			continue
		}
		for _, item := range decl.node.(*ast.GenDecl).Specs {
			if len(item.(*ast.ValueSpec).Values) != 0 {
				result = append(result, decl)
				break
			}
		}
	}
	return result
}

type layoutSpan struct {
	start token.Pos
	end   token.Pos
}

type layoutSource struct {
	file  *token.File
	bytes []byte
}

// matchesAST checks that the file on disk has the declarations, comments
// and byte offsets used by the analyzer.
func (source layoutSource) matchesAST(file *ast.File) bool {
	if len(source.bytes) != source.file.Size() {
		return false
	}
	fset := token.NewFileSet()
	if base := source.file.Base(); base > 1 {
		fset.AddFile("", base-1, 0)
	}
	mode := parser.ParseComments
	if file.Scope == nil {
		mode |= parser.SkipObjectResolution
	}
	original, err := parser.ParseFile(fset, source.file.Name(), source.bytes, mode)
	return err == nil && reflect.DeepEqual(file, original)
}

func (source layoutSource) commentEnd(comment *ast.Comment) token.Pos {
	start := source.file.Offset(comment.Pos())
	raw := source.bytes[start:]
	if bytes.HasPrefix(raw, []byte("//")) {
		if end := bytes.IndexByte(raw, '\n'); end >= 0 {
			return comment.Pos() + token.Pos(end)
		}
		return source.file.Pos(len(source.bytes))
	}
	end := bytes.Index(raw[2:], []byte("*/"))
	return comment.Pos() + token.Pos(end+4)
}

func (source layoutSource) between(start, end token.Pos) []byte {
	return source.bytes[source.file.Offset(start):source.file.Offset(end)]
}

func (source layoutSource) validReplacement(file *ast.File, start, end token.Pos, replacement []byte) bool {
	var result bytes.Buffer
	result.Write(source.bytes[:source.file.Offset(start)])
	result.Write(replacement)
	result.Write(source.bytes[source.file.Offset(end):])
	fset := token.NewFileSet()
	edited, err := parser.ParseFile(fset, source.file.Name(), result.Bytes(), parser.ParseComments|parser.SkipObjectResolution)
	return err == nil && slices.Equal(generateDirectiveLines(source.file, file), generateDirectiveLines(fset.File(edited.Package), edited))
}

type generateDirective struct {
	line int
	text string
}

func generateDirectiveLines(physical *token.File, file *ast.File) []generateDirective {
	var directives []generateDirective
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if pinsGenerateLine(comment.Text) {
				directives = append(directives, generateDirective{physical.Line(comment.Pos()), comment.Text})
			}
		}
	}
	return directives
}

// spans keeps comments on a declaration's last line with that declaration.
// Comments on intervening lines travel with the next declaration. File
// headers and footers stay outside the edit.
func (source layoutSource) spans(nodes []ast.Node, groups []*ast.CommentGroup, header, end token.Pos, keepFooter bool) []layoutSpan {
	spans := make([]layoutSpan, len(nodes))
	for i, node := range nodes {
		spans[i] = layoutSpan{node.Pos(), node.End()}
	}
	index := 0
	for _, group := range groups {
		for _, comment := range group.List {
			if comment.Pos() < header || (keepFooter && source.commentEnd(comment) > end) {
				continue
			}
			for index < len(nodes) && nodes[index].End() <= comment.Pos() {
				index++
			}
			source.attachLayoutComment(nodes, spans, index, header, keepFooter, comment)
		}
	}
	return spans
}

func (source layoutSource) attachLayoutComment(nodes []ast.Node, spans []layoutSpan, index int, header token.Pos, keepFooter bool, comment *ast.Comment) {
	switch {
	case index > 0 && source.file.Line(nodes[index-1].End()) == source.file.Line(comment.Pos()):
		spans[index-1].end = source.commentEnd(comment)
	case index == len(nodes) && keepFooter:
		spans[index-1].end = source.commentEnd(comment)
	case index < len(nodes) && comment.Pos() < nodes[index].Pos():
		if index != 0 || source.file.Line(header) != source.file.Line(comment.Pos()) || keepFooter {
			spans[index].start = min(spans[index].start, comment.Pos())
		}
	default:
	}
}

type layoutFragment struct {
	span      layoutSpan
	splitText string
}

func layoutFragments(file *ast.File, source layoutSource, nodes []ast.Node, spans []layoutSpan, target []*orderedDecl) (map[*orderedDecl]layoutFragment, bool) {
	byNode := make(map[ast.Node]layoutSpan, len(nodes))
	for i, node := range nodes {
		byNode[node] = spans[i]
	}
	fragments := make(map[*orderedDecl]layoutFragment, len(target))
	splits := make(map[ast.Decl]map[*ast.TypeSpec]string)
	for _, decl := range target {
		span := byNode[decl.node]
		fragment := layoutFragment{span: span}
		if decl.spec != nil {
			if splits[decl.node] == nil {
				group := decl.node.(*ast.GenDecl)
				if !source.canReshapeGroup(file, group, span) {
					return nil, false
				}
				splits[decl.node] = splitLayoutTypes(file, source, group, span)
			}
			fragment.splitText = splits[decl.node][decl.spec]
		}
		fragments[decl] = fragment
	}
	return fragments, true
}

func splitLayoutTypes(file *ast.File, source layoutSource, group *ast.GenDecl, span layoutSpan) map[*ast.TypeSpec]string {
	nodes := make([]ast.Node, len(group.Specs))
	for i, spec := range group.Specs {
		nodes[i] = spec
	}
	spans := source.spans(nodes, file.Comments, group.Lparen+1, group.Rparen, true)
	result := make(map[*ast.TypeSpec]string, len(nodes))
	for i, node := range nodes {
		spec := node.(*ast.TypeSpec)
		start, end := spans[i].start, spans[i].end
		lead := source.between(start, spec.Pos())
		var text strings.Builder
		if i == 0 {
			if lead := source.between(span.start, group.Pos()); len(lead) != 0 {
				// The group comment describes all the original specs.
				text.Write(bytes.TrimSpace(lead))
				text.WriteString("\n\n")
			}
			if before := bytes.TrimSpace(source.between(group.TokPos+token.Pos(len(group.Tok.String())), group.Lparen)); len(before) != 0 {
				text.Write(before)
				text.WriteByte('\n')
			}
		}
		if comments := bytes.TrimSpace(lead); len(comments) != 0 {
			text.Write(comments)
			text.WriteByte('\n')
		}
		text.WriteString("type ")
		text.Write(source.between(spec.Pos(), end))
		if i == len(nodes)-1 {
			if after := bytes.TrimSpace(source.between(group.Rparen+1, span.end)); len(after) != 0 {
				text.WriteByte('\n')
				text.Write(after)
			}
		}
		result[spec] = text.String()
	}
	return result
}

func renderOrderedFile(info *types.Info, file *ast.File, source layoutSource, fragments map[*orderedDecl]layoutFragment, target []*orderedDecl) ([]byte, bool) {
	var result bytes.Buffer
	for len(target) != 0 {
		decl := target[0]
		count := layoutValueRun(target)
		fragment := fragments[decl]
		switch {
		case count > 1:
			group, ok := mergeLayoutValues(info, file, source, fragments, target[:count])
			if !ok {
				return nil, false
			}
			result.Write(group)
		case fragment.splitText != "":
			result.WriteString(fragment.splitText)
		default:
			result.Write(source.between(fragment.span.start, fragment.span.end))
		}
		target = target[count:]
		if len(target) != 0 {
			result.WriteString("\n\n")
		}
	}
	return result.Bytes(), true
}

func layoutValueRun(target []*orderedDecl) int {
	first := target[0]
	switch first.kind {
	case orderConst, orderVar, orderMemberConst, orderMemberVar:
		for i, next := range target[1:] {
			if next.kind != first.kind || next.block != first.block {
				return i + 1
			}
		}
		return len(target)
	default:
		return 1
	}
}

func mergeLayoutValues(info *types.Info, file *ast.File, source layoutSource, fragments map[*orderedDecl]layoutFragment, decls []*orderedDecl) ([]byte, bool) {
	var result bytes.Buffer
	result.WriteString(decls[0].keyword().String() + " (\n")
	offset := 0
	for _, decl := range decls {
		node := decl.node.(*ast.GenDecl)
		span := fragments[decl].span
		if !source.canReshapeGroup(file, node, span) {
			return nil, false
		}
		result.Write(bytes.TrimSpace(valueGroupContents(info, source, node, span, offset)))
		result.WriteByte('\n')
		offset += len(node.Specs)
	}
	result.WriteString(")")
	group, err := format.Source(result.Bytes())
	return bytes.TrimSpace(group), err == nil
}

func (source layoutSource) canReshapeGroup(file *ast.File, group *ast.GenDecl, span layoutSpan) bool {
	// A group doc applies to every spec in that group. Merging it
	// would widen its scope or detach it from the original group.
	if group.Lparen.IsValid() && group.Doc != nil {
		return false
	}
	first, _ := slices.BinarySearchFunc(file.Comments, span.start, func(comments *ast.CommentGroup, start token.Pos) int {
		return comparePosition(comments.End(), start)
	})
	for _, comments := range file.Comments[first:] {
		if comments.Pos() >= span.end {
			break
		}
		for _, comment := range comments.List {
			if comment.Pos() < span.start || comment.Pos() >= span.end {
				continue
			}
			if (group.Rparen.IsValid() && source.file.Line(comment.Pos()) == source.file.Line(group.Rparen)) ||
				bytes.ContainsRune(source.between(comment.Pos(), source.commentEnd(comment)), '\r') {
				return false
			}
		}
	}
	return true
}

func valueGroupContents(info *types.Info, source layoutSource, node *ast.GenDecl, span layoutSpan, offset int) []byte {
	edits := []analysis.TextEdit{{Pos: node.TokPos, End: node.TokPos + token.Pos(len(node.Tok.String()))}}
	if node.Lparen.IsValid() {
		edits = append(edits, analysis.TextEdit{Pos: node.Lparen, End: node.Lparen + 1})
	}
	if offset != 0 && node.Tok == token.CONST {
		for child := range ast.Preorder(node) {
			if id, ok := child.(*ast.Ident); ok && id.Name == "iota" && info.Uses[id] == types.Universe.Lookup("iota") {
				// Implicit specs reuse the expression with their own iota.
				edits = append(edits, analysis.TextEdit{Pos: id.Pos(), End: id.End(),
					NewText: []byte("(iota - " + strconv.Itoa(offset) + ")")})
			}
		}
	}
	if node.Rparen.IsValid() {
		edits = append(edits, analysis.TextEdit{Pos: node.Rparen, End: node.Rparen + 1})
	}
	var result bytes.Buffer
	start := span.start
	for _, edit := range edits {
		result.Write(source.between(start, edit.Pos))
		result.Write(edit.NewText)
		start = edit.End
	}
	result.Write(source.between(start, span.end))
	return result.Bytes()
}
