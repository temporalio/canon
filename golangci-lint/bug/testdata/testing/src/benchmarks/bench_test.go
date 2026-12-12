package benchmarks

import "testing"

func BenchmarkCounting(b *testing.B) {
	for i := 0; i < b.N; i++ { // want "b.N can be modernized using b.Loop\\(\\)"
	}
}

func BenchmarkLoop(b *testing.B) {
	for b.Loop() {
	}
}
