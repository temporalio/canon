package guardedinside

import "sync"

type component struct {
	mu struct {
		sync.Mutex
		model int
	}
	count int
	name  string
	inner struct{ x int }
}

func (c *component) good() {
	c.count = 1
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mu.model = 2
}

func (c *component) bad() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++     // want "count is written under c.mu's lock; move it inside mu"
	c.inner.x = 3 // want "inner is written under c.mu's lock; move it inside mu"
	c.mu.Lock()
	c.mu.Unlock()
}

func (c *component) other(d *component) {
	d.mu.Lock()
	defer d.mu.Unlock()
	c.name = "x"
	d.name = "y"
}

func (*component) anonymous() {}

type plain struct{ count int }

func (p *plain) set() { p.count = 1 }

func free() {}
