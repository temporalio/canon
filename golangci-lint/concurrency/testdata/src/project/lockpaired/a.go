package lockpaired

import "sync"

type c struct {
	mu struct {
		sync.RWMutex
		v int
	}
}

func (x *c) good() {
	x.mu.Lock()
	defer x.mu.Unlock()
}

func (x *c) goodR() {
	x.mu.RLock()
	x.mu.RUnlock()
}

func (x *c) bad() {
	x.mu.Lock() // want "x.mu.Lock has no matching Unlock"
}

func (x *c) badR() {
	x.mu.RLock() // want "x.mu.RLock has no matching RUnlock"
	x.mu.Unlock()
}

func (x *c) other(y *c) {
	x.mu.Lock() // want "x.mu.Lock has no matching Unlock"
	y.mu.Unlock()
}

type n struct{ m sync.Mutex }

func (y *n) f() {
	y.m.Lock()
	defer y.m.Unlock()
	var m sync.Mutex
	m.Lock()
	m.Unlock()
}
