package mapkeys

import (
	"maps"
	"testing"
)

func TestKeys(t *testing.T) {
	for key := range maps.Keys(map[string]int{"a": 1}) {
		if key != "a" {
			t.Fatalf("unexpected key %q", key)
		}
	}
}
