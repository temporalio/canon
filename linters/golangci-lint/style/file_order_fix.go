package style

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

func suggestFileOrder(pass *analysis.Pass, file *ast.File, order fileOrder) *analysis.SuggestedFix {
	if pass.ReadFile == nil {
		return nil
	}
	tokenFile := pass.Fset.File(file.Package)
	source, err := pass.ReadFile(tokenFile.Name())
	if err != nil || len(source) != tokenFile.Size() {
		return nil
	}
	target := order.declarations()
	if !preservesVariableInitialization(pass, order.source, target) {
		return nil
	}
	text := layoutSource{file: tokenFile, bytes: source}
	decls, header := layoutBody(file)
	spans := text.spans(decls, file.Comments, header, file.End(), false)
	start, end := spans[0].start, spans[len(spans)-1].end
	if hasPinnedLayoutComment(file.Comments, start, end) {
		return nil
	}
	fragments := layoutFragments(file, text, decls, spans, target)
	reordered, ok := renderOrderedFile(pass.TypesInfo, text, fragments, target)
	if !ok || !text.validReplacement(start, end, reordered) {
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
		if group.End() <= start || group.Pos() >= end {
			continue
		}
		for _, comment := range group.List {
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

func (source layoutSource) between(start, end token.Pos) []byte {
	return source.bytes[source.file.Offset(start):source.file.Offset(end)]
}

func (source layoutSource) validReplacement(start, end token.Pos, replacement []byte) bool {
	var result bytes.Buffer
	result.Write(source.bytes[:source.file.Offset(start)])
	result.Write(replacement)
	result.Write(source.bytes[source.file.Offset(end):])
	_, err := parser.ParseFile(token.NewFileSet(), source.file.Name(), result.Bytes(), parser.SkipObjectResolution)
	return err == nil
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
			if comment.Pos() < header || (keepFooter && comment.End() > end) {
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
		spans[index-1].end = comment.End()
	case index == len(nodes) && keepFooter:
		spans[index-1].end = comment.End()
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

func layoutFragments(file *ast.File, source layoutSource, nodes []ast.Node, spans []layoutSpan, target []*orderedDecl) map[*orderedDecl]layoutFragment {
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
				splits[decl.node] = splitLayoutTypes(file, source, decl.node.(*ast.GenDecl), span)
			}
			fragment.splitText = splits[decl.node][decl.spec]
		}
		fragments[decl] = fragment
	}
	return fragments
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
			text.Write(source.between(span.start, group.Pos()))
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

func renderOrderedFile(info *types.Info, source layoutSource, fragments map[*orderedDecl]layoutFragment, target []*orderedDecl) ([]byte, bool) {
	var result bytes.Buffer
	for len(target) != 0 {
		decl := target[0]
		count := layoutValueRun(target)
		fragment := fragments[decl]
		switch {
		case count > 1:
			group, ok := mergeLayoutValues(info, source, fragments, target[:count])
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

func mergeLayoutValues(info *types.Info, source layoutSource, fragments map[*orderedDecl]layoutFragment, decls []*orderedDecl) ([]byte, bool) {
	var result bytes.Buffer
	result.WriteString(decls[0].keyword().String() + " (\n")
	offset := 0
	for _, decl := range decls {
		node := decl.node.(*ast.GenDecl)
		span := fragments[decl].span
		result.Write(bytes.TrimSpace(valueGroupContents(info, source, node, span, offset)))
		result.WriteByte('\n')
		offset += len(node.Specs)
	}
	result.WriteString(")")
	group, err := format.Source(result.Bytes())
	return bytes.TrimSpace(group), err == nil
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
