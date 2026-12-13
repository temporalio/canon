package suffixearned

import "sync"

type c struct {
	mu struct {
		sync.Mutex
		v int
	}
}

func (x *c) emptyLocked() {} // want "emptyLocked has a lock suffix but touches no field inside mu"

func (x *c) readRLocked() int { return x.mu.v }

func (x *c) delegateLocked() { x.emptyLocked() }

func (x *c) plain() {}

// embedded keeps its guarded fields beside the mutex.
type embedded struct {
	sync.Mutex
	timer int
}

func (e *embedded) pauseLocked() { e.timer = 1 }

// onlyMutexLocked touches nothing but the mutex itself.
func (e *embedded) onlyMutexLocked() { _ = &e.Mutex } // want "onlyMutexLocked has a lock suffix but touches no field inside mu"

// sibling names its mutex mu, beside the fields it guards.
type sibling struct {
	mu    sync.Mutex
	ready map[string]int
}

func (s *sibling) resetLocked() { s.ready = nil }

// grouped follows the mu convention: only fields inside mu are guarded.
type grouped struct {
	mu struct {
		sync.Mutex
		v int
	}
	name string
}

func (g *grouped) nameLocked() string { return g.name } // want "nameLocked has a lock suffix but touches no field inside mu"

// plainStruct holds no mutex.
type plainStruct struct{ v int }

func (p *plainStruct) valueLocked() int { return p.v } // want "valueLocked has a lock suffix but touches no field inside mu"

func usesPredicateLocked(s state) bool { return s.IsLocked() } // want "usesPredicateLocked has a lock suffix but touches no field inside mu"

type state struct{}

func (state) IsLocked() bool { return false }

func pkgLocked() int { return len(pkgName) } // want "pkgLocked has a lock suffix but touches no field inside mu"

var pkgName = "x"
