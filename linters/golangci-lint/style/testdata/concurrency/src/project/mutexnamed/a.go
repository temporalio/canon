package mutexnamed

import "sync"

type s struct {
	mu          sync.Mutex   // want "mutex field mu must be embedded"
	lock, other sync.RWMutex // want "mutex field lock must be embedded" "mutex field other must be embedded"
	ptr         *sync.Mutex  // want "mutex field ptr must be embedded"
	wg          sync.WaitGroup
	guarded     struct {
		sync.Mutex
		n int
	}
}

var _ = s{}
