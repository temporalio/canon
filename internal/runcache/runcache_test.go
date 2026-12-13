package runcache_test

import (
	"go/token"
	"runtime"
	"sync"
	"testing"

	"go.temporal.io/testx/parallelsuite"
	"time"

	"github.com/temporalio/canon/internal/runcache"
)

type runcacheSuite struct {
	parallelsuite.Suite[*runcacheSuite]
}

func TestRuncache(t *testing.T) {
	parallelsuite.Run(t, &runcacheSuite{})
}

func (s *runcacheSuite) TestPerRun() {
	t := s.T()
	made := 0
	cache := runcache.New(func() *int { made++; value := made; return &value })
	first, second := token.NewFileSet(), token.NewFileSet()
	if got := *cache.Get(first); got != 1 {
		t.Errorf("first run's value = %d, want 1", got)
	}
	if got := *cache.Get(first); got != 1 {
		t.Errorf("first run's value again = %d, want 1", got)
	}
	if got := *cache.Get(second); got != 2 {
		t.Errorf("second run's value = %d, want 2", got)
	}
	runtime.KeepAlive(first)
	runtime.KeepAlive(second)
}

func (s *runcacheSuite) TestPerRunConcurrent() {
	t := s.T()
	var mu sync.Mutex
	made := 0
	cache := runcache.New(func() *int { mu.Lock(); defer mu.Unlock(); made++; return new(int) })
	fset := token.NewFileSet()
	var wg sync.WaitGroup
	values := make([]*int, 8)
	for i := range values {
		wg.Go(func() { values[i] = cache.Get(fset) })
	}
	wg.Wait()
	for _, value := range values {
		if value != values[0] {
			t.Errorf("concurrent Gets returned different values")
		}
	}
	if made != 1 {
		t.Errorf("made %d values, want 1", made)
	}
}

func (s *runcacheSuite) TestPerRunForgets() {
	t := s.T()
	cache := runcache.New(func() *int { return new(int) })
	cache.Get(token.NewFileSet())
	deadline := time.Now().Add(10 * time.Second)
	for cache.Len() > 0 {
		if time.Now().After(deadline) {
			t.Fatalf("the value of a run whose FileSet is garbage was kept")
		}
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
}
