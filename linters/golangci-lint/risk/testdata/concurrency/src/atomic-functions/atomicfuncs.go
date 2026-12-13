package atomicfuncs

import "sync/atomic"

type counter struct {
	n int64
	v atomic.Int64
}

func (c *counter) inc() {
	atomic.AddInt64(&c.n, 1) // want "atomic.AddInt64 on a plain value"
	c.v.Add(1)
	_ = atomic.LoadInt64(&c.n) // want "atomic.LoadInt64 on a plain value"
	other()
	func() {}()
	_ = len("x")
}

func other() {}
