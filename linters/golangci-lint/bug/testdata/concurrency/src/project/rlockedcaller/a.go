package rlockedcaller

import "sync"

type c struct {
	mu struct {
		sync.RWMutex
		v int
	}
}

func (x *c) updateLocked()    { x.mu.v = 1 }
func (x *c) viewRLocked() int { return x.mu.v }

func (x *c) a() int {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return x.viewRLocked()
}

func (x *c) b() int {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.viewRLocked()
}

func (x *c) cLocked() int  { return x.viewRLocked() }
func (x *c) dRLocked() int { return x.viewRLocked() }

func (x *c) e() int {
	return x.viewRLocked() // want "viewRLocked is called without holding a lock"
}

func (x *c) f() { x.updateLocked() }

type embedded struct {
	sync.RWMutex
	v int
}

func (e *embedded) getRLocked() int { return e.v }

func (e *embedded) get() int {
	e.RLock()
	defer e.RUnlock()
	return e.getRLocked()
}

func (e *embedded) getWrite() int {
	e.Lock()
	defer e.Unlock()
	return e.getRLocked()
}

func (e *embedded) getUnlocked() int {
	return e.getRLocked() // want "getRLocked is called without holding a lock"
}

// rLock takes the read lock for its callers.
func (e *embedded) rLock() { e.RLock() }

func (e *embedded) getThroughHelper() int {
	e.rLock()
	defer e.RUnlock()
	return e.getRLocked()
}

// table holds no mutex: its RLocked suffix asks for no lock a caller holds.
type table struct{ rows []int }

func (t *table) rowsRLocked() []int { return t.rows }

func rows(t *table) []int { return t.rowsRLocked() }

func register(func() int) {}

// callback hands viewRLocked off: the code that runs it holds the lock.
func (x *c) callback() {
	register(func() int { return x.viewRLocked() })
}

// inPlace runs the literal itself, without the lock.
func (x *c) inPlace() int {
	return func() int { return x.viewRLocked() }() // want "viewRLocked is called without holding a lock"
}
