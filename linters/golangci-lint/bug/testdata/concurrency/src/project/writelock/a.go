package writelock

import "sync"

type c struct {
	mu struct {
		sync.RWMutex
		v int
		m map[string]int
		p *int
	}
}

func (x *c) set() {
	x.mu.v = 1 // want "set writes x.mu.v without the write lock on x.mu"
}

func (x *c) setRLocked() {
	x.mu.v = 1 // want "setRLocked writes x.mu.v without the write lock on x.mu"
}

func (x *c) setLocked() { x.mu.v = 1 }

func (x *c) setWithLock() {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.mu.v = 1
	x.mu.v = 2
}

func (x *c) setWithRLock() {
	x.mu.RLock()
	defer x.mu.RUnlock()
	x.mu.v = 1 // want "setWithRLock writes x.mu.v without the write lock on x.mu"
	x.mu.v++
}

func (x *c) read() int { return x.mu.v }

func (x *c) setIndex() {
	x.mu.m["a"] = 1 // want "setIndex writes x.mu.m without the write lock"
}

func (x *c) setStar() {
	*x.mu.p = 1 // want "setStar writes x.mu.p without the write lock"
}

func (x *c) address() *int {
	return &x.mu.v // want "address writes x.mu.v without the write lock"
}

func (x *c) negate() int { return -x.mu.v }

func NewC() *c {
	x := &c{}
	x.mu.v = 1
	return x
}

func newC() *c {
	x := &c{}
	x.mu.v = 1
	return x
}

func New() *c {
	x := &c{}
	x.mu.v = 1
	return x
}

func newsFeed(x *c) {
	x.mu.v = 1 // want "newsFeed writes x.mu.v without the write lock on x.mu"
}
