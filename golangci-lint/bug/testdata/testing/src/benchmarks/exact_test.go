//go:build go1.24

package benchmarks

import "testing"

func BenchmarkExact(b *testing.B) {
	data := 1
	for i := 0; i < b.N; i++ { // want "b.N can be modernized using b.Loop\\(\\)"
		_ = data
	}
}
