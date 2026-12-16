package style

import (
	"go/ast"
	"go/build/constraint"
	"strings"
	"unicode"

	"github.com/temporalio/canon/internal/buildsyntax"
)

func matchesPlacementStem(file *ast.File, filename, stem string) bool {
	return filename == stem+".go" || hasPlacementSuffix(file, filename, stem)
}

func hasPlacementSuffix(file *ast.File, filename, stem string) bool {
	suffix, ok := strings.CutPrefix(strings.TrimSuffix(filename, ".go"), stem+"_")
	return ok && (buildsyntax.HasPlatformSuffix(suffix) || fileBuildTags(file)[suffix])
}

func unsuffixedFileStem(file *ast.File, filename string) string {
	stem := strings.TrimSuffix(strings.TrimSuffix(filename, ".go"), "_test")
	tags := fileBuildTags(file)
	for i, ch := range stem {
		if ch == '_' && i > 0 {
			suffix := stem[i+1:]
			if buildsyntax.HasPlatformSuffix(suffix) || tags[suffix] {
				return stem[:i]
			}
		}
	}
	return stem
}

func fileBuildTags(file *ast.File) map[string]bool {
	expr, err := constraint.Parse(fileBuildLine(file))
	if err != nil {
		return nil
	}
	tags := make(map[string]bool)
	// Eval visits all tags, including negated tags and both operands.
	expr.Eval(func(tag string) bool {
		tags[tag] = true
		return false
	})
	return tags
}

func typeFileStem(name string) string {
	letters := []rune(name)
	var stem strings.Builder
	for i, letter := range letters {
		if i > 0 && unicode.IsUpper(letter) {
			previous := letters[i-1]
			endsAcronym := unicode.IsUpper(previous) && i+1 < len(letters) && unicode.IsLower(letters[i+1])
			if unicode.IsLower(previous) || unicode.IsDigit(previous) || endsAcronym {
				stem.WriteByte('_')
			}
		}
		stem.WriteRune(unicode.ToLower(letter))
	}
	return stem.String()
}

func fileBuildLine(file *ast.File) string {
	for _, group := range file.Comments {
		if group.Pos() >= file.Package {
			break
		}
		for _, comment := range group.List {
			if constraint.IsGoBuild(comment.Text) {
				return comment.Text
			}
		}
	}
	return ""
}
