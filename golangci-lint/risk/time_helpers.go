package risk

import (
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
