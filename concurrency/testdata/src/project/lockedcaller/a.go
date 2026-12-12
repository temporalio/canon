package lockedcaller

import "sync"

type c struct {
	mu struct {
		sync.RWMutex
		v int
	}
}

func (x *c) updateLocked()    { x.mu.v = 1 }
func (x *c) viewRLocked() int { return x.mu.v }

func (x *c) good() {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.updateLocked()
}

func (x *c) bad() {
	x.updateLocked() // want "updateLocked is called without holding the write lock"
}

func (x *c) chainLocked() { x.updateLocked() }

func (x *c) readOnly() {
	x.mu.RLock()
	defer x.mu.RUnlock()
	x.updateLocked() // want "updateLocked is called without holding the write lock"
}

func (x *c) reads() int { return x.viewRLocked() }

func (x *c) other() { func() {}() }

// embedded holds its mutex directly, as much code outside the component convention does.
type embedded struct {
	sync.Mutex
	v int
}

func (e *embedded) setLocked() { e.v = 1 }

func (e *embedded) set() {
	e.Lock()
	defer e.Unlock()
	e.setLocked()
}

type named struct {
	lock sync.RWMutex
	v    int
}

func (n *named) setLocked() { n.v = 1 }

func (n *named) set() {
	n.lock.Lock()
	defer n.lock.Unlock()
	n.setLocked()
}

func (n *named) read() {
	n.lock.RLock()
	defer n.lock.RUnlock()
	n.setLocked() // want "setLocked is called without holding the write lock"
}

func (n *named) unlocked() {
	n.lock.Unlock()
	n.setLocked() // want "setLocked is called without holding the write lock"
}

func withLocker(l sync.Locker, n *named) {
	l.Lock()
	defer l.Unlock()
	n.setLocked()
}

// mutex has its own Lock method, not sync's.
type mutex struct{}

func (mutex) Lock() {}

func custom(m mutex, n *named) {
	m.Lock()
	n.setLocked() // want "setLocked is called without holding the write lock"
}

// state reports whether a lock is held: IsLocked is a predicate, not a
// function that needs the lock.
type state struct{}

func (state) IsLocked() bool  { return false }
func (state) isLocked() bool  { return false }
func (state) Locked() bool    { return false }
func (state) IsRLocked() bool { return false }

func query(s state) bool {
	return s.IsLocked() || s.isLocked() || s.Locked() || s.IsRLocked()
}

// history guards its past with a mutex.
type history struct {
	mu struct {
		sync.Mutex
		was bool
	}
}

func (h *history) wasLocked() bool { return h.mu.was }

func past(h *history) bool {
	return h.wasLocked() // want "wasLocked is called without holding the write lock"
}

// store holds no mutex: txExecuteShardLocked takes a database row lock in
// its own transaction, so there is nothing its callers could hold.
type store struct {
	db    db
	inner inner
}

type db interface{ Exec() error }

type inner struct{ n int }

func (s *store) txExecuteShardLocked(fn func() error) error { return fn() }

func (s *store) create() error { return s.txExecuteShardLocked(func() error { return nil }) }

func freeShardLocked(n int) int { return n }

func free() int { return freeShardLocked(1) }

// locker takes a sync.Locker: its caller holds it.
func lockerLocked(l sync.Locker) {}

func unlocked(l sync.Locker) {
	lockerLocked(l) // want "lockerLocked is called without holding the write lock"
}

// pointing points to a struct holding a mutex, through itself too.
type pointing struct {
	self  *pointing
	guard *embedded
}

func (p *pointing) touchLocked() {}

func touch(p *pointing) {
	p.touchLocked() // want "touchLocked is called without holding the write lock"
}

// cyclic points only to itself and holds no mutex.
type cyclic struct{ next *cyclic }

func (c *cyclic) walkLocked() {}

func walk(c *cyclic) { c.walkLocked() }

// value runs a stored function: its callee is unknown.
func value(f func()) {
	runLocked := f
	runLocked() // want "runLocked is called without holding the write lock"
}

// shard takes its lock through wrappers that record metrics, as
// Temporal's shard context does with wLock and rLock.
type shard struct {
	rwLock sync.RWMutex
	v      int
}

func (s *shard) wLock() {
	defer func() { s.v++ }()
	s.rwLock.Lock()
}

func (s *shard) rLock()   { s.rwLock.RLock() }
func (s *shard) wUnlock() { s.rwLock.Unlock() }

// lockTwice takes the lock through another wrapper.
func (s *shard) lockTwice() { s.wLock() }

// lockThenUnlock releases what it takes: it is no lock helper.
func (s *shard) lockThenUnlock() {
	s.rwLock.Lock()
	s.rwLock.Unlock()
}

// wrapAndRelease releases through a helper what a helper took.
func (s *shard) wrapAndRelease() {
	s.wLock()
	s.wUnlock()
}

func (s *shard) renewLocked() { s.v = 1 }

func (s *shard) update() {
	s.wLock()
	defer s.wUnlock()
	s.renewLocked()
}

func (s *shard) updateThroughChain() {
	s.lockTwice()
	defer s.wUnlock()
	s.renewLocked()
}

func (s *shard) afterBalanced() {
	s.lockThenUnlock()
	s.renewLocked() // want "renewLocked is called without holding the write lock"
}

func (s *shard) afterReleased() {
	s.wrapAndRelease()
	s.renewLocked() // want "renewLocked is called without holding the write lock"
}

func (s *shard) readLockOnly() {
	s.rLock()
	defer s.rwLock.RUnlock()
	s.renewLocked() // want "renewLocked is called without holding the write lock"
}

// keyGenerator holds a callback it calls while its caller holds the lock.
type keyGenerator struct{ renew func() }

type holder struct {
	gen   keyGenerator
	hooks []func()
	slot  *func()
	ch    chan func()
}

func register(func()) {}

// newCallbacks hands renewLocked off as callbacks in every way: the code that
// runs them holds the lock.
func (s *shard) newCallbacks(h *holder) func() {
	register(func() { s.renewLocked() })
	h.gen = keyGenerator{renew: func() { s.renewLocked() }}
	h.hooks = []func(){func() { s.renewLocked() }}
	h.gen.renew = func() { s.renewLocked() }
	h.hooks[0] = func() { s.renewLocked() }
	*h.slot = func() { s.renewLocked() }
	h.ch <- func() { s.renewLocked() }
	h.gen, h.slot = pair()
	return func() { s.renewLocked() }
}

func pair() (keyGenerator, *func()) { return keyGenerator{}, nil }

// runsCallbacks runs literals itself, without the lock.
func (s *shard) runsCallbacks() {
	func() { s.renewLocked() }()        // want "renewLocked is called without holding the write lock"
	defer func() { s.renewLocked() }()  // want "renewLocked is called without holding the write lock"
	local := func() { s.renewLocked() } // want "renewLocked is called without holding the write lock"
	local()
	var later func()
	later = func() { s.renewLocked() } // want "renewLocked is called without holding the write lock"
	later()
	both, _ := func() { s.renewLocked() }, 0 // want "renewLocked is called without holding the write lock"
	both()
}
