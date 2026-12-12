//go:build go1.23

package benchmarks_old

import "testing"

func BenchmarkSetup(b *testing.B) {
	data := make([]int, 10)
	for i := 0; i < b.N; i++ { // want `benchmark loop follows setup without b.ResetTimer\(\)`
		_ = data
	}
}

func BenchmarkReset(b *testing.B) {
	data := 1
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = data
	}
}

func BenchmarkNoSetup(b *testing.B) {
	for i := 0; i < b.N; i++ {
	}
}

func BenchmarkForever(b *testing.B) {
	x := 1
	_ = x
	for {
		break
	}
}

func BenchmarkOtherBound(b *testing.B) {
	n := 3
	var other struct{ N int }
	for i := 0; i < n+other.N; i++ {
	}
}

func BenchmarkUnnamed(*testing.B) {}
