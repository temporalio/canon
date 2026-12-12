package codereview

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// documented is a declared name and the comment that documents it.
type documented struct {
	name *ast.Ident
	kind string
	doc  *ast.CommentGroup
	// grouped reports whether the comment documents a group of several
	// specs rather than this name alone.
	grouped bool
	// comment is a spec's trailing line comment.
	comment *ast.CommentGroup
	// block is the parenthesized const or var declaration holding a
	// value spec, or nil.
	block *ast.GenDecl
	// conventional reports whether the declaration is a method whose
	// meaning is set by convention, so it needs no doc comment.
	conventional bool
}

// exportedDeclarations returns the exported declarations of the
// non-test, non-generated files, with their doc comments.
func exportedDeclarations(pass *analysis.Pass) []documented {
	var found []documented
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if exportedFunc(pass, decl) {
					found = append(found, documented{
						name: decl.Name, kind: funcKind(decl), doc: docOf(decl.Doc),
						conventional: conventionalMethod(pass.TypesInfo, decl),
					})
				}
			case *ast.GenDecl:
				found = append(found, exportedSpecs(decl)...)
			}
		}
	}
	return found
}

func funcKind(decl *ast.FuncDecl) string {
	if decl.Recv != nil {
		return "method"
	}
	return "function"
}

func exportedFunc(pass *analysis.Pass, decl *ast.FuncDecl) bool {
	if !decl.Name.IsExported() {
		return false
	}
	return decl.Recv == nil || ast.IsExported(receiverTypeName(pass.TypesInfo, decl))
}

// commonMethods returns the methods golint and revive do not require to be
// documented: their meaning is fixed by error, io.Reader, http.Handler,
// fmt.Stringer, errors.Unwrap and io.Writer.
func commonMethods() []string {
	return []string{errorName, "Read", "ServeHTTP", "String", "Unwrap", "Write"}
}

// sortMethods returns the methods of sort.Interface.
func sortMethods() []string {
	return []string{"Len", "Less", "Swap"}
}

// conventionalMethod reports whether decl is a method that golint and
// revive exempt: one of commonMethods, or Len, Less or Swap on a type that
// declares all three.
func conventionalMethod(info *types.Info, decl *ast.FuncDecl) bool {
	if decl.Recv == nil {
		return false
	}
	if slices.Contains(commonMethods(), decl.Name.Name) {
		return true
	}
	sorting := sortMethods()
	if !slices.Contains(sorting, decl.Name.Name) {
		return false
	}
	declared := 0
	for method := range receiverNamed(info, decl).Origin().Methods() {
		if slices.Contains(sorting, method.Name()) {
			declared++
		}
	}
	return declared == len(sorting)
}

func exportedSpecs(decl *ast.GenDecl) []documented {
	grouped := decl.Lparen.IsValid() && len(decl.Specs) > 1
	var block *ast.GenDecl
	if decl.Lparen.IsValid() {
		block = decl
	}
	var found []documented
	for _, spec := range decl.Specs {
		switch spec := spec.(type) {
		case *ast.TypeSpec:
			if spec.Name.IsExported() {
				found = append(found, documented{
					name: spec.Name, kind: "type", doc: docOf(spec.Doc, decl.Doc),
					grouped: spec.Doc == nil && grouped, comment: spec.Comment,
				})
			}
		case *ast.ValueSpec:
			index := slices.IndexFunc(spec.Names, (*ast.Ident).IsExported)
			if index >= 0 {
				found = append(found, documented{
					name: spec.Names[index], kind: decl.Tok.String(), doc: docOf(spec.Doc, decl.Doc),
					grouped: spec.Doc == nil && grouped, comment: spec.Comment, block: block,
				})
			}
		}
	}
	return found
}

// docOf returns the first comment group that has text.
func docOf(groups ...*ast.CommentGroup) *ast.CommentGroup {
	for _, group := range groups {
		if strings.TrimSpace(group.Text()) != "" {
			return group
		}
	}
	return nil
}

func checkDocSentences(pass *analysis.Pass) {
	nouns := properNouns(pass)
	for _, declaration := range exportedDeclarations(pass) {
		if declaration.doc != nil && !declaration.grouped && !inValueGroup(declaration) {
			checkSentence(pass, nouns, declaration.doc, declaration.name.Name, declaration.name.Pos())
		}
	}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		if file.Doc == nil {
			continue
		}
		if pass.Pkg.Name() == mainPackage {
			checkSentence(pass, nouns, file.Doc, "", file.Package)
			continue
		}
		checkSentence(pass, nouns, file.Doc, "Package "+pass.Pkg.Name(), file.Package)
	}
}

// inValueGroup reports whether a declaration is a spec of a parenthesized
// const or var group with several specs. go/doc documents such a group as a
// whole, by its own doc comment, and shows the comments inside it as source,
// so a comment above one spec, often a section label, is not that spec's
// doc comment.
func inValueGroup(declaration documented) bool {
	return declaration.block != nil && len(declaration.block.Specs) > 1
}

// checkSentence reports, at pos, a doc comment whose first paragraph does
// not start with name, after an optional article, or that does not end like
// a sentence and runs two sentences together (see runsOn). An empty name
// skips the first check. A paragraph that lacks only its final period is
// not reported: it renders the same either way.
func checkSentence(pass *analysis.Pass, nouns map[string]bool, doc *ast.CommentGroup, name string, pos token.Pos) {
	paragraph, _, _ := strings.Cut(strings.TrimSpace(doc.Text()), "\n\n")
	if paragraph == "" {
		return
	}
	if name != "" && !startsWith(paragraph, name) {
		pass.Reportf(pos, "doc comment should begin with %q", name)
	}
	last, _ := utf8.DecodeLastRuneInString(paragraph)
	if !strings.ContainsRune(sentenceEnds, last) && runsOn(pass.Pkg.Scope(), nouns, paragraph) {
		pass.Reportf(pos, "doc comment should be full sentences ending in periods: godoc joins its lines into one run-on sentence")
	}
}

// sentenceEnds are the characters a doc comment's first paragraph may end
// with.
const sentenceEnds = ".!?:"

// runsOn reports whether a paragraph joins two sentences at a line break,
// which godoc and pkgsite render as one run-on sentence: a line that does
// not end in punctuation is followed by one that starts a sentence, with a
// label such as TODO: or NOTE:, or with an ordinary capitalized word (see
// capitalizedWord) that is neither one of the package's proper nouns (see
// properNouns) nor a name the package declares. A sentence that only wraps
// onto the next line is not a run-on.
func runsOn(scope *types.Scope, nouns map[string]bool, paragraph string) bool {
	lines := strings.Split(paragraph, "\n")
	for index, line := range lines[1:] {
		end, _ := utf8.DecodeLastRuneInString(lines[index])
		if strings.ContainsRune(sentenceEnds+";,", end) {
			continue
		}
		word, _, _ := strings.Cut(line, space)
		initial, _ := utf8.DecodeRuneInString(word)
		label := unicode.IsUpper(initial) && strings.HasSuffix(word, ":")
		bare := strings.TrimRightFunc(word, unicode.IsPunct)
		if label || capitalizedWord(bare) && !nouns[bare] && scope.Lookup(bare) == nil {
			return true
		}
	}
	return false
}

func startsWith(paragraph, name string) bool {
	words := strings.Fields(paragraph)
	for _, article := range []string{"A", "An", "The"} {
		if words[0] == article && len(words) > 1 {
			words = words[1:]
			break
		}
	}
	text := strings.Join(words, space)
	rest, ok := strings.CutPrefix(text, name)
	if !ok {
		return false
	}
	first, _ := utf8.DecodeRuneInString(rest)
	return rest == "" || !unicode.IsLetter(first) && !unicode.IsDigit(first)
}

// docSentenceHow explains what doc-comment-sentence flags.
const docSentenceHow = "Checks the doc comments of exported declarations in non-test, non-generated files, and package comments. " +
	"The first word, after an optional A, An or The, must be the declared name (package comments: \"Package <name>\", " +
	"except in package main): Code Review Comments asks that comments \"begin with the name of the thing being " +
	"described\", which also catches a doc naming the wrong identifier and one that is only a maintainer's note. " +
	"A first paragraph that does not end with '.', '!', '?' or ':' is flagged when it runs two sentences together: " +
	"Code Review Comments asks for full sentences because \"this approach makes them format well when extracted into " +
	"godoc documentation\", and godoc joins a paragraph's lines, so a line without a period followed by a line that " +
	"starts a sentence renders as one run-on sentence. A line starts a sentence with a capitalized label such as TODO: " +
	"or NOTE:, or with an ordinary capitalized word (no other capital or digit after the first letter, so not an " +
	"initialism or identifier) that the package's comments and string literals never capitalize after a lower-case " +
	"word (a proper noun) and that is not a name declared in the package. A paragraph that lacks only its final " +
	"period, on one line or wrapped over several, is not flagged: it formats the same either way. " +
	"Docs of parenthesized groups with several specs are not checked, nor are comments on the specs of a const " +
	"or var group with several specs: go/doc documents such a group as a whole and shows those comments as " +
	"source. Types in a group are documented one by one, so their own doc comments are checked."

// docRules describes the rules about doc comments.
func docRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: idDocSentence, Source: sourceReview, Class: rule.Style, Family: "docs", Summary: "doc comments are full sentences that begin with the name being documented"}.
				Mirroring(rule.Check(rule.Revive, "exported"), rule.Whole("golint")),
			how: docSentenceHow,
			run: checkDocSentences,
		},
	}
}
