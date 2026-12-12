package build

import (
	"path/filepath"
	"strings"
)

// The suffixes and tags that mark test code.
const testFileSuffix = "_test.go"

const testBuildTag = "test_dep"

// baseName returns a file name without its directory or .go extension.
func baseName(name string) string {
	return strings.TrimSuffix(filepath.Base(name), ".go")
}
