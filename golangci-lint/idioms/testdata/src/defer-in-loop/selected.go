package deferloop

import (
	"os"
	"sync"
)

type manager struct{}

func (*manager) Start() {}

func (*manager) Stop() {}

func stop(*manager, int) {}

// Releasing what the iteration selects from outside the loop lives until
// the function returns by design.
func selected(managers []*manager, names []string, mu *sync.Mutex) {
	for i := range managers {
		managers[i].Start()
		defer managers[i].Stop()
	}
	for _, m := range managers {
		defer m.Stop()
		defer func() {
			count := 1
			stop(m, count)
		}()
	}
	for i := 0; i < len(managers); i++ {
		defer stop(managers[i], i)
	}
	for _, name := range names {
		f, _ := os.Open(name)
		defer f.Close() // want "defer inside a loop"
	}
	for i := range managers {
		local := managers[i]
		defer stop(local, i) // want "defer inside a loop"
	}
	for range managers {
		mu.Lock()
		defer mu.Unlock() // want "defer inside a loop"
	}
	var i int
	for i = 0; i < 3; i++ {
		defer stop(managers[i], i) // want "defer inside a loop"
	}
	for range 3 {
		defer stop(nil, len(names)) // want "defer inside a loop"
	}
	for _, m := range managers {
		for range names {
			defer m.Stop() // want "defer inside a loop"
		}
	}
}
