package selfwait

import (
	"sync"

	"golang.org/x/sync/errgroup"
)

type waiter struct{}

func (waiter) Wait() {}

func Wait() {}

func doWork() {}

type shutdown struct{ done chan struct{} }

func (s shutdown) Channel() chan struct{} { return s.done }

func f(ch chan int, other waiter) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { wg.Done() }() // want "goroutine is waited on immediately; do the work directly"
	wg.Wait()
	go func() { ch <- 1 }() // want "goroutine is waited on immediately"
	<-ch
	go func() { ch <- 1 }() // want "goroutine is waited on immediately"
	value := <-ch
	var group errgroup.Group
	go func() { _ = group.Wait() }() // want "goroutine is waited on immediately"
	group.Wait()
	go func() {}() // the group waited on is not this goroutine's
	group.Wait()
	go func() {}()
	doWork()
	go func() {}()
	ch2 := make(chan int)
	go func() {}()
	wg.Add(1)
	go func() {}()
	other.Wait()
	go func() {}()
	Wait()
	go func() {}()
	(doWork())
	go func() {}()
	if value > 0 {
		go func() {}()
	}
	go func() {}()
	_, _ = value, ch2
	go func() { ch2 <- 1 }()
	a, b := <-ch2, 1
	_, _ = a, b
	go func() { other.Wait() }()
	other.Wait()
	go func() { _ = ch }()
	_ = 1
}

// Waiting on a channel that several goroutines signal is not waiting on one.
func either(ch chan int, s shutdown) {
	go func() { ch <- 1 }()
	go func() { ch <- 2 }()
	<-ch
	go func() { close(s.done) }()
	go func() { close(s.done) }()
	<-s.Channel()
	go func() { close(s.done) }()
	<-s.done
	go func() { s.done <- struct{}{} }()
	<-(s.Channel())
}

func one(s shutdown) {
	go func() { close(s.done) }() // want "goroutine is waited on immediately"
	<-s.done
}

func passed(ch chan int, wg *sync.WaitGroup) {
	go worker(ch) // want "goroutine is waited on immediately"
	<-ch
	go worker(nil)
	<-ch
	go func() {}()
	<-make(chan int)
}

func worker(ch chan int) { ch <- 1 }
