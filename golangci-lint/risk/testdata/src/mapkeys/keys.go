package mapkeys

import (
	"cmp"
	"iter"
	stdmaps "maps"
	"slices"
)

func rangeKeys(m map[string]int) int {
	count := 0
	for range stdmaps.Keys(m) { // want "maps.Keys iterates in unspecified order"
		count++
	}
	return count
}

func collectKeys(m map[string]int) []string {
	return slices.Collect(stdmaps.Keys(m)) // want "maps.Keys iterates in unspecified order"
}

func sortAfterCollect(m map[string]int) []string {
	keys := slices.Collect(stdmaps.Keys(m)) // want "maps.Keys iterates in unspecified order"
	slices.Sort(keys)
	return keys
}

func passKeys(m map[string]int, consume func(iter.Seq[string])) {
	consume(stdmaps.Keys(m)) // want "maps.Keys iterates in unspecified order"
}

var keyIterator = stdmaps.Keys[map[string]int] // want "maps.Keys iterates in unspecified order"

func sortedKeys(m map[string]int) []string {
	return slices.Sorted(stdmaps.Keys(m))
}

func sortedKeysFunc(m map[string]int) []string {
	return slices.SortedFunc(stdmaps.Keys(m), cmp.Compare[string])
}

func sortedKeysStable(m map[string]int) []string {
	return (slices.SortedStableFunc[string])((stdmaps.Keys[map[string]int, string, int](m)), cmp.Compare[string])
}

func sortThroughAlias(m map[string]int) []string {
	sort := slices.Sorted[string]
	return sort(stdmaps.Keys(m)) // want "maps.Keys iterates in unspecified order"
}

func values(m map[string]int) []int {
	return slices.Collect(stdmaps.Values(m))
}

type keySource struct{}

func (keySource) Keys() []string { return nil }

func otherKeys(source keySource) []string {
	return source.Keys()
}
