package time

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode"
)

// words splits an identifier into lower-case words at underscores and case
// changes, keeping acronyms together: "requestTTLSecs" gives "request",
// "ttl", "secs".
func words(name string) []string {
	var result []string
	var current []rune
	runes := []rune(name)
	flush := func() {
		if len(current) > 0 {
			result = append(result, strings.ToLower(string(current)))
			current = nil
		}
	}
	for i, r := range runes {
		if r == '_' {
			flush()
			continue
		}
		if unicode.IsUpper(r) && i > 0 && startsWord(runes, i) {
			flush()
		}
		current = append(current, r)
	}
	flush()
	return result
}

// startsWord reports whether the upper-case rune at i starts a new word: it
// follows a lower-case letter or digit, or it ends an acronym that a
// lower-case letter continues.
func startsWord(runes []rune, i int) bool {
	previous := runes[i-1]
	if !unicode.IsUpper(previous) && previous != '_' {
		return true
	}
	return i+1 < len(runes) && unicode.IsLower(runes[i+1])
}

const blankName = "_"

// typeName returns the name of t's named type, looking through one pointer.
// It returns "" for unnamed types.
func typeName(t types.Type) string {
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}
	if named, ok := types.Unalias(t).(*types.Named); ok {
		return named.Obj().Name()
	}
	return ""
}

// isBlank reports whether expr is the blank identifier.
func isBlank(expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == blankName
}

// isIdent reports whether expr is the identifier name.
func isIdent(expr ast.Expr, name string) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == name
}
