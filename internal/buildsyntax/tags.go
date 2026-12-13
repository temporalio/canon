package buildsyntax

import (
	"slices"
)

// importsAny returns the first import path at or below one of the
// prefixes, or "".
func (p Parsed) ImportsAny(prefixes []string) string {
	for _, imported := range p.importPaths() {
		if slices.ContainsFunc(prefixes, func(prefix string) bool { return HasPathPrefix(imported, prefix) }) {
			return imported
		}
	}
	return ""
}
