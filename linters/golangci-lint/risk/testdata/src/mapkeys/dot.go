package mapkeys

import (
	. "maps"
	"slices"
)

func dotImports(m map[string]int) []string {
	return slices.Sorted(Keys(m))
}

func unsortedDotImport(m map[string]int) []string {
	return slices.Collect(Keys(m)) // want "maps.Keys iterates in unspecified order"
}
