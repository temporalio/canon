package norelock

import "sync"

type c struct {
	mu struct {
		sync.Mutex
		v int
	}
}

func (x *c) fixLocked() {
	x.mu.Lock()   // want "fixLocked must not call x.mu.Lock: its caller holds the lock"
	x.mu.Unlock() // want "fixLocked must not call x.mu.Unlock: its caller holds the lock"
}

func (x *c) otherLocked(y *c) {
	y.mu.Lock()
	defer y.mu.Unlock()
	x.mu.v = y.mu.v
}

func (x *c) plain() {
	x.mu.Lock()
	defer x.mu.Unlock()
}

func freeLocked(y *c) {
	y.mu.Lock()
	defer y.mu.Unlock()
}

func (*c) anonLocked() {}
