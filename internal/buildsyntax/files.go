package buildsyntax

import (
	"go/ast"
	"go/build/constraint"
	"go/token"
	"strconv"
	"strings"
)

// IsGoFile reports whether the path is a Go source file.
func IsGoFile(name string) bool {
	return strings.HasSuffix(name, goSuffix)
}

// IsGoTest reports whether the path is a Go test file.
func IsGoTest(name string) bool {
	return strings.HasSuffix(name, testSuffix)
}

// Parsed is one parsed Go file.
type Parsed struct {
	name string
	File *ast.File
	fset *token.FileSet
}

// buildConstraint returns the constraint the go command applies to the
// file, or nil. As in go/build, a //go:build line among the comments before
// the package clause controls; without one, every // +build line in the
// leading run of // comments that a blank line separates from the rest of
// the file applies, and the lines are ANDed.
func (p Parsed) BuildConstraint() constraint.Expr {
	type plusLine struct {
		line int
		expr constraint.Expr
	}
	var plus []plusLine
	end := p.fset.Position(p.File.Package).Line
	commented := map[int]bool{}
	leading := true
	for _, group := range p.File.Comments {
		if group.Pos() > p.File.Package {
			break
		}
		for _, comment := range group.List {
			if constraint.IsGoBuild(comment.Text) {
				expr, err := constraint.Parse(comment.Text)
				if err != nil {
					return nil
				}
				return expr
			}
			if !leading {
				continue
			}
			line := p.fset.Position(comment.Slash).Line
			if strings.HasPrefix(comment.Text, "/*") {
				end, leading = line, false
				continue
			}
			commented[line] = true
			if constraint.IsPlusBuild(comment.Text) {
				if expr, err := constraint.Parse(comment.Text); err == nil {
					plus = append(plus, plusLine{line: line, expr: expr})
				}
			}
		}
	}
	blank := end - 1
	for blank > 0 && commented[blank] {
		blank--
	}
	var combined constraint.Expr
	for _, entry := range plus {
		switch {
		case entry.line > blank:
		case combined == nil:
			combined = entry.expr
		default:
			combined = &constraint.AndExpr{X: combined, Y: entry.expr}
		}
	}
	return combined
}

// importPaths returns the file's import paths.
func (p Parsed) importPaths() []string {
	paths := make([]string, len(p.File.Imports))
	for index, spec := range p.File.Imports {
		paths[index] = Unquote(spec.Path.Value)
	}
	return paths
}

// Unquote returns a quoted import path without its quotes.
func Unquote(field string) string {
	if unquoted, err := strconv.Unquote(field); err == nil {
		return unquoted
	}
	return field
}
