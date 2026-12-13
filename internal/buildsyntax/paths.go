package buildsyntax

import (
	"strings"
)

// Strings the rules take apart paths and source with.
const slash = "/"

// File names and suffixes the rules look for.
const goSuffix = ".go"

const testSuffix = "_test.go"

// HasPathPrefix reports whether path is prefix or below it.
func HasPathPrefix(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+slash)
}
