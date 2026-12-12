package gostatement

func f(work []func()) {
	for _, w := range work {
		go w() // want "go statement in a loop starts unbounded goroutines; submit the work to a bounded goroutine pool"
	}
}
