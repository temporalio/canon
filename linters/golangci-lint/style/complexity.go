package style

import (
	"fmt"
	"go/ast"
	"go/scanner"
	"go/token"
	"math"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/setting"
	"github.com/temporalio/canon/internal/syntax"
)

// The weighting, as in moshez/stolid: a line costs
// complexityFactor raised to its nesting, and indentWidth columns of
// indentation make one level. A tab counts as indentWidth columns.
const complexityFactor = 1.3

const indentWidth = 4

const commentWeight = 1

const literalName = "func literal"

const idiomsLineComment = "//"

const blockComment = "/*"

const closersOnly = "})], ;"

// lineCost is the weight of one line of a function body.
type lineCost struct {
	line     int
	weight   float64
	indent   int
	brackets int
}

// bracketDepths maps each line of a file to the deepest stack of brackets
// opened on that line. Brackets opened on earlier lines do not count, and
// closing them on this line is tolerated.
func bracketDepths(fset *token.FileSet, content []byte) map[int]int {
	depths := map[int]int{}
	file := fset.AddFile("", -1, len(content))
	var lexer scanner.Scanner
	lexer.Init(file, content, nil, 0)
	line, open := 0, 0
	for {
		pos, tok, _ := lexer.Scan()
		if tok == token.EOF {
			return depths
		}
		if current := file.Line(pos); current != line {
			line, open = current, 0
		}
		if tok == token.LPAREN || tok == token.LBRACK || tok == token.LBRACE {
			open++
			depths[line] = max(depths[line], open)
		} else if tok == token.RPAREN || tok == token.RBRACK || tok == token.RBRACE {
			open = max(open-1, 0)
		}
	}
}

// columns measures leading whitespace, counting a tab as indentWidth.
func columns(whitespace string) int {
	return len(whitespace) + strings.Count(whitespace, "\t")*(indentWidth-1)
}

// leading returns the line's leading whitespace and the rest of it.
func leading(text string) (string, string) {
	rest := strings.TrimLeft(text, " \t")
	return text[:len(text)-len(rest)], rest
}

// cost weighs one line. Blank lines and lines that only close brackets are
// free, comment-only lines cost one, and other lines cost complexityFactor
// raised to their indentation past baseline plus their bracket depth beyond
// the first bracket.
func cost(number int, text string, baseline, brackets int) lineCost {
	whitespace, rest := leading(text)
	trimmed := strings.Trim(rest, closersOnly)
	switch {
	case trimmed == "" || strings.TrimSpace(trimmed) == "":
		return lineCost{line: number, brackets: brackets}
	case strings.HasPrefix(rest, idiomsLineComment) || strings.HasPrefix(rest, blockComment):
		return lineCost{line: number, weight: commentWeight, brackets: brackets}
	}
	indent := max(0, (columns(whitespace)-baseline)/indentWidth)
	nesting := indent + max(0, brackets-1)
	return lineCost{
		line:     number,
		weight:   math.Pow(complexityFactor, float64(nesting)),
		indent:   indent,
		brackets: brackets,
	}
}

// bodyCosts weighs every line from the first statement of body to the end
// of its last statement.
func bodyCosts(fset *token.FileSet, body *ast.BlockStmt, lines []string, depths map[int]int) []lineCost {
	first := fset.Position(body.List[0].Pos()).Line
	last := fset.Position(body.List[len(body.List)-1].End()).Line
	baseline, _ := leading(lines[first-1])
	costs := make([]lineCost, 0, last-first+1)
	for number := first; number <= last; number++ {
		costs = append(costs, cost(number, lines[number-1], columns(baseline), depths[number]))
	}
	return costs
}

// checkBody reports a function whose weighted length exceeds the budget.
func checkBody(pass *analysis.Pass, at ast.Node, name string, body *ast.BlockStmt, lines []string, depths map[int]int, budget float64) {
	if body == nil || len(body.List) == 0 {
		return
	}
	costs := bodyCosts(pass.Fset, body, lines, depths)
	total, heaviest := 0.0, costs[0]
	for _, line := range costs {
		total += line.weight
		if line.weight > heaviest.weight {
			heaviest = line
		}
	}
	if total > budget {
		pass.Reportf(at.Pos(), "function %s has weighted length %.1f (limit %g); heaviest line %d weighs %.1f (indent depth %d, bracket depth %d)",
			name, total, budget, heaviest.line, heaviest.weight, heaviest.indent, heaviest.brackets)
	}
}

// checkFile reports the functions in one file that exceed the budget.
func checkFile(pass *analysis.Pass, file *ast.File, budget float64) error {
	name := pass.Fset.File(file.Pos()).Name()
	content, err := pass.ReadFile(name)
	if err != nil {
		return fmt.Errorf("%s: reading %s: %w", complexityID, name, err)
	}
	lines := strings.Split(string(content), "\n")
	depths := bracketDepths(token.NewFileSet(), content)
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncDecl:
			checkBody(pass, node.Name, node.Name.Name, node.Body, lines, depths, budget)
		case *ast.FuncLit:
			checkBody(pass, node, literalName, node.Body, lines, depths, budget)
		}
		return true
	})
	return nil
}

func newComplexity() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(complexityID),
		Doc:  syntax.Cite(complexityDoc, catalog(), complexityID),
	}
	settings := setting.PlainFlags(analyzer, complexitySettings{Budget: defaultBudget}, nil)
	analyzer.Run = func(pass *analysis.Pass) (any, error) {
		limits, err := settings.Get()
		if err != nil {
			return nil, err
		}
		for _, file := range pass.Files {
			if ast.IsGenerated(file) {
				continue
			}
			if err := checkFile(pass, file, limits.Budget); err != nil {
				return nil, err
			}
		}
		return nil, nil
	}
	return analyzer
}
