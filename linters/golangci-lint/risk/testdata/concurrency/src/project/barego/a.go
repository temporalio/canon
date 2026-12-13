package barego

import (
	"context"

	"golang.org/x/sync/semaphore"
)

func f() {
	// A goroutine started once, such as a component's run loop, is bounded.
	go f()
	work := []int{1, 2}
	for range len(work) {
		go f() // want "go statement in a loop starts unbounded goroutines; submit the work to a bounded goroutine pool"
	}
	for i := 0; i < len(work); i++ {
		go f() // want "go statement in a loop starts unbounded goroutines"
	}
	for i := 0; i != 3; i++ {
		go f() // want "go statement in a loop starts unbounded goroutines"
	}
	for {
		go f() // want "go statement in a loop starts unbounded goroutines"
		break
	}
	for _, item := range []int{1, 2} {
		go func() { _ = item }() // want "go statement in a loop starts unbounded goroutines"
	}
	go func() {
		// The loop runs inside the one goroutine; it starts none per iteration.
		for range 3 {
			f()
		}
	}()
	for range 3 {
		run := func() {
			// The literal's own body is not a loop body.
			go f()
		}
		run()
	}
}

// workers starts a fixed, configured set of workers: a bounded pool.
func workers(n int, items []string) {
	for range n {
		go f()
	}
	for i := 0; i < n; i++ {
		go f()
	}
	for i := 0; i <= 3; i++ {
		go f()
	}
	for range n {
		for range items {
			go f() // want "go statement in a loop starts unbounded goroutines"
		}
	}
	for range "abc" {
		go f() // want "go statement in a loop starts unbounded goroutines"
	}
	for i := 0; i < n; i++ {
		go f()
	}
	for x := 0.0; x < 2.5; x++ {
		go f() // want "go statement in a loop starts unbounded goroutines"
	}
}

// acquire bounds its goroutines with a semaphore taken before each.
func acquire(ctx context.Context, items []int) {
	sem := semaphore.NewWeighted(2)
	for range items {
		if err := sem.Acquire(ctx, 1); err != nil {
			break
		}
		go func() {
			defer sem.Release(1)
		}()
	}
	for range items {
		if !sem.TryAcquire(1) {
			continue
		}
		go f()
	}
	for range items {
		go f() // want "go statement in a loop starts unbounded goroutines"
		_ = sem.Acquire(ctx, 1)
	}
	for range items {
		sem.Release(1)
		go f() // want "go statement in a loop starts unbounded goroutines"
	}
	for range items {
		go func() { // want "go statement in a loop starts unbounded goroutines"
			_ = sem.Acquire(ctx, 1)
		}()
	}
}

// keyedSet runs one long-lived goroutine per key, each with a cancel it
// keeps: a managed set reconciled against its target keys.
type keyedSet struct {
	base    context.Context
	cancels map[string]context.CancelFunc
	last    context.CancelFunc
}

func (s *keyedSet) sync(target map[string]bool, run func(context.Context, string)) {
	for key := range target {
		ctx, cancel := context.WithCancel(s.base)
		s.cancels[key] = cancel
		go run(ctx, key)
	}
	for key := range target {
		ctx, cancel := context.WithCancel(s.base)
		s.last = cancel
		go run(ctx, key) // want "go statement in a loop starts unbounded goroutines"
	}
	for key := range target {
		ctx, cancel := context.WithCancel(s.base)
		defer cancel()
		go run(ctx, key) // want "go statement in a loop starts unbounded goroutines"
	}
	for key := range target {
		ctx, cancel := context.WithCancel(s.base)
		s.cancels[key] = cancel
		go run(s.base, key) // want "go statement in a loop starts unbounded goroutines"
		_ = ctx
	}
	for key := range target {
		ctx := s.base
		cancel := s.last
		s.cancels[key] = cancel
		go run(ctx, key) // want "go statement in a loop starts unbounded goroutines"
	}
	for key := range target {
		ctx, n := withValue(s.base)
		s.cancels[key] = nil
		_ = n
		go run(ctx, key) // want "go statement in a loop starts unbounded goroutines"
	}
	for key := range target {
		pair := [2]context.Context{}
		pair[0], pair[1] = s.base, s.base
		var cancel context.CancelFunc
		s.cancels[key], s.last = cancel, cancel
		go run(pair[0], key) // want "go statement in a loop starts unbounded goroutines"
	}
	for key := range target {
		ctx, cancel := context.WithTimeout(s.base, 0)
		other := cancel
		s.cancels[key] = other
		go run(ctx, key) // want "go statement in a loop starts unbounded goroutines"
	}
	for key := range target {
		s.cancels[key] = nil
		ctx, cancel := newCtx()
		s.last = cancel
		go run(ctx, key) // want "go statement in a loop starts unbounded goroutines"
	}
	for key := range target {
		var ctx context.Context
		var cancel context.CancelFunc
		s.cancels[key], ctx = cancel, s.base
		ctx, cancel = context.WithCancel(s.base)
		s.cancels[key] = cancel
		go run(ctx, key)
	}
}

func (s *keyedSet) more(target map[string]bool, run func(context.Context, string)) {
	for key := range target {
		old, found := s.cancels[key]
		_, _ = old, found
		ctxs := []context.Context{nil}
		var cancel context.CancelFunc
		ctxs[0], cancel = context.WithCancel(s.base)
		s.cancels[key] = cancel
		go run(ctxs[0], key) // want "go statement in a loop starts unbounded goroutines"
	}
}

func withValue(ctx context.Context) (context.Context, int) { return ctx, 0 }

func newCtx() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) }
