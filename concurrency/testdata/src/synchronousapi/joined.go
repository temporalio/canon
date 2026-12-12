package synchronousapi

import (
	"sync"

	"golang.org/x/sync/errgroup"
)

type option func(*int)

// A fan-out the function waits for is synchronous to its caller.
func FanOut(items []int) error {
	errs := make(chan error)
	for range items {
		go func() { errs <- nil }()
	}
	var err error
	for range items {
		if e := <-errs; e != nil {
			err = e
		}
	}
	return err
}

func Grouped(items []int) {
	var wg sync.WaitGroup
	for range items {
		wg.Add(1)
		go func() { defer wg.Done() }()
	}
	wg.Wait()
}

func Errgroup(group *errgroup.Group) {
	go func() { _ = group }()
	_ = group.Wait()
}

func Ranged() {
	results := make(chan int)
	go func() { close(results) }()
	for range results {
	}
}

func Passed() {
	done := make(chan struct{})
	go finish(done)
	<-done
}

func finish(done chan struct{}) { close(done) }

// Not joined: the wait comes first, is on something else, or is one case of
// a select.
func Before() {
	done := make(chan struct{})
	<-done
	go func() { close(done) }() // want "exported Before starts a goroutine"
}

func Unrelated(other chan int) {
	done := make(chan struct{})
	go func() { close(done) }() // want "exported Unrelated starts a goroutine"
	<-other
}

func Timeout(other chan int) bool {
	done := make(chan struct{})
	go func() { close(done) }() // want "exported Timeout starts a goroutine"
	select {
	case <-done:
		return true
	case <-other:
		<-other
		return false
	}
}

func Computed() {
	go func() {}() // want "exported Computed starts a goroutine"
	<-make(chan int)
}

func Leaks() {
	go func() { // want "exported Leaks starts a goroutine"
		done := make(chan struct{})
		go func() { close(done) }()
		<-done
	}()
}

// A function literal the function returns or does not call runs later, if
// at all; one it calls runs now.
func Option() option {
	return func(*int) {
		go func() {}()
	}
}

func Deferred() {
	defer func() {
		go func() {}() // want "exported Deferred starts a goroutine"
	}()
	_ = func() {
		go func() {}()
	}
}

func Waiter(done chan struct{}) {
	wait := func() { <-done }
	go func() { close(done) }() // want "exported Waiter starts a goroutine"
	_ = wait
}
