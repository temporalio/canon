package style

import (
	"bytes"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

const testTableInlineDoc = `In a _test.go file, put a slice or map literal in the range clause
when a local variable holds the literal and the loop is its only use.
The declaration must immediately precede the loop in the same block.
Blank lines and comments may separate them. Uses in the loop body,
in closures, or elsewhere in the function keep the declaration in place.
Generated files are exempt.`

func checkTestTableInline(pass *analysis.Pass) {
	files := syntax.Tests(pass.Fset, pass.Files)
	if len(files) == 0 {
		return
	}
	uses := make(map[types.Object]int)
	for _, object := range pass.TypesInfo.Uses {
		uses[object]++
	}
	for _, file := range files {
		for node := range ast.Preorder(file) {
			switch block := node.(type) {
			case *ast.BlockStmt:
				checkTestTableStatements(pass, uses, block.List)
			case *ast.CaseClause:
				checkTestTableStatements(pass, uses, block.Body)
			case *ast.CommClause:
				checkTestTableStatements(pass, uses, block.Body)
			default:
			}
		}
	}
}

func checkTestTableStatements(pass *analysis.Pass, uses map[types.Object]int, statements []ast.Stmt) {
	for i := 1; i < len(statements); i++ {
		loop, ok := statements[i].(*ast.RangeStmt)
		if !ok || loop.Tok != token.DEFINE {
			continue
		}
		id, ok := loop.X.(*ast.Ident)
		if !ok || uses[pass.TypesInfo.Uses[id]] != 1 {
			continue
		}
		decl := statements[i-1]
		name, value := testTableDeclaration(decl)
		if name == nil || pass.TypesInfo.Defs[name] != pass.TypesInfo.Uses[id] || !isTestTableLiteral(pass.TypesInfo, value) {
			continue
		}
		diagnostic := analysis.Diagnostic{
			Pos:     loop.For,
			Message: "inline the test cases into the range clause: for _, tc := range []T{...}",
		}
		if fix, ok := inlineTestTableFix(pass, decl, value, loop); ok {
			diagnostic.SuggestedFixes = []analysis.SuggestedFix{fix}
		}
		pass.Report(diagnostic)
	}
}

func testTableDeclaration(stmt ast.Stmt) (*ast.Ident, ast.Expr) {
	switch stmt := stmt.(type) {
	case *ast.AssignStmt:
		if stmt.Tok == token.DEFINE && len(stmt.Lhs) == 1 && len(stmt.Rhs) == 1 {
			name, _ := stmt.Lhs[0].(*ast.Ident)
			return name, stmt.Rhs[0]
		}
	case *ast.DeclStmt:
		decl, ok := stmt.Decl.(*ast.GenDecl)
		if ok && decl.Tok == token.VAR && !decl.Lparen.IsValid() && len(decl.Specs) == 1 {
			spec := decl.Specs[0].(*ast.ValueSpec)
			if spec.Type == nil && len(spec.Names) == 1 && len(spec.Values) == 1 {
				return spec.Names[0], spec.Values[0]
			}
		}
	default:
	}
	return nil, nil
}

func isTestTableLiteral(info *types.Info, value ast.Expr) bool {
	literal, ok := ast.Unparen(value).(*ast.CompositeLit)
	if !ok {
		return false
	}
	switch info.TypeOf(literal).Underlying().(type) {
	case *types.Slice, *types.Map:
		return true
	default:
		return false
	}
}

func inlineTestTableFix(pass *analysis.Pass, decl ast.Stmt, value ast.Expr, loop *ast.RangeStmt) (analysis.SuggestedFix, bool) {
	if pass.ReadFile == nil {
		return analysis.SuggestedFix{}, false
	}
	file := pass.Fset.File(decl.Pos())
	source, err := pass.ReadFile(file.Name())
	if err != nil {
		return analysis.SuggestedFix{}, false
	}
	prefix := source[file.Offset(decl.Pos()):file.Offset(value.Pos())]
	if bytes.Contains(prefix, []byte("//")) || bytes.Contains(prefix, []byte("/*")) {
		return analysis.SuggestedFix{}, false
	}
	replacement := source[file.Offset(value.Pos()):file.Offset(value.End())]
	if literal, ok := value.(*ast.CompositeLit); ok {
		switch literal.Type.(type) {
		case *ast.ArrayType, *ast.MapType:
		default:
			// Parenthesize named literals so the range clause parses.
			replacement = []byte("(" + string(replacement) + ")")
		}
	}
	end := decl.End()
	gap := bytes.TrimSpace(source[file.Offset(end):file.Offset(loop.Pos())])
	if len(gap) == 0 || bytes.Equal(gap, []byte(";")) {
		end = loop.Pos()
	}
	return analysis.SuggestedFix{
		Message: "Inline the test cases",
		TextEdits: []analysis.TextEdit{
			{Pos: decl.Pos(), End: end},
			{Pos: loop.X.Pos(), End: loop.X.End(), NewText: replacement},
		},
	}, true
}
