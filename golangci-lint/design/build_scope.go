package design

import (
	"path/filepath"
	"strings"
)

const testBuildTag = "test_dep"

// baseName returns a file name without its directory or .go extension.
func baseName(name string) string {
	return strings.TrimSuffix(filepath.Base(name), ".go")
}
