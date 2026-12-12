package unguardedoutside

import "sync"

type component struct {
	mu struct {
		sync.Mutex
		count int
		limit int // want "limit is never written after construction; move it outside mu"
		names []string
		cond  *sync.Cond
		news  int
	}
	other struct{ x int }
	a, b  struct{ y int }
}

type wrong struct {
	mu sync.Mutex
}

var total int

func newComponent() *component {
	c := &component{}
	c.mu.limit = 3
	return c
}

func (c *component) inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mu.count++
	total = 2
}

var _ = wrong{}

func newsUpdate(c *component) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mu.news = 1
}
