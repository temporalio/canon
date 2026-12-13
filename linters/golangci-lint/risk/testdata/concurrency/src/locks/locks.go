package locks

import (
	"context"
	"os/exec"
	"sync"
	"time"
)

type store struct {
	mu   sync.Mutex
	rw   sync.RWMutex
	wg   sync.WaitGroup
	cond *sync.Cond
	ch   chan int
}

func (s *store) blocking(ctx context.Context) {
	s.mu.Lock()
	s.ch <- 1     // want `channel send while holding s.mu`
	<-s.ch        // want `channel receive while holding s.mu`
	time.Sleep(1) // want `time.Sleep while holding s.mu`
	s.wg.Wait()   // want `\(\*sync.WaitGroup\).Wait while holding s.mu`
	exec.Command("x") // want `os/exec.Command while holding s.mu`
	fetch(ctx)    // want `call taking a context: fetch while holding s.mu`
	s.cond.Wait()
	select { // want `select while holding s.mu`
	case s.ch <- 2:
	}
	select {
	case s.ch <- 3:
		s.ch <- 4 // want `channel send while holding s.mu`
	default:
	}
	go func() { s.ch <- 5 }()
	done := func() { s.ch <- 6 }
	_ = -len(s.ch)
	s.mu.Unlock()
	s.ch <- 7
	done()
}

func (s *store) deferred() {
	s.rw.RLock()
	defer s.rw.RUnlock()
	s.ch <- 8 // want `channel send while holding s.rw`
}

func (s *store) other(t *store) {
	s.mu.Lock()
	t.mu.Unlock()
	s.ch <- 9 // want `channel send while holding s.mu`
	s.mu.Unlock()
	noContext(1)
}

func (s *store) derived(ctx context.Context) {
	s.mu.Lock()
	child, cancel := context.WithCancel(ctx)
	_ = derive(child)
	_, _ = query(child) // want `call taking a context: query while holding s.mu`
	_, _ = count(child)
	notify(child)
	s.mu.Unlock()
	cancel()
}

func fetch(ctx context.Context) error { return nil }

func notify(ctx context.Context) {}

func derive(ctx context.Context) context.Context { return ctx }

func query(ctx context.Context) (int, error) { return 0, nil }

func count(ctx context.Context) (int, bool) { return 0, false }

func noContext(n int) {}
