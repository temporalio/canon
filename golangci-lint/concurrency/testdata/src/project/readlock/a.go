package readlock

import "sync"

type c struct {
	mu struct {
		sync.RWMutex
		v int
	}
}

func (x *c) read() int {
	return x.mu.v + x.mu.v // want "read reads x.mu.v without locking x.mu"
}

func (x *c) readLocked() int  { return x.mu.v }
func (x *c) readRLocked() int { return x.mu.v }

func (x *c) locked() int {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return x.mu.v
}

func (x *c) writeOnly() {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.mu.v = 1
}

func (x *c) lockedOther(y *c) int {
	y.mu.RLock()
	defer y.mu.RUnlock()
	return y.mu.v + x.mu.v // want "lockedOther reads x.mu.v without locking x.mu"
}

func newReader(x *c) int {
	return x.mu.v
}

func newsReader(x *c) int {
	return x.mu.v // want "newsReader reads x.mu.v without locking x.mu"
}

// probe has a named mutex: TryLock is the mutex's method, not a field it
// guards.
type probe struct {
	mu sync.Mutex
}

func held(p *probe) bool {
	if p.mu.TryLock() {
		p.mu.Unlock()
		return false
	}
	return true
}
