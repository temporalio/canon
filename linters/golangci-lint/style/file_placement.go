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
	return ok && suffix != "" && (buildsyntax.HasPlatformSuffix(suffix) || fileBuildLine(file) != "")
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
