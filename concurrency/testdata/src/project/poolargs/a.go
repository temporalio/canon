package poolargs

import "example.com/goro"

const name = "worker_pool"

func other(a, b, c int) {}

func short() {}

func f(n int, s string, m any) {
	goro.NewPool(4, name, m)
	goro.NewPool(0, name, m)  // want "pool concurrency must be at least 1"
	goro.NewPool(n, s, m)     // want "pool name must be a constant"
	goro.NewPool(4, "x", nil) // want "pool needs a metrics handler, not nil"
	other(1, 2, 3)
	fn := func(int, string, any) {}
	fn(1, "a", nil)
	short()
}
