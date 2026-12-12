package lockedcallerglobal

import "sync"

// registry is guarded by a package-level mutex.
var registry struct {
	sync.Mutex
	names []string
}

func addLocked(name string) { registry.names = append(registry.names, name) }

func add(name string) {
	addLocked(name) // want "addLocked is called without holding the write lock"
}

func addGuarded(name string) {
	registry.Lock()
	defer registry.Unlock()
	addLocked(name)
}
